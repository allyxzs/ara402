package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func findDep(deps []Dependency, name, source string) *Dependency {
	for i := range deps {
		if deps[i].Name == name && (source == "" || deps[i].Source == source) {
			return &deps[i]
		}
	}
	return nil
}

func TestParsePackageJSON(t *testing.T) {
	deps, licenses, err := parsePackageJSON([]byte(`{
		"name":"x","license":"MIT",
		"dependencies":{"lodash":"^4.17.21","express":"4.18.2"},
		"devDependencies":{"jest":"^29.7.0"}}`), "package.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 3 {
		t.Fatalf("deps=%d, quer 3", len(deps))
	}
	if d := findDep(deps, "express", ""); d == nil || !d.Pinned || d.Kind != "npm" {
		t.Errorf("express deveria estar pinado: %+v", d)
	}
	if d := findDep(deps, "lodash", ""); d == nil || d.Pinned {
		t.Errorf("lodash ^ não é pin: %+v", d)
	}
	if d := findDep(deps, "jest", ""); d == nil || !d.Dev {
		t.Errorf("jest deveria ser dev: %+v", d)
	}
	if len(licenses) != 1 || licenses[0].License != "MIT" || licenses[0].Package != "x" {
		t.Errorf("licenças=%+v", licenses)
	}
}

func TestParsePackageJSONLicenseObjectAndInvalid(t *testing.T) {
	_, licenses, err := parsePackageJSON([]byte(`{"name":"x","license":{"type":"Apache-2.0"}}`), "package.json")
	if err != nil || len(licenses) != 1 || licenses[0].License != "Apache-2.0" {
		t.Errorf("license objeto: %+v err=%v", licenses, err)
	}
	if _, _, err := parsePackageJSON([]byte(`{quebrado`), "package.json"); err == nil {
		t.Error("JSON inválido deveria dar erro")
	}
	_, licenses, _ = parsePackageJSON([]byte(`{"name":"x"}`), "package.json")
	if len(licenses) != 0 {
		t.Errorf("sem license, licenças=%+v", licenses)
	}
}

func TestParsePackageLock(t *testing.T) {
	deps, licenses, err := parsePackageLock([]byte(`{
		"name":"x","lockfileVersion":3,
		"packages":{"":{"name":"x","dependencies":{"lodash":"^4.17.21"}},
		"node_modules/lodash":{"version":"4.17.20","license":"MIT"},
		"node_modules/@scope/pkg":{"version":"1.2.3"}}}`), "package-lock.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 2 {
		t.Fatalf("deps=%d (raiz não conta), quer 2: %+v", len(deps), deps)
	}
	if d := findDep(deps, "lodash", ""); d == nil || d.Version != "4.17.20" || !d.Pinned || d.License != "MIT" {
		t.Errorf("lodash lock: %+v", d)
	}
	if d := findDep(deps, "@scope/pkg", ""); d == nil {
		t.Errorf("pacote com escopo não encontrado: %+v", deps)
	}
	if len(licenses) != 1 {
		t.Errorf("licenças=%+v", licenses)
	}
}

func TestParsePackageLockLegacy(t *testing.T) {
	deps, _, err := parsePackageLock([]byte(`{"dependencies":{"a":{"version":"1.0.0"}}}`), "package-lock.json")
	if err != nil || len(deps) != 1 || deps[0].Name != "a" {
		t.Errorf("legado: %+v err=%v", deps, err)
	}
}

func TestParseRequirements(t *testing.T) {
	deps, _, err := parseRequirements([]byte(
		"# comentário\nrequests==2.31.0\nflask>=2.0  # inline\nnumpy\n-r outro.txt\nuvicorn[standard]==0.29.0; python_version>='3.8'\n"), "requirements.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 4 {
		t.Fatalf("deps=%d quer 4: %+v", len(deps), deps)
	}
	if d := findDep(deps, "requests", ""); d == nil || !d.Pinned || d.Version != "==2.31.0" {
		t.Errorf("requests: %+v", d)
	}
	if d := findDep(deps, "flask", ""); d == nil || d.Pinned {
		t.Errorf("flask >= não é pin: %+v", d)
	}
	if d := findDep(deps, "numpy", ""); d == nil || d.Version != "" || d.Pinned {
		t.Errorf("numpy sem versão: %+v", d)
	}
	if d := findDep(deps, "uvicorn", ""); d == nil || !d.Pinned {
		t.Errorf("uvicorn extras/marker: %+v", d)
	}
}

func TestParsePyproject(t *testing.T) {
	deps, licenses, err := parsePyproject([]byte(`
[build-system]
requires = ["setuptools>=61"]
[project]
name = "navio"
license = {text = "BSD-3-Clause"}
dependencies = [
  "requests>=2.28",
  "click==8.1.7",
]
[tool.poetry.dependencies]
python = "^3.11"
rich = "^13.0"
`), "pyproject.toml")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 4 {
		t.Fatalf("deps=%d quer 4 (python fora): %+v", len(deps), deps)
	}
	if d := findDep(deps, "click", ""); d == nil || !d.Pinned {
		t.Errorf("click: %+v", d)
	}
	if d := findDep(deps, "setuptools", ""); d == nil || d.Pinned {
		t.Errorf("setuptools: %+v", d)
	}
	if len(licenses) != 1 || licenses[0].License != "BSD-3-Clause" || licenses[0].Package != "navio" {
		t.Errorf("licenças=%+v", licenses)
	}
}

func TestParseCargo(t *testing.T) {
	deps, licenses, err := parseCargo([]byte(`
[package]
name = "navio"
license = "MIT OR Apache-2.0"
[dependencies]
serde = "1.0.197"
tokio = { version = "1.36.0", features = ["full"] }
anyhow = "*"
[dev-dependencies]
criterion = "0.5.1"
`), "Cargo.toml")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 4 {
		t.Fatalf("deps=%d quer 4: %+v", len(deps), deps)
	}
	if d := findDep(deps, "tokio", ""); d == nil || d.Version != "1.36.0" || !d.Pinned {
		t.Errorf("tokio inline: %+v", d)
	}
	if d := findDep(deps, "anyhow", ""); d == nil || d.Pinned {
		t.Errorf("anyhow *: %+v", d)
	}
	if d := findDep(deps, "criterion", ""); d == nil || !d.Dev {
		t.Errorf("criterion dev: %+v", d)
	}
	if len(licenses) != 1 || licenses[0].License != "MIT OR Apache-2.0" {
		t.Errorf("licenças=%+v", licenses)
	}
}

func TestParseGoMod(t *testing.T) {
	deps, _, err := parseGoMod([]byte("module x\n\ngo 1.22\n\nrequire github.com/pkg/errors v0.9.1\n\nrequire (\n\tgolang.org/x/text v0.14.0 // indirect\n)\n\nreplace a => b\n"), "go.mod")
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 2 {
		t.Fatalf("deps=%d quer 2: %+v", len(deps), deps)
	}
	if d := findDep(deps, "github.com/pkg/errors", ""); d == nil || !d.Pinned || d.Kind != "go" {
		t.Errorf("errors: %+v", d)
	}
}

func TestCoreVersionAndPin(t *testing.T) {
	cases := map[string]string{
		"^4.17.21": "4.17.21", "4.17.21": "4.17.21", "==2.31.0": "2.31.0",
		">=2.28": "2.28", "v0.9.1": "0.9.1", "*": "", "": "", "latest": "",
		"~=1.4": "1.4", "1.0.197": "1.0.197",
	}
	for in, want := range cases {
		if got := coreVersion(in); got != want {
			t.Errorf("coreVersion(%q)=%q quer %q", in, got, want)
		}
	}
	pins := []struct {
		kind, version string
		want          bool
	}{
		{"npm", "4.18.2", true}, {"npm", "^4.18.2", false}, {"npm", "*", false},
		{"pip", "==2.31.0", true}, {"pip", ">=2.0", false}, {"pip", "", false},
		{"cargo", "1.0.197", true}, {"cargo", "=1.0.197", true}, {"cargo", "1", false},
		{"go", "v0.9.1", true}, {"go", "latest", false},
	}
	for _, c := range pins {
		if got := isPinned(c.kind, c.version); got != c.want {
			t.Errorf("isPinned(%s,%q)=%v quer %v", c.kind, c.version, got, c.want)
		}
	}
}

func TestNormalizeAndVariants(t *testing.T) {
	if normalizeName("Py_YAML") != "py-yaml" {
		t.Error("normalizeName falhou")
	}
	lines := []string{"import yaml", "const x = require('lodash')", "use serde::serialize;"}
	if !appearsUsed("pyyaml", lines) {
		t.Error("pyyaml deveria casar com import yaml (apelido)")
	}
	if !appearsUsed("lodash", lines) || !appearsUsed("serde", lines) {
		t.Error("lodash/serde deveriam parecer usados")
	}
	if appearsUsed("react", lines) {
		t.Error("react não aparece nos imports")
	}
	if !appearsUsed("github.com/pkg/errors", []string{`"github.com/pkg/errors"`}) {
		t.Error("módulo Go deveria casar pelo caminho completo")
	}
}

func scanExamples(t *testing.T) Report {
	t.Helper()
	rep, err := scanDir("examples")
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func TestScanExamplesAnchors(t *testing.T) {
	rep := scanExamples(t)
	if len(rep.Manifests) != 6 {
		t.Errorf("manifestos=%v quer 6", rep.Manifests)
	}
	if rep.Total != 23 || rep.UniqueNames != 17 {
		t.Errorf("total=%d únicos=%d quer 23/17", rep.Total, rep.UniqueNames)
	}
	if rep.ByKind["npm"] != 8 || rep.ByKind["pip"] != 9 || rep.ByKind["cargo"] != 3 || rep.ByKind["go"] != 3 {
		t.Errorf("byKind=%v quer npm8 pip9 cargo3 go3", rep.ByKind)
	}
	if rep.CodeFiles != 4 {
		t.Errorf("codeFiles=%d quer 4", rep.CodeFiles)
	}
	if len(rep.Duplicates) != 2 {
		t.Fatalf("duplicadas=%+v quer 2", rep.Duplicates)
	}
	names := rep.Duplicates[0].Name + "," + rep.Duplicates[1].Name
	if !strings.Contains(names, "requests") || !strings.Contains(names, "github.com/pkg/errors") {
		t.Errorf("duplicadas inesperadas: %s", names)
	}
	if len(rep.Divergences) != 2 {
		t.Fatalf("divergências=%+v quer 2", rep.Divergences)
	}
	div := rep.Divergences[0].Name + "," + rep.Divergences[1].Name
	if div != "lodash,requests" {
		t.Errorf("divergências=%s quer lodash,requests", div)
	}
	if len(rep.Licenses) != 5 {
		t.Errorf("licenças=%+v quer 5", rep.Licenses)
	}
	if strings.Join(rep.MissingLicense, ",") != "requirements.txt,pyproject.toml,go.mod" {
		t.Errorf("sem licença=%v", rep.MissingLicense)
	}
	if len(rep.Unpinned) != 10 {
		t.Errorf("sem pin=%d quer 10: %+v", len(rep.Unpinned), rep.Unpinned)
	}
	if len(rep.Unused) != 10 {
		t.Errorf("sem uso=%d quer 10: %+v", len(rep.Unused), rep.Unused)
	}
	for _, used := range []string{"express", "lodash", "requests", "flask", "click", "serde", "github.com/pkg/errors"} {
		if findDep(rep.Unused, used, "") != nil {
			t.Errorf("%s aparece nos imports e não deveria estar sem uso", used)
		}
	}
	for _, unused := range []string{"react", "left-pad", "numpy", "pyyaml", "tokio", "anyhow", "golang.org/x/text"} {
		if findDep(rep.Unused, unused, "") == nil {
			t.Errorf("%s deveria estar sem uso aparente", unused)
		}
	}
}

func TestScanErrorsAndEmpty(t *testing.T) {
	if _, err := scanDir(filepath.Join(t.TempDir(), "nao-existe-402")); err == nil {
		t.Error("pasta inexistente deveria dar erro")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "arquivo.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := scanDir(file); err == nil {
		t.Error("arquivo no lugar de pasta deveria dar erro")
	}
	rep, err := scanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Total != 0 || len(rep.Warnings) == 0 {
		t.Errorf("pasta vazia: total=%d warnings=%v", rep.Total, rep.Warnings)
	}
}

func TestScanNoCodeNoUnusedVerdict(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "requirements.txt"), []byte("requests==2.31.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := scanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Unused) != 0 {
		t.Errorf("sem código, uso não deve ser julgado: %+v", rep.Unused)
	}
	joined := strings.Join(rep.Warnings, " ")
	if !strings.Contains(joined, "uso aparente não avaliado") {
		t.Errorf("aviso esperado, warnings=%v", rep.Warnings)
	}
}

func TestGraficoDeterministicAndCommitted(t *testing.T) {
	rep := scanExamples(t)
	a, b := generateGrafico(rep), generateGrafico(rep)
	if a != b {
		t.Error("grafico não é determinístico")
	}
	if !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "23 dependências") {
		t.Errorf("grafico inesperado: %.120s", a)
	}
	committed, err := os.ReadFile(filepath.Join("assets", "grafico.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if string(committed) != a {
		t.Error("assets/grafico.svg difere do gerado — rode ./bin/ara402 grafico")
	}
}

func TestAPI(t *testing.T) {
	handler := newHandler(".")
	cases := []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/", "", 200},
		{"GET", "/api/health", "", 200},
		{"GET", "/api/demo", "", 200},
		{"GET", "/api/scan?path=examples", "", 200},
		{"POST", "/api/scan", `{"path":"examples"}`, 200},
		{"GET", "/api/scan", "", 400},
		{"POST", "/api/scan", `{}`, 400},
		{"POST", "/api/scan", `{quebrado`, 400},
		{"GET", "/api/scan?path=/nao/existe-402", "", 400},
		{"GET", "/rota-inexistente", "", 404},
		{"DELETE", "/api/demo", "", 405},
		{"PUT", "/api/scan", `{}`, 405},
		{"POST", "/api/health", "", 405},
		{"POST", "/", "", 405},
	}
	for _, c := range cases {
		var body *strings.Reader
		if c.body != "" {
			body = strings.NewReader(c.body)
		} else {
			body = strings.NewReader("")
		}
		req := httptest.NewRequest(c.method, c.path, body)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s: status=%d quer %d (corpo: %.100s)", c.method, c.path, rec.Code, c.want, rec.Body.String())
		}
	}
}

func TestAPIDemoJSONShape(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/demo", nil)
	rec := httptest.NewRecorder()
	newHandler(".").ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	var rep Report
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Total != 23 || len(rep.Divergences) != 2 || rep.Dir != "examples/" {
		t.Errorf("demo JSON: total=%d div=%d dir=%q", rep.Total, len(rep.Divergences), rep.Dir)
	}
	// The index page carries the hold/manifest identity, fully offline.
	req = httptest.NewRequest("GET", "/", nil)
	rec = httptest.NewRecorder()
	newHandler(".").ServeHTTP(rec, req)
	html := rec.Body.String()
	for _, want := range []string{"LASTRO", "Manifesto de carga", "127.0.0.1:4020", "sem uso aparente"} {
		if !strings.Contains(html, want) {
			t.Errorf("página inicial sem %q", want)
		}
	}
	if strings.Contains(html, "http://") && !strings.Contains(html, "127.0.0.1") {
		t.Error("página não deveria referenciar recursos externos")
	}
	if strings.Contains(html, "https://") {
		t.Error("página não deveria referenciar recursos externos (https)")
	}
}
