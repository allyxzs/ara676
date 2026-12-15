# ARA 676 — Réplica de Dados

![Demonstração do ARA 676: formulário em papel carbono carimbando mudanças](assets/demo.gif)

<img src="assets/logo.svg" alt="Logo do ARA 676: folhas de papel carbono com carimbo REPLICADO" width="120">

**O papel carbono entre sistemas: cada mudança sai em todas as cópias, na ordem.**

Agente da família ARA 6xx (Automação & Integrações), em Go só com a
biblioteca padrão, local e privado: roda na sua máquina, em
`127.0.0.1:6760`, sem rede externa, sem CDN e sem telemetria.

> **Honestidade primeiro:** isto é **CDC simulado local**. O ARA 676
> **não conecta em nenhum sistema ou banco real** — ele analisa e faz
> replay, na sua máquina, do log de mudanças (JSON) que você fornecer,
> reconstruindo o estado que uma réplica teria. Serve para estudar,
> auditar e ensaiar uma replicação antes de ligá-la de verdade.

## O que faz

Recebe um log de mudanças no estilo *change data capture* — eventos
com `seq`, `tabela`, `chave`, operação (`insert`/`update`/`delete`),
`antes`/`depois`, `versao`, `origem` e os timestamps de origem e de
aplicação — e aplica a réplica em memória com as regras que uma
replicação séria precisa ter:

- **Idempotência:** reaplicar o mesmo evento (mesmo `seq`) não duplica
  nem quebra; insert idêntico e delete de chave já apagada também são
  ignorados com registro. Mesmo `seq` com conteúdo diferente vira
  conflito (`seq divergente`), mantendo a primeira versão.
- **Ordem por `seq`:** eventos fora de ordem são reordenados antes de
  aplicar. Se falta um `seq` (**buraco**), tudo o que vem depois fica
  **segurado** — não aplicado — até o buraco fechar, porque aplicar
  pulando quebraria a ordem.
- **Conflitos detectados, nunca sobrescritos em silêncio:** versão
  divergente (mesma chave, versão que não supera a aplicada, origens
  distintas), `delete×update`, base divergente (o `antes` não bate com
  a réplica), insert duplicado divergente, update sem insert, delete
  antigo. Cada conflito sai listado com seq, tabela/chave e o motivo;
  a decisão final é humana.
- **Atraso de replicação:** média, p95 (nearest-rank determinístico),
  máximo e mínimo em milissegundos, a partir dos timestamps do log.
- **Replay num ponto:** reconstrói o estado da réplica só até um `seq`
  (`replay arquivo.json --ate 7`) — a viagem no tempo do log.
- **Estado final por tabela/chave**, com versão, origem e último seq
  de cada registro (lápides de delete fora do estado final).
- **Segredos mascarados** em toda saída, UI e estado: campos como
  `token_api`, `senha`, `api_key` aparecem como `••••9f31`.

## Exemplo conferido (demo)

A demo é determinística e offline, com dados fictícios fixos e data de
referência 2026-12-15 (`exemplo/mudancas-exemplo.json`, embutido no
binário). Saída real de `./bin/ara676 demo`:

```text
ARA 676 — Réplica de Dados · papel carbono entre sistemas
Réplica matriz → filial (exemplo fictício, CDC simulado) (data de referência fixa: 2026-12-15)
CDC simulado local — análise/replay do log fornecido, sem conectar em sistema real.

Recebidos: 15 eventos · únicos: 14 · aplicados: 10 · duplicados ignorados: 1
Fora de ordem reordenados: 9 · ordem aplicada: 1, 2, 3, 4, 5, 6, 7, 8, 10, 12
Buracos no seq: 13 → segurados após o buraco: 14, 15 (não aplicados até o buraco fechar)
Conflitos: 2 (nunca sobrescrevem em silêncio)
  seq 9 · clientes/C-002 · versão divergente — versão 1 de "filial" não supera a versão 1 de "matriz" já aplicada; mantido o registro atual
  seq 11 · clientes/C-003 · delete×update — update chegou para chave já apagada; delete mantido, update registrado como conflito
Atraso de replicação (12 amostras avaliadas): média 195,00 ms · p95 420,00 ms · máx 420,00 ms · mín 60,00 ms
Estado final da réplica: 4 registros em 3 tabelas
  clientes/C-001 (v2, matriz, seq 4): cidade=Valinhos · nome=Ana Fictícia · plano=pro · token_api=••••9f31
  clientes/C-002 (v1, matriz, seq 2): cidade=Santos · nome=Bruno Fictício · plano=basico
  estoque/SKU-9 (v2, matriz, seq 6): produto=Caderno fictício · quantidade=37
  pedidos/P-100 (v3, matriz, seq 12): cliente=C-001 · status=enviado · total=249.9
```

Ou seja: dos 15 eventos recebidos (embaralhados, com o seq 5
duplicado), 10 foram aplicados na ordem do seq; o seq 9 (update da
filial com versão divergente) e o seq 11 (update depois do delete)
viraram conflito sem sobrescrever nada; falta o seq 13, então os seq
14 e 15 ficaram segurados. Atraso médio de 195,00 ms, p95 e máximo de
420,00 ms. Estado final: 4 registros (clientes 2, pedidos 1, estoque 1).

![Print da interface: formulário em papel carbono com vias branca, rosa, amarela e azul](assets/print.png)

![Gráfico do atraso de replicação por seq, gerado pelo próprio código](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências). O lançador
compila o binário na primeira chamada:

```sh
./bin/ara676 demo                                        # ensaio determinístico offline
./bin/ara676 replicar exemplo/mudancas-exemplo.json      # resultado completo em JSON
./bin/ara676 replay exemplo/mudancas-exemplo.json --ate 7  # estado só até o seq 7
./bin/ara676 serve                                       # formulário em http://127.0.0.1:6760
./bin/ara676 grafico                                     # regenera assets/grafico.svg
./bin/ara676 --version
./bin/ara676 help
```

Ou via Makefile: `make demo`, `make serve`, `make test`,
`make grafico`, `make assets`, `make check`, `make clean`.

Na página web, a interface é um **formulário em papel carbono**: a
folha branca (origem) fica sobre o carbono escuro e as vias rosa
(réplica), amarela (conferência) e azul (arquivo/replay), deslocadas
como numa pilha de verdade. Digitar na folha branca faz a escrita
aparecer, cada vez mais fraca, nas cópias; o botão de carimbar
percorre as mudanças reais da demo batendo o carimbo **REPLICADO**,
**CONFLITO** ou **SEGURADO**. Abaixo, a conferência das vias e o log
em JSON editável para replicar o seu próprio log.

## Formato do log

```json
{
  "nome": "Réplica matriz → filial",
  "origem": "matriz",
  "destino": "filial",
  "eventos": [
    {
      "seq": 1, "tabela": "clientes", "chave": "C-001",
      "operacao": "insert",
      "antes": null,
      "depois": {"nome": "Ana Fictícia", "cidade": "Campinas"},
      "versao": 1, "origem": "matriz",
      "timestamp_origem": "2026-12-15T09:00:00.000-03:00",
      "timestamp_aplicacao": "2026-12-15T09:00:00.120-03:00"
    }
  ]
}
```

Também aceita a lista de eventos pura (`[ {...}, {...} ]`). `versao` é
opcional (ausente, usa o `seq`); `origem` do evento é opcional
(herda a do log). Timestamps em RFC3339; aplicação anterior à origem
é erro de validação, assim como `seq` não positivo, operação fora de
`insert`/`update`/`delete` e `insert`/`update` sem o objeto `depois`.

## API local

Servidor só em `127.0.0.1:6760`, corpo limitado a 1 MiB,
`Cache-Control: no-store`:

| Rota | Método | Resposta |
| --- | --- | --- |
| `/` | GET | formulário em papel carbono |
| `/api/health` | GET | `{"ok":true,"agente":"ara676","porta":6760}` |
| `/api/demo` | GET | resultado completo da demo em JSON |
| `/api/replicar` | POST | corpo = JSON do log; devolve o resultado da réplica (400 com `{"erro": ...}` se o log for inválido) |

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + diff do grafico.svg + demo + replicar/replay no exemplo
```

13 testes cobrindo o núcleo (valores conferidos da demo,
idempotência, reordenação, buraco segurando o restante, os tipos de
conflito, atraso determinístico, replay até um seq, máscara de
segredos, erros de validação), demo/gráfico determinísticos byte a
byte e o servidor via `httptest` (health, demo, POST, página).

## Privacidade

Tudo local: o log que você fornece é analisado em memória, nesta
máquina; nada é enviado para a nuvem, nenhum sistema real é
conectado, não há telemetria nem CDN. Segredos presentes no log
aparecem sempre mascarados na saída, na UI e no estado final.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
