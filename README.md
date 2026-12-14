# ARA 402 · Lastro

![Demonstração do ARA 402 Lastro](assets/demo.gif)

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 402 Lastro" width="140">
</p>

## O peso de cada dependência, conferido no porão

O **Lastro** é um auditor de dependências **offline**, escrito em Go usando
somente a biblioteca padrão. Ele lê os manifestos e lockfiles da raiz de uma
pasta do seu projeto e confere a carga como um manifesto de navio: o que foi
embarcado duas vezes, o que está com versão divergente entre manifestos, o
que declara licença, o que ninguém parece abrir e o que está amarrado de
forma frouxa, sem pin de versão.

Faz parte da família **ARA 4xx** — ferramentas de desenvolvimento locais e
privadas, especialistas que rodam na sua máquina sem mandar código para a
nuvem.

![Interface e saída do Lastro](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## A interface: um manifesto de alfândega

A página local não é um painel genérico: é a **folha do manifesto de carga**
sobre o mata-borrão verde da mesa da alfândega — papel pautado com furos de
fichário, margem vermelha dupla e anel de xícara de café. No topo, os campos
do formulário (navio/pasta, manifestos a bordo, código lido, porto de
conferência) são preenchidos à máquina de escrever, e uma **balança de
ponteiro** marca o peso total da carga em dependências. Os totais são
escriturados como livro-caixa e cada achado vira um item do **romaneio**, com
linha de pontilhado ligando a mercadoria ao seu peso (versão, contagem ou
licença). Ao fim da conferência, a folha recebe **carimbos rotacionados**
conforme o que foi encontrado: `CONFERIDO` em azul, `DIVERGÊNCIA` em vermelho
quando há versões em conflito e `SEM LASTRO` em ocre para as amarrações
frouxas sem pin. Tipografia serifada de documento com mono de máquina de
escrever, só pilhas do sistema — nenhum CDN, fonte ou imagem externa.

## Privacidade, sem letra miúda

- **Sem rede.** O programa não faz nenhuma requisição externa: não consulta
  registro de pacotes, não verifica se uma versão existe, não envia telemetria.
- **Nunca executa o código analisado.** Ele apenas lê arquivos de texto
  (manifestos e linhas de import/require/use).
- **Servidor só local.** A interface web escuta exclusivamente em
  `127.0.0.1:4020` — não é acessível de outras máquinas da rede.
- **Sem dependências próprias.** O `go.mod` não declara nenhum módulo
  externo; auditar dependências com uma árvore de dependências seria ironia
  demais até para um porão.

## O que ele lê

Da **raiz** da pasta indicada (não desce procurando manifestos em
subpastas):

| Arquivo | O que é extraído |
|---|---|
| `package.json` | `dependencies`, `devDependencies`, `peerDependencies`, `optionalDependencies` e o campo `license` (texto ou objeto) |
| `package-lock.json` | pacotes de `packages` (lockfile v2/v3, incluindo escopos `@scope/pkg`) ou do formato legado `dependencies`, com versão e licença |
| `requirements.txt` | linhas PEP 508 simples, com extras, marcadores de ambiente, comentários e referências diretas por URL |
| `pyproject.toml` | `[project] dependencies`, `[build-system] requires`, licença de `[project]` e tabelas do Poetry (parse simples, linha a linha) |
| `Cargo.toml` | `[dependencies]`, `[dev-dependencies]`, `[build-dependencies]` (texto, tabela inline ou forma pontilhada) e `license` de `[package]` |
| `go.mod` | diretivas `require` simples e em bloco |

Para a heurística de uso, ele lê arquivos de código (`.js`, `.ts`, `.py`,
`.go`, `.rs` e afins) recursivamente, ignorando `node_modules`, `vendor`,
`target`, `.git` e similares.

## O que ele detecta

1. **Duplicadas** — o mesmo pacote declarado mais de uma vez no mesmo
   manifesto.
2. **Versões divergentes** — o mesmo pacote com versões-base diferentes em
   manifestos diferentes. Operadores de faixa são removidos antes de
   comparar: `^4.17.21` e `4.17.21` não divergem; `4.17.21` e `4.17.20`, sim.
3. **Licenças declaradas** — campo `license` do projeto e dos pacotes do
   lockfile, mais a lista de manifestos sem licença declarada.
4. **Sem pin de versão** — `*`, `latest`, faixas (`^`, `~`, `>=`) ou ausência
   de versão. Pin é: versão exata no npm, `==x.y.z` no pip, `x.y.z`/`=x.y.z`
   no Cargo e `vx.y.z` no Go.
5. **Sem uso aparente** — o nome do pacote (ou variante com `-`/`_`, base do
   caminho de módulo e apelidos comuns como `pyyaml` → `yaml`) não aparece
   em nenhuma linha de import/require/use do código. É uma **heurística**:
   uso dinâmico, ferramentas de CLI e plugins podem gerar falsos positivos,
   e um nome citado num import morto gera falso negativo. Confira antes de
   desembarcar qualquer caixote. Se não houver arquivo de código algum, o
   Lastro se recusa a julgar e avisa.

## Como rodar

Requer Go 1.22 ou mais novo. Nada para instalar além disso.

```sh
# Audita o projeto de exemplo embutido (determinístico)
./bin/ara402 demo

# Audita a pasta do seu projeto
./bin/ara402 scan /caminho/para/o/projeto
./bin/ara402 scan ../outro-projeto        # caminho relativo também funciona

# Interface web local (folha de manifesto de alfândega, com balança e carimbos)
./bin/ara402 serve                        # http://127.0.0.1:4020

# Regenera assets/grafico.svg a partir da demo
./bin/ara402 grafico

./bin/ara402 help
```

Também há um `Makefile` com os alvos `test`, `demo`, `grafico` e `serve`.

## Exemplo real: a demo

O projeto em `examples/` é um navio fictício com problemas plantados de
propósito. A saída abaixo é a saída real e completa de `./bin/ara402 demo`
(47 linhas):

```text
ARA 402 Lastro — O peso de cada dependência, conferido no porão
Pasta auditada: examples/
Manifestos: package.json, package-lock.json, requirements.txt, pyproject.toml, Cargo.toml, go.mod
Dependências declaradas: 23 (17 nomes únicos) · arquivos de código lidos: 4
Por ecossistema: cargo=3 go=3 npm=8 pip=9

[duplicadas no mesmo manifesto] 2
  - github.com/pkg/errors em go.mod: 2 declarações (v0.9.1)
  - requests em requirements.txt: 2 declarações (==2.31.0)

[versões divergentes entre manifestos] 2
  - lodash: 4.17.20 vs ^4.17.21 em package-lock.json, package.json
  - requests: ==2.31.0 vs >=2.28 em pyproject.toml, requirements.txt

[licenças declaradas] 5
  - navio-exemplo (Cargo.toml): MIT OR Apache-2.0
  - express (package-lock.json): MIT
  - lodash (package-lock.json): MIT
  - react (package-lock.json): MIT
  - navio-exemplo (package.json): MIT
  sem licença declarada no manifesto: requirements.txt, pyproject.toml, go.mod

[sem pin de versão] 10
  - anyhow * (Cargo.toml)
  - jest ^29.7.0 (package.json)
  - left-pad * (package.json)
  - lodash ^4.17.21 (package.json)
  - react ^18.2.0 (package.json)
  - flask >=2.0 (requirements.txt)
  - numpy (sem versão) (requirements.txt)
  - requests >=2.28 (pyproject.toml)
  - rich (sem versão) (pyproject.toml)
  - setuptools >=61 (pyproject.toml)

[sem uso aparente — heurística de imports] 10
  - anyhow (Cargo.toml)
  - tokio (Cargo.toml)
  - golang.org/x/text (go.mod)
  - jest (package.json)
  - left-pad (package.json)
  - react (package.json)
  - numpy (requirements.txt)
  - pyyaml (requirements.txt)
  - rich (pyproject.toml)
  - setuptools (pyproject.toml)

Auditoria 100% local: nenhum dado saiu desta máquina e nenhum código analisado foi executado.
```

Valores-âncora da demo: **23** dependências declaradas, **17** nomes únicos
(npm=8, pip=9, cargo=3, go=3), **2** duplicadas, **2** divergências,
**5** licenças declaradas, **3** manifestos sem licença, **10** sem pin e
**10** sem uso aparente, com 4 arquivos de código lidos.

## API JSON

Com `./bin/ara402 serve` no ar (somente `127.0.0.1:4020`):

| Rota | Método | Descrição |
|---|---|---|
| `/` | GET | interface web (manifesto de carga) |
| `/api/health` | GET | `{"status":"ok","app":"ARA 402 Lastro","port":4020,"bind":"127.0.0.1","offline":true}` |
| `/api/demo` | GET | relatório completo do projeto de exemplo |
| `/api/scan?path=<pasta>` | GET | relatório da pasta indicada |
| `/api/scan` | POST | idem, com corpo `{"path":"<pasta>"}` |

Respostas de erro em JSON: **400** para pasta ausente, inexistente, que não
é pasta ou JSON inválido; **404** para rota desconhecida; **405** para
método não permitido na rota (com cabeçalho `Allow`).

O relatório JSON traz `manifests`, `dependencies` (nome, versão, manifesto,
ecossistema, licença, pin, dev), `duplicates`, `divergences`, `licenses`,
`missing_license_manifests`, `unpinned`, `unused_apparent`, `by_kind`,
`code_files_scanned`, `warnings` e o texto da heurística de uso.

## Testes

```sh
go test ./...        # ou: make test
```

São **16 testes** cobrindo os parsers de cada manifesto (incluindo licença
como objeto, lockfile legado, extras/marcadores do pip, tabelas do Poetry e
inline do Cargo), comparação de versões-base, regras de pin por ecossistema,
apelidos de import, os valores-âncora completos da demo, erros de pasta,
a recusa de julgar uso sem código, a determinidade do gráfico (conferido
byte a byte contra `assets/grafico.svg`) e os códigos de status da API
(200/400/404/405).

O CI (`.github/workflows/ci.yml`, Ubuntu 24.04 + Go 1.22) roda os testes,
regenera o gráfico e confere o diff byte a byte, e executa a demo.

## Estrutura

```text
ara402/
├── bin/ara402              lançador shell (go run a partir do fonte local)
├── main.go                 CLI: demo, scan, serve, grafico, help
├── auditor.go              parsers, detecções e heurística de uso
├── server.go               servidor HTTP local e API JSON
├── ui.go                   folha de alfândega embutida (balança, romaneio, carimbos)
├── grafico.go              geração determinística de assets/grafico.svg
├── auditor_test.go         16 testes
├── go.mod                  módulo sem nenhuma dependência externa
├── examples/               navio de exemplo com problemas plantados
├── assets/                 logo.svg, grafico.svg, demo.gif, print.png
├── tools/make_gifs.py      gera demo.gif/print.png da saída real (Pillow)
├── Makefile                test, demo, grafico, serve
└── .github/workflows/ci.yml
```

O `demo.gif` e o `print.png` (820×460) são gerados por
`python3 tools/make_gifs.py`, que executa a demo de verdade e desenha as
linhas reais sobre a folha pautada — o ponteiro da balança sobe até o total
real e os três carimbos descem um a um, com as contagens reais da demo.

## Limitações honestas

- **Só a raiz da pasta.** Manifestos em subpastas (monorepos) não são
  procurados; rode o `scan` em cada pacote.
- **Parse de TOML simples, linha a linha.** Não é um parser TOML completo:
  tabelas muito exóticas, arrays de tabelas e strings multilinha podem
  escapar. Cobre o formato usual de `pyproject.toml` e `Cargo.toml`.
- **Sem resolução de dependências transitivas** além do que o lockfile já
  declara, e sem consultar registros: ele não sabe se uma versão existe,
  se está vulnerável ou se há atualização. Isso exigiria rede — e a
  proposta aqui é justamente não usar.
- **Pin no Cargo é aproximado.** Um `serde = "1.0.197"` conta como pin por
  ser a forma mais precisa do manifesto, mas o Cargo o interpreta como
  faixa caret (`>=1.0.197, <2.0.0`); o pin exato de verdade é o `Cargo.lock`,
  que esta versão não lê.
- **`requirements.txt` e `go.mod` não têm campo de licença**, então sempre
  aparecem em "sem licença declarada no manifesto" — leia como "este arquivo
  não declara", não como "o projeto não tem licença".
- **Uso aparente é heurística de texto**, como explicado acima. Dependência
  de ferramenta (linter, formatador, gerador) frequentemente não aparece em
  import nenhum e mesmo assim é necessária.
- Chaves duplicadas dentro de um mesmo objeto JSON (ex.: dois `"lodash"` em
  `dependencies`) não são detectadas; o parser JSON fica com a última.

## Licença

MIT © 2026 allyxzs. Veja o arquivo [LICENSE](LICENSE).
