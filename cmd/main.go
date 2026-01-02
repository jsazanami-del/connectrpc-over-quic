package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/quic-go/quic-go/http3"

	"github.com/jsazanami-del/connectrpc-over-quic/internal"
	"github.com/jsazanami-del/connectrpc-over-quic/pkg/gen/http3test/v1/http3testv1connect"
)

func main() {
	ctx := context.Background()

	mux := http.NewServeMux()
	mux.Handle(http3testv1connect.NewTestServiceHandler(
		internal.NewTestService(),
	))

	addr := "127.0.0.1:6660"

	h3Server := &http3.Server{
		Addr:    addr,
		Handler: mux,
	}

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("listening and serving", "address", addr)
		if err := h3Server.ListenAndServeTLS("cert.pem", "key.pem"); err != nil {
			slog.Error("failed to listen and serve", "error", err)
			os.Exit(1)
		}
	}()

	<-signalChan
	slog.Info("shutting down")
	h3Server.Shutdown(ctx)
	os.Exit(0)
}
