# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 676 — Réplica de Dados (Go, só biblioteca padrão),
  da família 6xx de Automação & Integrações.
- Análise/replay local de log de mudanças (CDC simulado, rotulado como
  tal — nenhum sistema real é conectado): eventos com seq, tabela,
  chave, operação insert/update/delete, antes/depois, versão, origem
  e timestamps de origem e aplicação.
- Réplica idempotente por seq (reaplicar não duplica nem quebra;
  mesmo seq com conteúdo diferente é conflito), ordem respeitada com
  reordenação dos fora de ordem e buracos que seguram o restante.
- Conflitos detectados sem sobrescrever: versão divergente entre
  origens, delete×update, base divergente, insert duplicado
  divergente, update sem insert, delete antigo.
- Atraso de replicação (média/p95/máx/mín determinísticos), replay
  até um seq, estado final por tabela/chave e segredos mascarados.
- CLI `demo` (determinística, offline, dados fictícios fixos),
  `replicar`, `replay --ate SEQ`, `serve`, `grafico`, `versao` e
  `help`; gráfico SVG do atraso por seq gerado pelo próprio código,
  determinístico byte a byte.
- Formulário em papel carbono em `127.0.0.1:6760`: folha branca sobre
  carbono escuro e vias rosa/amarela/azul, escrita que atravessa para
  as cópias ao digitar, carimbo REPLICADO/CONFLITO/SEGURADO
  percorrendo a demo e JSON editável chamando `/api/replicar`; API com
  `/api/health` e `/api/demo`.
