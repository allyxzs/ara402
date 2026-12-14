// ARA 402 Lastro — auditor de dependências offline.
// Lê manifestos e lockfiles de uma pasta local e aponta duplicadas,
// divergências de versão, licenças declaradas, dependências sem uso
// aparente e versões sem pin. Sem rede; nunca executa o código analisado.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const slogan = "O peso de cada dependência, conferido no porão"

func projectRoot() string {
	if r := os.Getenv("ARA402_ROOT"); r != "" {
		return r
	}
	if _, err := os.Stat(filepath.Join("examples", "package.json")); err == nil {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, cand := range []string{dir, filepath.Dir(dir)} {
			if _, err := os.Stat(filepath.Join(cand, "examples", "package.json")); err == nil {
				return cand
			}
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func resolveUserPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	if cwd := os.Getenv("ARA402_CWD"); cwd != "" {
		cand := filepath.Join(cwd, p)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return p
}

func printReport(rep Report) {
	fmt.Printf("ARA 402 Lastro — %s\n", slogan)
	fmt.Printf("Pasta auditada: %s\n", rep.Dir)
	fmt.Printf("Manifestos: %s\n", strings.Join(rep.Manifests, ", "))
	fmt.Printf("Dependências declaradas: %d (%d nomes únicos) · arquivos de código lidos: %d\n",
		rep.Total, rep.UniqueNames, rep.CodeFiles)
	kinds := make([]string, 0, len(rep.ByKind))
	for k := range rep.ByKind {
		kinds = append(kinds, k)
	}
	sort.Strings(kinds)
	parts := []string{}
	for _, k := range kinds {
		parts = append(parts, fmt.Sprintf("%s=%d", k, rep.ByKind[k]))
	}
	fmt.Printf("Por ecossistema: %s\n", strings.Join(parts, " "))

	fmt.Printf("\n[duplicadas no mesmo manifesto] %d\n", len(rep.Duplicates))
	for _, d := range rep.Duplicates {
		fmt.Printf("  - %s em %s: %d declarações (%s)\n", d.Name, d.Source, d.Count, strings.Join(d.Version, ", "))
	}
	fmt.Printf("\n[versões divergentes entre manifestos] %d\n", len(rep.Divergences))
	for _, d := range rep.Divergences {
		fmt.Printf("  - %s: %s em %s\n", d.Name, strings.Join(d.Versions, " vs "), strings.Join(d.Sources, ", "))
	}
	fmt.Printf("\n[licenças declaradas] %d\n", len(rep.Licenses))
	for _, l := range rep.Licenses {
		fmt.Printf("  - %s (%s): %s\n", l.Package, l.Source, l.License)
	}
	fmt.Printf("  sem licença declarada no manifesto: %s\n", joinOrNone(rep.MissingLicense))
	fmt.Printf("\n[sem pin de versão] %d\n", len(rep.Unpinned))
	for _, d := range rep.Unpinned {
		v := d.Version
		if v == "" {
			v = "(sem versão)"
		}
		fmt.Printf("  - %s %s (%s)\n", d.Name, v, d.Source)
	}
	fmt.Printf("\n[sem uso aparente — heurística de imports] %d\n", len(rep.Unused))
	for _, d := range rep.Unused {
		fmt.Printf("  - %s (%s)\n", d.Name, d.Source)
	}
	for _, w := range rep.Warnings {
		fmt.Printf("\naviso: %s\n", w)
	}
	fmt.Println("\nAuditoria 100% local: nenhum dado saiu desta máquina e nenhum código analisado foi executado.")
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "nenhum"
	}
	return strings.Join(items, ", ")
}

func usage() {
	fmt.Println("ARA 402 Lastro — " + slogan)
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  bin/ara402 demo            audita o projeto de exemplo embutido (examples/)")
	fmt.Println("  bin/ara402 scan <pasta>    audita os manifestos da pasta indicada")
	fmt.Println("  bin/ara402 serve           sobe a interface web em http://127.0.0.1:4020")
	fmt.Println("  bin/ara402 grafico [arq]   gera assets/grafico.svg a partir da demo")
	fmt.Println("  bin/ara402 help            mostra esta ajuda")
}

func main() {
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "demo":
		rep, err := scanDir(filepath.Join(projectRoot(), "examples"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		// Keep the demo output deterministic across machines.
		rep.Dir = "examples/"
		printReport(rep)
	case "scan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: informe a pasta — bin/ara402 scan <pasta>")
			os.Exit(2)
		}
		rep, err := scanDir(resolveUserPath(args[1]))
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		printReport(rep)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "grafico":
		out := filepath.Join(projectRoot(), "assets", "grafico.svg")
		if len(args) >= 2 {
			out = resolveUserPath(args[1])
		}
		rep, err := scanDir(filepath.Join(projectRoot(), "examples"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(generateGrafico(rep)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", out)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", cmd)
		usage()
		os.Exit(2)
	}
}
