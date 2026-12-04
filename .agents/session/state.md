# Estado da Sessão

## Objetivo Atual
- Manter o `antigravity-operator` (`agyo`) enxuto e focado no Outer Harness (Session Agent, CDP isolado, Computer Use e NotebookLM) sob o servidor MCP unificado `agyo mcp`, com distribuição exclusiva pelo repositório.

## Status em Tempo Real
- **Fase Atual:** Release `v0.6.0` publicada; suporte a Homebrew removido para distribuição exclusiva via repositório (`scripts/install.sh`, `go install`, `make install`).
- **Branch:** `main`
- **Bloqueios:** Nenhum
- **Última Validação:**
  - `make check`, `scripts/install_test.sh` e `make build-linux` validando base sem fórmula ou automação Homebrew.

## Próximos Passos Imediatos
1. Seguir ciclo operacional com releases diretamente pelo repositório.
