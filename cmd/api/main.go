package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/api"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/sala"
)

// direccion es solo de este PC: el wifi de la casa está como red pública.
const direccion = "127.0.0.1:8080"

func main() {
	srv := &http.Server{
		Addr:              direccion,
		Handler:           api.Router(sala.NuevoRegistro(sala.OpcionesLocales()), api.TiemposLocales()),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ln, err := net.Listen("tcp", direccion)
	if err != nil {
		slog.Error("no se pudo abrir el puerto; ¿hay otro servidor prendido?", "error", err)
		os.Exit(1)
	}
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("el servidor se cayó", "error", err)
			os.Exit(1)
		}
	}()
	slog.Info("servidor listo", "url", "ws://"+direccion+"/ws")
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	<-ctx.Done()
	apagar, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	_ = srv.Shutdown(apagar)
}
