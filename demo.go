package main

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"
)

// Demo determinística offline: o log fictício de
// exemplo/mudancas-exemplo.json, embutido no binário. Data de
// referência fixa: 2026-12-15 (timestamps do próprio exemplo).

//go:embed exemplo/mudancas-exemplo.json
var logExemplo []byte

func demoResultado() (*Log, *Resultado) {
	log, err := analisarLog(logExemplo)
	if err != nil {
		panic("log de exemplo inválido: " + err.Error())
	}
	return log, replicar(log, nil)
}

func resumoTexto(res *Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Recebidos: %d eventos · únicos: %d · aplicados: %d · duplicados ignorados: %d\n",
		res.Recebidos, res.Unicos, res.Aplicados, res.DuplicadosIgnorados)
	fmt.Fprintf(&b, "Fora de ordem reordenados: %d · ordem aplicada: %s\n",
		res.ForaDeOrdem, juntarSeqs(res.OrdemAplicada))
	if len(res.Buracos) > 0 {
		fmt.Fprintf(&b, "Buracos no seq: %s → segurados após o buraco: %s (não aplicados até o buraco fechar)\n",
			juntarSeqs(res.Buracos), juntarSeqs(res.Segurados))
	} else {
		b.WriteString("Buracos no seq: nenhum\n")
	}
	fmt.Fprintf(&b, "Conflitos: %d (nunca sobrescrevem em silêncio)\n", len(res.Conflitos))
	for _, c := range res.Conflitos {
		fmt.Fprintf(&b, "  seq %d · %s/%s · %s — %s\n", c.Seq, c.Tabela, c.Chave, c.Tipo, c.Detalhe)
	}
	fmt.Fprintf(&b, "Atraso de replicação (%d amostras avaliadas): média %s · p95 %s · máx %s · mín %s\n",
		res.Atraso.Amostras, formatarMs(res.Atraso.MediaMs), formatarMs(res.Atraso.P95Ms),
		formatarMs(res.Atraso.MaximoMs), formatarMs(res.Atraso.MinimoMs))
	fmt.Fprintf(&b, "Estado final da réplica: %d registros em %d tabelas\n", res.TotalRegistros, len(res.EstadoFinal))
	for _, tabela := range tabelasOrdenadas(res) {
		chaves := make([]string, 0, len(res.EstadoFinal[tabela]))
		for chave := range res.EstadoFinal[tabela] {
			chaves = append(chaves, chave)
		}
		sort.Strings(chaves)
		for _, chave := range chaves {
			reg := res.EstadoFinal[tabela][chave]
			fmt.Fprintf(&b, "  %s/%s (v%d, %s, seq %d): %s\n",
				tabela, chave, reg.Versao, reg.Origem, reg.UltimoSeq, mapaTexto(reg.Dados))
		}
	}
	return b.String()
}

func rodarDemo() string {
	_, res := demoResultado()
	var b strings.Builder
	b.WriteString("ARA 676 — Réplica de Dados · papel carbono entre sistemas\n")
	fmt.Fprintf(&b, "%s (data de referência fixa: 2026-12-15)\n", res.Nome)
	fmt.Fprintf(&b, "%s.\n\n", rotuloCDC)
	b.WriteString(resumoTexto(res))
	b.WriteString("\nReaplicar o mesmo log não duplica nada (idempotente por seq), e o replay\n")
	b.WriteString("reconstrói o estado num ponto: ./bin/ara676 replay exemplo/mudancas-exemplo.json --ate 7\n")
	return b.String()
}

func juntarSeqs(seqs []int) string {
	partes := make([]string, len(seqs))
	for i, s := range seqs {
		partes[i] = fmt.Sprint(s)
	}
	if len(partes) == 0 {
		return "—"
	}
	return strings.Join(partes, ", ")
}

func mapaTexto(m map[string]any) string {
	chaves := make([]string, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	partes := make([]string, 0, len(chaves))
	for _, k := range chaves {
		partes = append(partes, fmt.Sprintf("%s=%v", k, m[k]))
	}
	return strings.Join(partes, " · ")
}
