package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 676 — Réplica de Dados
O papel carbono entre sistemas: cada mudança sai em todas as cópias, na ordem.

Uso:
  ara676 demo                             ensaio determinístico offline (log fictício)
  ara676 replicar <arquivo.json>          aplica o log de mudanças e mostra o
                                          resultado em JSON (estado final, conflitos,
                                          buracos, atraso) — análise local, sem rede
  ara676 replay <arquivo.json> --ate SEQ  reconstrói o estado da réplica só até
                                          o seq informado (viagem no tempo do log)
  ara676 serve [porta]                    formulário em papel carbono em
                                          http://127.0.0.1:6760
  ara676 grafico [arquivo]                gráfico SVG do atraso por seq da demo
                                          (padrão: assets/grafico.svg)
  ara676 versao                           mostra a versão
  ara676 help                             esta ajuda

Formato do log: {"nome": "...", "origem": "matriz", "destino": "filial",
"eventos": [{"seq": 1, "tabela": "clientes", "chave": "C-001",
"operacao": "insert|update|delete", "antes": {...}, "depois": {...},
"versao": 1, "origem": "matriz",
"timestamp_origem": "2026-12-15T09:00:00.000-03:00",
"timestamp_aplicacao": "2026-12-15T09:00:00.120-03:00"}]}
Também aceita a lista de eventos pura. É CDC simulado local: nenhum sistema
real é conectado; segredos (token, senha…) aparecem sempre mascarados.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 676 Réplica de Dados %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "replicar":
		if err := comandoReplicar(args[1:], nil); err != nil {
			falhar(err)
		}
	case "replay":
		arquivo, ate, err := analisarArgsReplay(args[1:])
		if err != nil {
			falhar(err)
		}
		if err := comandoReplicar([]string{arquivo}, ate); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 6760
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func analisarArgsReplay(args []string) (string, *int, error) {
	arquivo := ""
	var ate *int
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--ate":
			if i+1 >= len(args) {
				return "", nil, fmt.Errorf("--ate exige o seq (ex.: --ate 7)")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 {
				return "", nil, fmt.Errorf("seq inválido para --ate: %s", args[i])
			}
			ate = &n
		case strings.HasPrefix(a, "--ate="):
			n, err := strconv.Atoi(strings.TrimPrefix(a, "--ate="))
			if err != nil || n < 0 {
				return "", nil, fmt.Errorf("seq inválido para --ate: %s", a)
			}
			ate = &n
		case strings.HasPrefix(a, "--"):
			return "", nil, fmt.Errorf("opção desconhecida: %s", a)
		case arquivo == "":
			arquivo = a
		default:
			return "", nil, fmt.Errorf("argumento extra inesperado: %s", a)
		}
	}
	if arquivo == "" {
		return "", nil, fmt.Errorf("informe o arquivo do log (ex.: exemplo/mudancas-exemplo.json)")
	}
	if ate == nil {
		return "", nil, fmt.Errorf("replay exige --ate SEQ (ex.: replay exemplo/mudancas-exemplo.json --ate 7)")
	}
	return arquivo, ate, nil
}

func comandoReplicar(args []string, ateSeq *int) error {
	if len(args) != 1 {
		return fmt.Errorf("informe um arquivo de log (ex.: exemplo/mudancas-exemplo.json)")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	log, err := analisarLog(dados)
	if err != nil {
		return err
	}
	res := replicar(log, ateSeq)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
