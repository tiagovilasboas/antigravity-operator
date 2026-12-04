# Decisões de Arquitetura e Sessão

## Premissas Acordadas
- **Stack:** Go 1.22+ com compilação 100% estática (`CGO_ENABLED=0`), zero dependências de runtime.
- **Princípios Canônicos:** Outer Harness (Guia × Sensor de Martin Fowler), SRP (pacotes cirúrgicos: `platform`, `session`, `profile`, `installer`, `doctor`), KISS, YAGNI, DRY, Sem Afirmação Sem Fonte.
- **Portabilidade:** Suporte nativo e transparente a macOS (Darwin arm64/amd64) e Linux (amd64/arm64) com adaptação automática a ambientes sem display (`--headless=new`, `--disable-dev-shm-usage`, `--no-sandbox`).
- **Templates Embutidos:** Uso de `//go:embed` para que o binário funcione offline e isolado (Modo Standalone) ou conectado ao `harness-core`.

## Log de Decisões
### [2026-09-28] MVP e Arquitetura Inicial
- **Contexto:** Necessidade de transformar as convenções de Session Agent do Antigravity em um produto de engenharia reproduzível e versionado.
- **Decisão:** Criado o repositório `antigravity-operator` com a CLI `agyo` contendo os subcomandos `init`, `doctor`, `browser` e `sync`.
- **Trade-offs:** Escolha de Go em vez de Python/Bash para garantir portabilidade instantânea e zero dependência de interpretadores nas máquinas de destino.

### [2026-10-08] Integração Nativa com Google NotebookLM no agyo
- **Contexto:** Necessidade de conectar os agentes do Google Antigravity e sessões locais de terminal aos cadernos e fontes do Google NotebookLM, sem depender de pacotes externos em Python ou Node, contornando a falta de API pública oficial.
- **Decisão:**
  1. Utilizar a infraestrutura já existente de Chrome isolado e CDP nativo (`internal/profile`) para orquestrar a sessão autenticada.
  2. Implementar o pacote `internal/notebook` com separação estrita de responsabilidades (SRP):
     - `session.go`: Verificação de status e autenticação da conta.
     - `client.go`: Extração e interação com cadernos (list, ask, push).
     - `mcp.go`: Servidor stdio MCP JSON-RPC 2.0 embutido no binário do `agyo`.
  3. Integrar no `agyo sync` a autoconfiguração do servidor `notebooklm` no `mcp_config.json` do Antigravity.
  4. Manter filosofia KISS/YAGNI: zero dependências de runtime de terceiros, 100% Go padrão.
- **Trade-offs:** A interação com o NotebookLM web é feita via CDP no contexto do navegador já autenticado pelo usuário, eliminando a fragilidade de RPCs obfuscados sujeitos a rotações do Google e respeitando a privacidade/isolamento do perfil.

### [2026-10-31] Computer Use Híbrido no agyo (Opção B - Accessibility-First)
- **Contexto:** Necessidade de permitir que o Antigravity e agentes operem o sistema operacional (desktop, janelas nativas, menus) com alta performance, baixo consumo de tokens e sem dependências pesadas de runtime.
- **Decisão:**
  1. Adotar a arquitetura híbrida (Opção B):
     - **Pirâmide de Percepção:** Primeiro lê a árvore semântica da janela ativa via Accessibility API (`AXUIElement`), reduzindo o consumo de tokens de ~2.000 (visão bruta) para ~200 tokens de texto e cliques determinísticos por ID/nome.
     - **Fallback Visual:** Apenas quando solicitado explicitamente ou em interfaces não-semânticas (canvas), capturar a janela ativa com `screencapture` e comprimir com `sips` (JPEG 1280px 70%), reduzindo o tamanho de arquivo em >85%.
     - **Action Batching:** Permitir execução de macros sequenciais (focar, clicar, digitar, atalho) em um único turno.
  2. **Zero CGo:** Implementar a ponte com o macOS usando os utilitários nativos e JXA (`osascript -l JavaScript`), garantindo que a compilação do `agyo` continue sendo `CGO_ENABLED=0` estática e cross-compilável para Linux.
  3. **Pacote:** `internal/computer` e subcomando `agyo computer [inspect|shot|click|type|key|batch|mcp]`.
- **Trade-offs:** Em vez de depender de frameworks de visão pesados locais (YOLO/OmniParser) ou queimar milhares de tokens de visão na nuvem a cada segundo, a semântica nativa do macOS entrega velocidade de ~100ms e precisão matemática.

### [2026-10-31] Supressão Rigorosa de Browser Spawning em Testes e Remoção de Auto-Open no Fallback de Erro da API
- **Contexto:** Durante execuções de testes unitários (`google_test.go`, `main_test.go`), o cliente chamava `calendar add` que falhava na API direta por falta de autenticação de teste e caía no fallback `exec.Command("open", webURL)`, abrindo dezenas de abas do Google Calendar repetidamente no Google Chrome do usuário.
- **Decisão:**
  1. Criar helper centralizado `openBrowserURL(osName, url)` que verifica `testing.Testing() || flag.Lookup("test.v") != nil` antes de qualquer execução de `open` ou `xdg-open`.
  2. Remover completamente a execução de abertura de browser na rota de fallback de erro da API do Google Calendar (`cmd/agyo/google.go`), imprimindo apenas a URL e instruindo o usuário a autenticar via CLI ou abrir manualmente.
  3. Blindar `internal/dashboard.OpenBrowser` com a mesma checagem de ambiente de teste.
- **Trade-offs:** Elimina 100% dos loops de abas fantasmas e respeita estritamente o Guardrail de Instância Única e Zero Janelas Paralelas do Chrome.

### [2026-11-25] Limpeza de Harnesses Terceiros, Hooks Versionados (Lefthook) e Teto SRP de 500 Linhas
- **Contexto:** O repositório acumulava arquivos ponteiro de outros harnesses (`CLAUDE.md`, `GEMINI.md`, `.cursor/`, `.github/copilot-instructions.md`), pasta `skills/` duplicada com `templates/skills/`, hooks apenas locais e 9 arquivos Go de produção acima de 500 linhas. Além disso, `levontumanyan` (PR #2) e `rune-gh` (PR #30) contribuíram código real sob licença MIT já lançado em `v0.5.0`.
- **Decisão:**
  1. Preservar integralmente o histórico git (sem `push --force` nem reescrita de autoria) e remover apenas o arquivo redundante `CONTRIBUTORS` da raiz.
  2. Remover ponteiros de outros harnesses, `skills/` duplicada na raiz e binário solto `./agyo`, mantendo `templates/skills/` como fonte única de verdade embutida via `//go:embed`.
  3. Versionar `lefthook.yml`, `scripts/strip-agent-attribution.sh`, `make check` e `make hooks` (com fallback em `scripts/setup-dev.sh` mantendo zero dependências em `go.mod`).
  4. Dividir os 9 arquivos Go acima de 500 linhas em módulos coesos por domínio (`<= 375` linhas cada) e garantir o teto de 500 linhas via `TestQA_ProductionFileLineCeiling`.
  5. Elevar cobertura do `internal/installer` (44.7% -> 89.7%) com testes unitários para o ciclo de vida do MCP `google-calendar`.

### [2026-12-04] Enxugamento v0.6.0 ("Menos é Mais"), MCP Unificado e Reuso Estrito de Aba Única
- **Contexto:** O `agyo` havia acumulado workflows pessoais/redundantes (`agyo study`, `agyo google` / `internal/workspace`, `about`, `agents/`, `docs/articles/`), 3 servidores MCP separados, e um bug em que testes e chamadas de NotebookLM sem ID de aba abriam múltiplas abas `https://notebook.google.com/` na porta `9222`.
- **Decisão:**
  1. Remover `cmd/agyo/study*`, `cmd/agyo/google*`, `internal/workspace`, `internal/installer/google_mcp*`, `about`, `agents/`, `docs/articles/`, specs 10/11 e as 4 student skills extras de `templates/skills/` (mantendo apenas `templates/skills/agyo`).
  2. Unificar `notebooklm` e `computer` em `agyo mcp [--only notebooklm|computer]` (`cmd/agyo/cmd_mcp.go`), mantendo `notebooklm mcp` e `computer mcp` compatíveis, e enxugar `agyo --help` para 14 comandos principais.
  3. Bloquear a porta `9222` durante `testing.Testing()` em `internal/profile` (`isTestBlockedDefaultPort`) e garantir reuso/navegação in-place via `ensureNotebookTab` em `internal/notebook` para jamais duplicar abas no Chrome isolado.

### [2026-12-04] Distribuição Exclusiva pelo Repositório (Remoção do Homebrew)
- **Contexto:** Manter fórmula Homebrew (`Formula/agyo.rb`), script `bump-tap-formula.sh` e secret `HOMEBREW_TAP_TOKEN` adicionava superfície de manutenção desnecessária ao fluxo de releases.
- **Decisão:** Remover `Formula/`, `scripts/bump-tap-formula*`, o job `bump-tap` do `release.yml`, as referências em `README*`/`PRIVACY.md`/`CONTRIBUTING.md`, o secret `HOMEBREW_TAP_TOKEN` e `Formula/agyo.rb` no `tiagovilasboas/homebrew-tap`, deixando a instalação exclusivamente pelo repositório (`scripts/install.sh`, `go install` ou `make install`).



