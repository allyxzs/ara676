package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func logDe(t *testing.T, eventos string) *Log {
	t.Helper()
	log, err := analisarLog([]byte(eventos))
	if err != nil {
		t.Fatalf("analisarLog: %v", err)
	}
	return log
}

const evInsert = `{"seq":1,"tabela":"clientes","chave":"C-1","operacao":"insert","depois":{"nome":"Ana","cidade":"Campinas"},"versao":1,"origem":"matriz","timestamp_origem":"2026-12-15T09:00:00.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:00.100-03:00"}`

func TestDemoValoresConferidos(t *testing.T) {
	_, res := demoResultado()
	if res.Recebidos != 15 || res.Unicos != 14 || res.Aplicados != 10 ||
		res.DuplicadosIgnorados != 1 || res.ForaDeOrdem != 9 {
		t.Fatalf("contagens da demo: %+v", res)
	}
	if len(res.Buracos) != 1 || res.Buracos[0] != 13 ||
		len(res.Segurados) != 2 || res.Segurados[0] != 14 || res.Segurados[1] != 15 {
		t.Fatalf("buracos/segurados: %v %v", res.Buracos, res.Segurados)
	}
	if len(res.Conflitos) != 2 || res.Conflitos[0].Tipo != "versão divergente" ||
		res.Conflitos[1].Tipo != "delete×update" {
		t.Fatalf("conflitos da demo: %+v", res.Conflitos)
	}
	if res.Atraso.Amostras != 12 || res.Atraso.MediaMs != 195 ||
		res.Atraso.P95Ms != 420 || res.Atraso.MaximoMs != 420 || res.Atraso.MinimoMs != 60 {
		t.Fatalf("atraso da demo: %+v", res.Atraso)
	}
	if res.TotalRegistros != 4 || res.RegistrosPorTabela["clientes"] != 2 ||
		res.RegistrosPorTabela["pedidos"] != 1 || res.RegistrosPorTabela["estoque"] != 1 {
		t.Fatalf("estado final da demo: %+v", res.RegistrosPorTabela)
	}
	if got := res.EstadoFinal["clientes"]["C-001"].Dados["cidade"]; got != "Valinhos" {
		t.Fatalf("C-001 cidade = %v", got)
	}
	if got := res.EstadoFinal["clientes"]["C-002"].Dados["cidade"]; got != "Santos" {
		t.Fatalf("conflito não pode sobrescrever C-002: %v", got)
	}
	if _, existe := res.EstadoFinal["clientes"]["C-003"]; existe {
		t.Fatal("C-003 apagada não pode estar no estado final")
	}
}

func TestIdempotenciaReaplicarMesmoEvento(t *testing.T) {
	log := logDe(t, `{"eventos":[`+evInsert+`,`+evInsert+`,`+evInsert+`]}`)
	res := replicar(log, nil)
	if res.Aplicados != 1 || res.DuplicadosIgnorados != 2 || res.TotalRegistros != 1 {
		t.Fatalf("idempotência por seq: %+v", res)
	}
	// Insert idêntico com seq novo também não duplica nem quebra.
	outro := strings.Replace(evInsert, `"seq":1`, `"seq":2`, 1)
	res = replicar(logDe(t, `{"eventos":[`+evInsert+`,`+outro+`]}`), nil)
	if res.Aplicados != 1 || res.DuplicadosIgnorados != 1 || len(res.Conflitos) != 0 {
		t.Fatalf("insert idêntico: %+v", res)
	}
}

func TestOrdemReordenadaEBuracoSegura(t *testing.T) {
	ev2 := `{"seq":2,"tabela":"clientes","chave":"C-1","operacao":"update","antes":{"cidade":"Campinas"},"depois":{"nome":"Ana","cidade":"Valinhos"},"versao":2,"origem":"matriz","timestamp_origem":"2026-12-15T09:00:02.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:02.050-03:00"}`
	ev4 := `{"seq":4,"tabela":"clientes","chave":"C-1","operacao":"update","antes":{"cidade":"Valinhos"},"depois":{"nome":"Ana","cidade":"Itu"},"versao":3,"origem":"matriz","timestamp_origem":"2026-12-15T09:00:04.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:04.050-03:00"}`
	// Chega 4, 2, 1: reordena 1→2 e segura o 4 (falta o 3).
	res := replicar(logDe(t, `{"eventos":[`+ev4+`,`+ev2+`,`+evInsert+`]}`), nil)
	if res.ForaDeOrdem != 2 || res.Aplicados != 2 {
		t.Fatalf("reordenação: %+v", res)
	}
	if len(res.OrdemAplicada) != 2 || res.OrdemAplicada[0] != 1 || res.OrdemAplicada[1] != 2 {
		t.Fatalf("ordem aplicada: %v", res.OrdemAplicada)
	}
	if len(res.Buracos) != 1 || res.Buracos[0] != 3 || len(res.Segurados) != 1 || res.Segurados[0] != 4 {
		t.Fatalf("buraco/segurado: %v %v", res.Buracos, res.Segurados)
	}
	if got := res.EstadoFinal["clientes"]["C-1"].Dados["cidade"]; got != "Valinhos" {
		t.Fatalf("segurado não pode aplicar: cidade = %v", got)
	}
}

func TestConflitos(t *testing.T) {
	casos := []struct {
		nome, segundo, tipo string
	}{
		{"versão divergente de outra origem",
			`{"seq":2,"tabela":"clientes","chave":"C-1","operacao":"update","depois":{"nome":"Ana","cidade":"Santos"},"versao":1,"origem":"filial","timestamp_origem":"2026-12-15T09:00:02.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:02.050-03:00"}`,
			"versão divergente"},
		{"base divergente",
			`{"seq":2,"tabela":"clientes","chave":"C-1","operacao":"update","antes":{"cidade":"Outra"},"depois":{"nome":"Ana","cidade":"Santos"},"versao":2,"origem":"matriz","timestamp_origem":"2026-12-15T09:00:02.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:02.050-03:00"}`,
			"base divergente"},
		{"insert duplicado divergente",
			`{"seq":2,"tabela":"clientes","chave":"C-1","operacao":"insert","depois":{"nome":"Outra"},"versao":2,"origem":"filial","timestamp_origem":"2026-12-15T09:00:02.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:02.050-03:00"}`,
			"insert duplicado"},
		{"update sem insert",
			`{"seq":2,"tabela":"clientes","chave":"C-9","operacao":"update","depois":{"nome":"Sem insert"},"versao":1,"origem":"matriz","timestamp_origem":"2026-12-15T09:00:02.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:02.050-03:00"}`,
			"update sem insert"},
	}
	for _, caso := range casos {
		res := replicar(logDe(t, `{"eventos":[`+evInsert+`,`+caso.segundo+`]}`), nil)
		if len(res.Conflitos) != 1 || res.Conflitos[0].Tipo != caso.tipo {
			t.Fatalf("%s: conflitos %+v", caso.nome, res.Conflitos)
		}
		if got := res.EstadoFinal["clientes"]["C-1"].Dados["cidade"]; got != "Campinas" {
			t.Fatalf("%s: conflito sobrescreveu: %v", caso.nome, got)
		}
	}
	// delete × update e delete antigo.
	del := `{"seq":2,"tabela":"clientes","chave":"C-1","operacao":"delete","versao":2,"origem":"matriz","timestamp_origem":"2026-12-15T09:00:02.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:02.050-03:00"}`
	upd := `{"seq":3,"tabela":"clientes","chave":"C-1","operacao":"update","depois":{"nome":"Ana","cidade":"Itu"},"versao":3,"origem":"filial","timestamp_origem":"2026-12-15T09:00:03.000-03:00","timestamp_aplicacao":"2026-12-15T09:00:03.050-03:00"}`
	res := replicar(logDe(t, `{"eventos":[`+evInsert+`,`+del+`,`+upd+`]}`), nil)
	if len(res.Conflitos) != 1 || res.Conflitos[0].Tipo != "delete×update" || res.TotalRegistros != 0 {
		t.Fatalf("delete×update: %+v", res)
	}
	// Mesmo seq, conteúdo diferente: conflito, mantém o primeiro.
	divergente := strings.Replace(evInsert, "Campinas", "Santos", 1)
	res = replicar(logDe(t, `{"eventos":[`+evInsert+`,`+divergente+`]}`), nil)
	if len(res.Conflitos) != 1 || res.Conflitos[0].Tipo != "seq divergente" {
		t.Fatalf("seq divergente: %+v", res.Conflitos)
	}
}

func TestAtrasoDeterministico(t *testing.T) {
	atraso := resumirAtraso([]float64{420, 60, 120, 180, 95, 240, 310, 150, 200, 130, 260, 175})
	if atraso.MediaMs != 195 || atraso.P95Ms != 420 || atraso.MinimoMs != 60 || atraso.MaximoMs != 420 {
		t.Fatalf("atraso: %+v", atraso)
	}
	if resumirAtraso(nil).Amostras != 0 {
		t.Fatal("atraso vazio deve ter 0 amostras")
	}
}

func TestReplayAteSeq(t *testing.T) {
	log, _ := demoResultado()
	ate := 7
	res := replicar(log, &ate)
	if res.AteSeq == nil || *res.AteSeq != 7 || res.Aplicados != 7 || len(res.Conflitos) != 0 {
		t.Fatalf("replay até 7: %+v", res)
	}
	if got := res.EstadoFinal["pedidos"]["P-100"].Dados["status"]; got != "pago" {
		t.Fatalf("replay até 7: P-100 status = %v (enviado só no seq 12)", got)
	}
	if _, existe := res.EstadoFinal["clientes"]["C-003"]; existe {
		t.Fatal("C-003 só entra no seq 8, fora do replay até 7")
	}
	zero := 0
	if res := replicar(log, &zero); res.Recebidos != 0 || res.TotalRegistros != 0 {
		t.Fatalf("replay até 0 deve ser vazio: %+v", res)
	}
}

func TestSegredosMascarados(t *testing.T) {
	_, res := demoResultado()
	dados := res.EstadoFinal["clientes"]["C-001"].Dados
	if dados["token_api"] != "••••9f31" {
		t.Fatalf("token_api = %v", dados["token_api"])
	}
	saida, _ := json.Marshal(res)
	if strings.Contains(string(saida), "tok-ficticio") {
		t.Fatal("segredo cru vazou na saída JSON")
	}
	if mascararValor("senha", "abc") != "••••" || mascararValor("nome", "Ana") != "Ana" {
		t.Fatal("máscara básica falhou")
	}
	aninhado := mascararMapa(map[string]any{"config": map[string]any{"api_key": "chave-longa-1234"}})
	if aninhado["config"].(map[string]any)["api_key"] != "••••1234" {
		t.Fatalf("máscara aninhada: %+v", aninhado)
	}
}

func TestErrosDeValidacao(t *testing.T) {
	casos := []string{
		``,
		`{"eventos":[]}`,
		`{"eventos":[{"seq":0,"tabela":"t","chave":"k","operacao":"insert","depois":{"a":1},"timestamp_origem":"2026-12-15T09:00:00Z","timestamp_aplicacao":"2026-12-15T09:00:01Z"}]}`,
		`{"eventos":[{"seq":1,"tabela":"","chave":"k","operacao":"insert","depois":{"a":1},"timestamp_origem":"2026-12-15T09:00:00Z","timestamp_aplicacao":"2026-12-15T09:00:01Z"}]}`,
		`{"eventos":[{"seq":1,"tabela":"t","chave":"k","operacao":"upsert","depois":{"a":1},"timestamp_origem":"2026-12-15T09:00:00Z","timestamp_aplicacao":"2026-12-15T09:00:01Z"}]}`,
		`{"eventos":[{"seq":1,"tabela":"t","chave":"k","operacao":"update","timestamp_origem":"2026-12-15T09:00:00Z","timestamp_aplicacao":"2026-12-15T09:00:01Z"}]}`,
		`{"eventos":[{"seq":1,"tabela":"t","chave":"k","operacao":"insert","depois":{"a":1},"timestamp_origem":"ontem","timestamp_aplicacao":"2026-12-15T09:00:01Z"}]}`,
		`{"eventos":[{"seq":1,"tabela":"t","chave":"k","operacao":"insert","depois":{"a":1},"timestamp_origem":"2026-12-15T09:00:02Z","timestamp_aplicacao":"2026-12-15T09:00:01Z"}]}`,
		`não é json`,
	}
	for _, caso := range casos {
		if _, err := analisarLog([]byte(caso)); err == nil {
			t.Fatalf("esperava erro para %q", caso)
		}
	}
	// Lista pura de eventos também é aceita.
	if _, err := analisarLog([]byte(`[` + evInsert + `]`)); err != nil {
		t.Fatalf("lista pura: %v", err)
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if rodarDemo() != rodarDemo() {
		t.Fatal("demo não determinística")
	}
	g1, g2 := graficoSVG(), graficoSVG()
	if g1 != g2 {
		t.Fatal("grafico não determinístico")
	}
	for _, trecho := range []string{"ARA 676", "195,00 ms", "REPLICADO", "seq 13"} {
		if trecho == "seq 13" {
			continue // o buraco aparece no subtítulo, não como barra
		}
		if !strings.Contains(g1, trecho) {
			t.Fatalf("grafico sem %q", trecho)
		}
	}
	if !strings.Contains(g1, "buraco no seq 13") {
		t.Fatal("grafico deve citar o buraco no seq 13")
	}
}
