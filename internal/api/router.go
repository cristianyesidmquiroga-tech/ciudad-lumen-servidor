package api

import (
	"net/http"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/sala"
)

// origenesPermitidos solo deja páginas servidas desde este PC; Godot de escritorio no manda Origin.
var origenesPermitidos = []string{"localhost", "localhost:*", "127.0.0.1", "127.0.0.1:*"}

type manejador struct {
	reg     *sala.Registro
	tiempos Tiempos
}

func Router(reg *sala.Registro, t Tiempos) http.Handler {
	m := manejador{reg: reg, tiempos: t}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", m.ws)
	return mux
}
