package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/api"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/config"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/sala"
)

const conexionesPorIP = 12

func main() {
	revisarSalud := flag.Bool("salud", false, "revisa /salud del servidor de este contenedor y sale (para HEALTHCHECK)")
	flag.Parse()
	cfg, err := config.Cargar(os.Getenv)
	if err != nil {
		slog.Error("no se pudo arrancar", "error", err)
		os.Exit(1)
	}
	if *revisarSalud {
		os.Exit(salud(cfg.Direccion))
	}
	op, cerrarRegistro, err := opciones(cfg)
	if err != nil {
		slog.Error("no se pudo abrir el registro de eventos", "error", err)
		os.Exit(1)
	}
	defer cerrarRegistro()
	acceso := api.Acceso{Origenes: cfg.Origenes, ExigirOrigen: cfg.ExigirOrigen, ProxyConfiable: cfg.ProxyConfiable, ConexionesPorIP: conexionesPorIP}
	srv := &http.Server{
		Handler:           api.Router(sala.NuevoRegistro(op), api.TiemposLocales(), acceso),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ln, err := net.Listen("tcp", cfg.Direccion)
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
	slog.Info("servidor listo", "direccion", cfg.Direccion, "ruta", "/ws", "origenes", cfg.Origenes)
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer parar()
	<-ctx.Done()
	apagar, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelar()
	_ = srv.Shutdown(apagar)
}

// opciones aplica la semilla y el registro de desarrollo; config ya los rechazó si el servidor está publicado.
func opciones(cfg config.Config) (sala.Opciones, func(), error) {
	op := sala.OpcionesLocales()
	if cfg.Semilla != nil {
		az := sala.AzarConSemilla(*cfg.Semilla)
		op.Azar, op.AzarMaquina = az, az
		slog.Warn("semilla de desarrollo activa: los dados se repiten", "semilla", *cfg.Semilla)
	}
	if cfg.RegistroEventos == "" {
		return op, func() {}, nil
	}
	f, err := os.OpenFile(cfg.RegistroEventos, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return op, nil, err
	}
	op.Registro = f
	return op, func() { _ = f.Close() }, nil
}

// salud pregunta por /salud en el puerto propio; la imagen no trae curl ni wget.
func salud(direccion string) int {
	_, puerto, _ := net.SplitHostPort(direccion)
	cliente := http.Client{Timeout: 3 * time.Second}
	res, err := cliente.Get("http://127.0.0.1:" + puerto + "/salud")
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
