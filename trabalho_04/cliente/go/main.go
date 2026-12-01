package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"loja-cliente-go/internal/loja"
	"loja-cliente-go/internal/ui"
)

func valorEnv(chave, padrao string) string {
	if v := os.Getenv(chave); v != "" {
		return v
	}
	return padrao
}

func main() {
	urlPadrao := valorEnv("LOJA_API_URL", "http://localhost:8000")
	idPadrao := valorEnv("LOJA_CLIENT_ID", "cli-go")

	urlBase := flag.String("url", urlPadrao, "Endereço base do servidor REST (ex.: http://192.168.0.10:8000)")
	prefixoID := flag.String("id", idPadrao, "Prefixo enviado no cabeçalho X-Request-ID")
	modoDemo := flag.Bool("demo", false, "Executa a demonstração automatizada dos 3 objetos distribuídos e encerra")
	timeoutSeg := flag.Int("timeout", 10, "Tempo limite em segundos por requisição HTTP")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Cliente Go — Loja de Roupas (Web Service REST)\n\nUso:\n  go run . [opções]\n\nOpções:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	cliente := loja.NovoLojaCliente(loja.OpcoesClienteHTTP{
		URLBase:          *urlBase,
		PrefixoRequestID: *prefixoID,
		Timeout:          time.Duration(*timeoutSeg) * time.Second,
	})

	ctx := context.Background()

	if *modoDemo {
		if err := ui.ExecutarDemo(ctx, cliente); err != nil {
			ui.ImprimirErro(err)
			os.Exit(1)
		}
		return
	}

	ui.ExecutarMenuInterativo(ctx, cliente, os.Stdin)
}
