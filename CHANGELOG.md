# Changelog

## 1.1.0 — 2026-12-14

- Redesenho de interface: a página local vira uma folha de manifesto de
  alfândega sobre mata-borrão verde — papel pautado com furos de fichário e
  margem vermelha, campos de formulário preenchidos à máquina de escrever,
  balança de ponteiro com o peso total da carga, totais escriturados como
  livro-caixa, romaneio com linhas de pontilhado ligando item e peso e
  carimbos rotacionados dinâmicos (`CONFERIDO`, `DIVERGÊNCIA`, `SEM LASTRO`)
  conforme os achados. Sem cartões nem tabelas genéricas; só pilhas de fontes
  do sistema e SVG desenhado à mão, 100% offline.
- `assets/grafico.svg` regenerado na mesma identidade (folha pautada,
  romaneio pontilhado e carimbo), ainda gerado pelo código e conferido
  byte a byte; `demo.gif`/`print.png` refeitos com balança e carimbos a
  partir da saída real da demo.
- Núcleo Go, CLI, API JSON, testes e valores-âncora preservados.

## 1.0.0 — 2026-12-14

- Primeira versão do ARA 402 Lastro, auditor de dependências offline em Go.
- Parsers de `package.json`, `package-lock.json`, `requirements.txt`,
  `pyproject.toml`, `Cargo.toml` e `go.mod` (só biblioteca padrão).
- Detecção de duplicadas, divergências de versão entre manifestos, licenças
  declaradas, dependências sem uso aparente (heurística de imports) e sem pin.
- CLI `demo`/`scan`/`serve`/`grafico`/`help` e interface web local em
  `127.0.0.1:4020` com tema de manifesto de carga.
- Projeto de exemplo determinístico em `examples/` e gráfico SVG gerado
  pelo próprio código.
