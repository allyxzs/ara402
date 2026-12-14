# Changelog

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
