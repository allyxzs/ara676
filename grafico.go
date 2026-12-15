package main

import (
	"fmt"
	"html"
	"sort"
	"strings"
)

// graficoSVG desenha o atraso de replicação por seq da demo, como
// barras carimbadas nas folhas coloridas do papel carbono: azul =
// aplicado, rosa = conflito, amarelo = segurado após o buraco.
// Determinístico byte a byte (sem relógio, sem aleatório).
func graficoSVG() string {
	log, res := demoResultado()
	aplicados := map[int]bool{}
	for _, s := range res.OrdemAplicada {
		aplicados[s] = true
	}
	conflitos := map[int]bool{}
	for _, c := range res.Conflitos {
		conflitos[c.Seq] = true
	}
	segurados := map[int]bool{}
	for _, s := range res.Segurados {
		segurados[s] = true
	}
	porSeq := map[int]Evento{}
	for _, ev := range log.Eventos {
		if _, existe := porSeq[ev.Seq]; !existe {
			porSeq[ev.Seq] = ev
		}
	}
	seqs := make([]int, 0, len(porSeq))
	for s := range porSeq {
		seqs = append(seqs, s)
	}
	sort.Ints(seqs)

	const (
		largura = 960
		altura  = 460
		baseY   = 392
		topoY   = 118
		esqX    = 76
		dirX    = 912
	)
	maxMs := res.Atraso.MaximoMs
	for _, s := range seqs {
		if ms, _ := atrasoMs(porSeq[s]); ms > maxMs {
			maxMs = ms
		}
	}
	if maxMs <= 0 {
		maxMs = 1
	}
	passo := float64(dirX-esqX) / float64(len(seqs))
	largBarra := passo * 0.58

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Atraso de replicação por seq da demo do ARA 676">`+"\n", largura, altura, largura, altura)
	// Pilha de folhas: azul, amarela, rosa, carbono escuro, branca.
	b.WriteString(`<rect width="960" height="460" fill="#4c4438"/>` + "\n")
	b.WriteString(`<rect x="42" y="36" width="876" height="396" rx="4" fill="#b9d2e8"/>` + "\n")
	b.WriteString(`<rect x="34" y="29" width="876" height="396" rx="4" fill="#f4e3a1"/>` + "\n")
	b.WriteString(`<rect x="26" y="22" width="876" height="396" rx="4" fill="#f3c6cf"/>` + "\n")
	b.WriteString(`<rect x="20" y="16" width="876" height="396" rx="4" fill="#2b2b30"/>` + "\n")
	b.WriteString(`<rect x="14" y="10" width="876" height="396" rx="4" fill="#fdfcf7" stroke="#c9c2b2"/>` + "\n")
	// Furos de arquivamento da folha branca.
	for _, y := range []int{70, 208, 346} {
		fmt.Fprintf(&b, `<circle cx="38" cy="%d" r="8" fill="#4c4438" stroke="#c9c2b2"/>`+"\n", y)
	}
	b.WriteString(`<text x="452" y="48" text-anchor="middle" font-family="Georgia,serif" font-size="24" fill="#33302a">ARA 676 — atraso de replicação por seq</text>` + "\n")
	fmt.Fprintf(&b, `<text x="452" y="72" text-anchor="middle" font-family="monospace" font-size="13" fill="#6b6557">média %s · p95 %s · máx %s · %d aplicados · %d conflitos · buraco no seq %s</text>`+"\n",
		formatarMs(res.Atraso.MediaMs), formatarMs(res.Atraso.P95Ms), formatarMs(res.Atraso.MaximoMs),
		res.Aplicados, len(res.Conflitos), juntarSeqs(res.Buracos))
	// Linha da média e eixo.
	yMedia := float64(baseY) - (res.Atraso.MediaMs/maxMs)*float64(baseY-topoY)
	fmt.Fprintf(&b, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#b02a26" stroke-width="2" stroke-dasharray="7 5"/>`+"\n", esqX, yMedia, dirX-24, yMedia)
	fmt.Fprintf(&b, `<text x="%d" y="%.1f" font-family="monospace" font-size="12" fill="#b02a26">média %s</text>`+"\n", dirX-128, yMedia-8, formatarMs(res.Atraso.MediaMs))
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#33302a" stroke-width="2"/>`+"\n", esqX, baseY, dirX-24, baseY)

	for i, seq := range seqs {
		ev := porSeq[seq]
		ms, _ := atrasoMs(ev)
		h := (ms / maxMs) * float64(baseY-topoY)
		x := float64(esqX) + float64(i)*passo + (passo-largBarra)/2
		cor, rotulo := "#5b84ae", "aplicado"
		if conflitos[seq] {
			cor, rotulo = "#d16a7e", "conflito"
		}
		if segurados[seq] {
			cor, rotulo = "#d9b23c", "segurado"
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s" stroke="#33302a" stroke-width="1"><title>seq %d · %s/%s · %s · %s · %s</title></rect>`+"\n",
			x, float64(baseY)-h, largBarra, h, cor, seq,
			html.EscapeString(ev.Tabela), html.EscapeString(ev.Chave),
			html.EscapeString(ev.Operacao), rotulo, formatarMs(ms))
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="monospace" font-size="11" fill="#33302a">%.0f</text>`+"\n",
			x+largBarra/2, float64(baseY)-h-6, ms)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" text-anchor="middle" font-family="monospace" font-size="12" fill="#33302a">%d</text>`+"\n",
			x+largBarra/2, baseY+20, seq)
	}
	b.WriteString(`<text x="452" y="436" text-anchor="middle" font-family="monospace" font-size="12" fill="#6b6557">seq → · azul aplicado · rosa conflito · amarelo segurado após o buraco · CDC simulado local</text>` + "\n")
	// Carimbo.
	b.WriteString(`<g transform="rotate(-8 790 92)"><rect x="700" y="70" width="180" height="42" rx="6" fill="none" stroke="#b02a26" stroke-width="3"/><text x="790" y="98" text-anchor="middle" font-family="monospace" font-size="19" font-weight="bold" fill="#b02a26">REPLICADO</text></g>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
