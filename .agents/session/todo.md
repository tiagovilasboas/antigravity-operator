# Lista de Tarefas da Sessão

## Em Progresso ⏳

## Pendentes 📋
- [ ] Validar fluxo ponta a ponta com o usuário (abertura do NotebookLM e login Google)
- [ ] Divulgar no TabNews e LinkedIn

### Plano 08: Computer Use Híbrido (Accessibility-First + Fallback Visual)
> 📦 *Histórico compactado: 13 tarefas concluídas arquivadas em [completed-tasks-2026-11-25.md](archive/completed-tasks-2026-11-25.md)*

### Lifecycle hooks - plano: [docs/plans/01-LIFECYCLE-HOOKS-SESSION-AGENT.md](../../docs/plans/01-LIFECYCLE-HOOKS-SESSION-AGENT.md)
> 📦 *Histórico compactado: 7 tarefas concluídas arquivadas em [completed-tasks-2026-10-15.md](archive/completed-tasks-2026-10-15.md)*
> 📦 *Histórico compactado: 29 tarefas concluídas arquivadas em [completed-tasks-2026-10-15.md](archive/completed-tasks-2026-10-15.md)*
> 📦 *Histórico compactado: 10 tarefas concluídas arquivadas em [completed-tasks-2026-10-16.md](archive/completed-tasks-2026-10-16.md)*

### UX da CLI - plano: [docs/plans/02-CLI-UX-CONTRATO.md](../../docs/plans/02-CLI-UX-CONTRATO.md)
> 📦 *Histórico compactado: 8 tarefas concluídas arquivadas em [completed-tasks-2026-10-15.md](archive/completed-tasks-2026-10-15.md)*

### Release, sync e qualidade - plano: [docs/plans/03-RELEASE-SYNC-QUALIDADE.md](../../docs/plans/03-RELEASE-SYNC-QUALIDADE.md)

### Google Workspace Bridge - plano: [docs/plans/04-GOOGLE-WORKSPACE-BRIDGE.md](../../docs/plans/04-GOOGLE-WORKSPACE-BRIDGE.md)

### Gaps, Performance & Student Edition - plano: [docs/plans/05-GAPS-PERFORMANCE-STUDENT-EDITION.md](../../docs/plans/05-GAPS-PERFORMANCE-STUDENT-EDITION.md)

### Arquitetura Agentic IA BDI, SRP, DRY, Clean Code & UX - plano: [docs/plans/06-BDI-ARCHITECTURE-SRP-DRY-CLEAN-CODE.md](../../docs/plans/06-BDI-ARCHITECTURE-SRP-DRY-CLEAN-CODE.md)

### Google Calendar MCP Autônomo (Zero-Tab & MCP Nativo) - plano: [docs/plans/07-GOOGLE-CALENDAR-MCP-AUTONOMOUS.md](../../docs/plans/07-GOOGLE-CALENDAR-MCP-AUTONOMOUS.md)
> 📦 *Histórico compactado: 7 tarefas concluídas arquivadas em [completed-tasks-2026-10-19.md](archive/completed-tasks-2026-10-19.md)*

### Fora do agyo (Downshift)

## Concluídas ✅
> 📦 *Histórico compactado: 8 tarefas concluídas arquivadas em [completed-tasks-2026-10-08.md](archive/completed-tasks-2026-10-08.md)*
> 📦 *Histórico compactado: 32 tarefas concluídas arquivadas em [completed-tasks-2026-10-01.md](archive/completed-tasks-2026-10-01.md)*
> 📦 *Histórico compactado: 5 tarefas concluídas arquivadas em [completed-tasks-2026-10-08.md](archive/completed-tasks-2026-10-08.md)*
- [x] Versionamento de hooks (`lefthook.yml`, `scripts/strip-agent-attribution.sh`, `make check`, `make hooks`)
- [x] Split SRP dos 9 arquivos Go >500 linhas e sensor `TestQA_ProductionFileLineCeiling`
- [x] Enxugamento v0.6.0 (remoção de `study`, `google`/`workspace`, `about`, `agents/`, `docs/articles/` e skills extras)
- [x] Servidor MCP unificado `agyo mcp` (`cmd/agyo/cmd_mcp.go`) e CLI enxuta (14 comandos)
- [x] Correção do bug de abas duplicadas (bloqueio de porta 9222 em testes + `ensureNotebookTab` single-tab reuse)
