package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"time"
)

// Núcleo do ARA 676: análise/replay LOCAL de um log de mudanças (CDC
// simulado, rotulado como tal). Nada aqui conecta em sistema real: o
// log é o JSON que o usuário fornece, e a "réplica" é o estado
// reconstruído em memória, de forma idempotente e respeitando a ordem
// por seq. Conflito nunca sobrescreve em silêncio: fica registrado
// para decisão humana.

const rotuloCDC = "CDC simulado local — análise/replay do log fornecido, sem conectar em sistema real"

type Evento struct {
	Seq                int            `json:"seq"`
	Tabela             string         `json:"tabela"`
	Chave              string         `json:"chave"`
	Operacao           string         `json:"operacao"` // insert | update | delete
	Antes              map[string]any `json:"antes"`
	Depois             map[string]any `json:"depois"`
	Versao             int            `json:"versao,omitempty"` // 0 = ausente, usa o seq
	Origem             string         `json:"origem,omitempty"`
	TimestampOrigem    string         `json:"timestamp_origem"`
	TimestampAplicacao string         `json:"timestamp_aplicacao"`
}

type Log struct {
	Nome    string   `json:"nome,omitempty"`
	Origem  string   `json:"origem,omitempty"`
	Destino string   `json:"destino,omitempty"`
	Eventos []Evento `json:"eventos"`
}

type Conflito struct {
	Seq     int    `json:"seq"`
	Tabela  string `json:"tabela"`
	Chave   string `json:"chave"`
	Tipo    string `json:"tipo"`
	Detalhe string `json:"detalhe"`
}

type Atraso struct {
	Amostras int     `json:"amostras"`
	MinimoMs float64 `json:"minimo_ms"`
	MediaMs  float64 `json:"media_ms"`
	P95Ms    float64 `json:"p95_ms"`
	MaximoMs float64 `json:"maximo_ms"`
}

type RegistroFinal struct {
	Dados     map[string]any `json:"dados"`
	Versao    int            `json:"versao"`
	Origem    string         `json:"origem"`
	UltimoSeq int            `json:"ultimo_seq"`
}

type Resultado struct {
	Rotulo              string                              `json:"rotulo"`
	Nome                string                              `json:"nome,omitempty"`
	Origem              string                              `json:"origem,omitempty"`
	Destino             string                              `json:"destino,omitempty"`
	Recebidos           int                                 `json:"recebidos"`
	Unicos              int                                 `json:"unicos"`
	Aplicados           int                                 `json:"aplicados"`
	DuplicadosIgnorados int                                 `json:"duplicados_ignorados"`
	ForaDeOrdem         int                                 `json:"fora_de_ordem_reordenados"`
	Buracos             []int                               `json:"buracos"`
	Segurados           []int                               `json:"segurados_apos_buraco"`
	OrdemAplicada       []int                               `json:"ordem_aplicada"`
	Conflitos           []Conflito                          `json:"conflitos"`
	Atraso              Atraso                              `json:"atraso_replicacao"`
	EstadoFinal         map[string]map[string]RegistroFinal `json:"estado_final"`
	RegistrosPorTabela  map[string]int                      `json:"registros_por_tabela"`
	TotalRegistros      int                                 `json:"total_registros"`
	AteSeq              *int                                `json:"ate_seq,omitempty"`
}

// registro interno, incluindo lápide (tombstone) de delete.
type registro struct {
	dados     map[string]any
	versao    int
	origem    string
	ultimoSeq int
	apagado   bool
}

func analisarLog(dados []byte) (*Log, error) {
	dados = bytes.TrimSpace(dados)
	if len(dados) == 0 {
		return nil, fmt.Errorf("log vazio: informe o JSON de mudanças")
	}
	var log Log
	if dados[0] == '[' { // também aceita a lista de eventos pura
		if err := json.Unmarshal(dados, &log.Eventos); err != nil {
			return nil, fmt.Errorf("JSON inválido: %w", err)
		}
	} else if err := json.Unmarshal(dados, &log); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if len(log.Eventos) == 0 {
		return nil, fmt.Errorf("log sem eventos: a lista \"eventos\" está vazia")
	}
	for i := range log.Eventos {
		ev := &log.Eventos[i]
		if ev.Seq <= 0 {
			return nil, fmt.Errorf("evento %d: seq deve ser positivo (veio %d)", i+1, ev.Seq)
		}
		if strings.TrimSpace(ev.Tabela) == "" || strings.TrimSpace(ev.Chave) == "" {
			return nil, fmt.Errorf("seq %d: tabela e chave são obrigatórias", ev.Seq)
		}
		switch ev.Operacao {
		case "insert", "update":
			if len(ev.Depois) == 0 {
				return nil, fmt.Errorf("seq %d: %s exige o objeto \"depois\"", ev.Seq, ev.Operacao)
			}
		case "delete":
		default:
			return nil, fmt.Errorf("seq %d: operação inválida %q (use insert, update ou delete)", ev.Seq, ev.Operacao)
		}
		if ev.Versao < 0 {
			return nil, fmt.Errorf("seq %d: versão não pode ser negativa", ev.Seq)
		}
		if ev.Origem == "" {
			ev.Origem = log.Origem
		}
		if ev.Origem == "" {
			ev.Origem = "origem"
		}
		if _, err := atrasoMs(*ev); err != nil {
			return nil, err
		}
	}
	return &log, nil
}

func atrasoMs(ev Evento) (float64, error) {
	origem, err := time.Parse(time.RFC3339Nano, ev.TimestampOrigem)
	if err != nil {
		return 0, fmt.Errorf("seq %d: timestamp_origem inválido %q (use RFC3339, ex. 2026-12-15T09:00:00.000-03:00)", ev.Seq, ev.TimestampOrigem)
	}
	aplicacao, err := time.Parse(time.RFC3339Nano, ev.TimestampAplicacao)
	if err != nil {
		return 0, fmt.Errorf("seq %d: timestamp_aplicacao inválido %q (use RFC3339)", ev.Seq, ev.TimestampAplicacao)
	}
	ms := float64(aplicacao.Sub(origem)) / float64(time.Millisecond)
	if ms < 0 {
		return 0, fmt.Errorf("seq %d: timestamp_aplicacao anterior ao de origem (atraso negativo de %.0f ms)", ev.Seq, ms)
	}
	return ms, nil
}

func versaoEfetiva(ev Evento) int {
	if ev.Versao > 0 {
		return ev.Versao
	}
	return ev.Seq
}

// replicar aplica o log inteiro; replay, só até ateSeq (nil = tudo).
func replicar(log *Log, ateSeq *int) *Resultado {
	res := &Resultado{
		Rotulo: rotuloCDC, Nome: log.Nome, Origem: log.Origem, Destino: log.Destino,
		Buracos: []int{}, Segurados: []int{}, OrdemAplicada: []int{}, Conflitos: []Conflito{},
		EstadoFinal: map[string]map[string]RegistroFinal{}, RegistrosPorTabela: map[string]int{},
		AteSeq: ateSeq,
	}
	// Filtro do replay + contagem de fora de ordem na ordem de chegada.
	var chegada []Evento
	maiorVisto := 0
	for _, ev := range log.Eventos {
		if ateSeq != nil && ev.Seq > *ateSeq {
			continue
		}
		res.Recebidos++
		if ev.Seq < maiorVisto {
			res.ForaDeOrdem++
		}
		if ev.Seq > maiorVisto {
			maiorVisto = ev.Seq
		}
		chegada = append(chegada, ev)
	}
	// Idempotência por seq: reaplicar o mesmo evento não duplica nem
	// quebra; mesmo seq com conteúdo diferente é conflito.
	porSeq := map[int]Evento{}
	for _, ev := range chegada {
		if anterior, existe := porSeq[ev.Seq]; existe {
			if reflect.DeepEqual(anterior, ev) {
				res.DuplicadosIgnorados++
			} else {
				res.Conflitos = append(res.Conflitos, Conflito{ev.Seq, ev.Tabela, ev.Chave,
					"seq divergente", "mesmo seq já recebido com conteúdo diferente; mantida a primeira versão"})
			}
			continue
		}
		porSeq[ev.Seq] = ev
	}
	seqs := make([]int, 0, len(porSeq))
	for s := range porSeq {
		seqs = append(seqs, s)
	}
	sort.Ints(seqs) // reordena: a réplica respeita a ordem do seq
	res.Unicos = len(seqs)
	// Buracos: seq faltante segura tudo o que vem depois dele, até o
	// buraco ser preenchido — aplicar pulando quebraria a ordem.
	segurando := false
	estado := map[string]map[string]*registro{}
	var atrasos []float64
	for i, seq := range seqs {
		if i > 0 && seq > seqs[i-1]+1 {
			for falta := seqs[i-1] + 1; falta < seq; falta++ {
				res.Buracos = append(res.Buracos, falta)
			}
			segurando = true
		}
		ev := porSeq[seq]
		if segurando {
			res.Segurados = append(res.Segurados, seq)
			continue
		}
		ms, _ := atrasoMs(ev) // já validado em analisarLog
		atrasos = append(atrasos, ms)
		aplicar(ev, estado, res)
	}
	res.Atraso = resumirAtraso(atrasos)
	for tabela, chaves := range estado {
		for chave, reg := range chaves {
			if reg.apagado {
				continue // lápide não entra no estado final
			}
			if res.EstadoFinal[tabela] == nil {
				res.EstadoFinal[tabela] = map[string]RegistroFinal{}
			}
			res.EstadoFinal[tabela][chave] = RegistroFinal{
				Dados: mascararMapa(reg.dados), Versao: reg.versao,
				Origem: reg.origem, UltimoSeq: reg.ultimoSeq,
			}
			res.RegistrosPorTabela[tabela]++
			res.TotalRegistros++
		}
	}
	sort.Slice(res.Conflitos, func(i, j int) bool { return res.Conflitos[i].Seq < res.Conflitos[j].Seq })
	return res
}

func aplicar(ev Evento, estado map[string]map[string]*registro, res *Resultado) {
	if estado[ev.Tabela] == nil {
		estado[ev.Tabela] = map[string]*registro{}
	}
	atual := estado[ev.Tabela][ev.Chave]
	versao := versaoEfetiva(ev)
	conflito := func(tipo, detalhe string) {
		res.Conflitos = append(res.Conflitos, Conflito{ev.Seq, ev.Tabela, ev.Chave, tipo, detalhe})
	}
	aplicou := func() {
		res.Aplicados++
		res.OrdemAplicada = append(res.OrdemAplicada, ev.Seq)
	}
	switch ev.Operacao {
	case "insert":
		if atual != nil && !atual.apagado {
			if reflect.DeepEqual(atual.dados, ev.Depois) {
				res.DuplicadosIgnorados++ // insert idêntico: idempotente
			} else {
				conflito("insert duplicado", "chave já existe com dados diferentes; mantido o registro atual")
			}
			return
		}
		if atual != nil && atual.apagado && versao <= atual.versao {
			conflito("insert após delete antigo", "versão não supera a lápide do delete; registro segue apagado")
			return
		}
		estado[ev.Tabela][ev.Chave] = &registro{copiarMapa(ev.Depois), versao, ev.Origem, ev.Seq, false}
		aplicou()
	case "update":
		if atual == nil {
			conflito("update sem insert", "chave nunca foi inserida nesta réplica; nada aplicado")
			return
		}
		if atual.apagado {
			conflito("delete×update", "update chegou para chave já apagada; delete mantido, update registrado como conflito")
			return
		}
		if versao < atual.versao || (versao == atual.versao && !reflect.DeepEqual(atual.dados, ev.Depois)) {
			conflito("versão divergente", fmt.Sprintf(
				"versão %d de %q não supera a versão %d de %q já aplicada; mantido o registro atual",
				versao, ev.Origem, atual.versao, atual.origem))
			return
		}
		if versao == atual.versao { // mesmo conteúdo: idempotente
			res.DuplicadosIgnorados++
			return
		}
		for campo, esperado := range ev.Antes {
			if !reflect.DeepEqual(atual.dados[campo], esperado) {
				conflito("base divergente", fmt.Sprintf(
					"campo %q na réplica não bate com o \"antes\" do evento; update não aplicado", campo))
				return
			}
		}
		estado[ev.Tabela][ev.Chave] = &registro{copiarMapa(ev.Depois), versao, ev.Origem, ev.Seq, false}
		aplicou()
	case "delete":
		if atual == nil || atual.apagado {
			res.DuplicadosIgnorados++ // apagar o que já não existe: idempotente
			return
		}
		if versao < atual.versao {
			conflito("delete antigo", fmt.Sprintf(
				"delete versão %d é anterior à versão %d já aplicada; registro mantido", versao, atual.versao))
			return
		}
		atual.apagado = true
		atual.versao = versao
		atual.origem = ev.Origem
		atual.ultimoSeq = ev.Seq
		aplicou()
	}
}

func resumirAtraso(atrasos []float64) Atraso {
	if len(atrasos) == 0 {
		return Atraso{}
	}
	ordenados := append([]float64{}, atrasos...)
	sort.Float64s(ordenados)
	soma := 0.0
	for _, v := range ordenados {
		soma += v
	}
	// p95 determinístico: nearest-rank, ceil(0,95 × n).
	indice := int(math.Ceil(0.95*float64(len(ordenados)))) - 1
	return Atraso{
		Amostras: len(ordenados),
		MinimoMs: arredondar2(ordenados[0]),
		MediaMs:  arredondar2(soma / float64(len(ordenados))),
		P95Ms:    arredondar2(ordenados[indice]),
		MaximoMs: arredondar2(ordenados[len(ordenados)-1]),
	}
}

func arredondar2(v float64) float64 { return math.Round(v*100) / 100 }

func copiarMapa(m map[string]any) map[string]any {
	copia := make(map[string]any, len(m))
	for k, v := range m {
		copia[k] = v
	}
	return copia
}

// Segredos sempre mascarados na saída, na UI e no estado final.
func ehSegredo(chave string) bool {
	c := strings.ToLower(chave)
	for _, trecho := range []string{"senha", "password", "token", "secret", "segredo",
		"chave_api", "api_key", "apikey", "authorization", "credencial"} {
		if strings.Contains(c, trecho) {
			return true
		}
	}
	return false
}

func mascararValor(chave string, valor any) any {
	if !ehSegredo(chave) {
		return mascararGenerico(valor)
	}
	if texto, ok := valor.(string); ok && len(texto) > 4 {
		return "••••" + texto[len(texto)-4:]
	}
	return "••••"
}

func mascararGenerico(valor any) any {
	switch v := valor.(type) {
	case map[string]any:
		return mascararMapa(v)
	case []any:
		saida := make([]any, len(v))
		for i, item := range v {
			saida[i] = mascararGenerico(item)
		}
		return saida
	default:
		return valor
	}
}

func mascararMapa(m map[string]any) map[string]any {
	saida := make(map[string]any, len(m))
	for k, v := range m {
		saida[k] = mascararValor(k, v)
	}
	return saida
}

func formatarMs(v float64) string {
	return strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1) + " ms"
}

func tabelasOrdenadas(res *Resultado) []string {
	tabelas := make([]string, 0, len(res.EstadoFinal))
	for t := range res.EstadoFinal {
		tabelas = append(tabelas, t)
	}
	sort.Strings(tabelas)
	return tabelas
}
