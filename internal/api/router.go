package api

import (
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/sala"
)

// Acceso dice quién puede conectarse: orígenes del juego web, si hay proxy delante y cuántas conexiones por IP.
// ExigirOrigen rechaza a quien no manda Origin; va activo cuando el servidor está publicado.
type Acceso struct {
	Origenes        []string
	ExigirOrigen    bool
	ProxyConfiable  bool
	ConexionesPorIP int
}

type manejador struct {
	reg     *sala.Registro
	tiempos Tiempos
	acceso  Acceso
	mu      sync.Mutex
	porIP   map[string]int
}

func Router(reg *sala.Registro, t Tiempos, a Acceso) http.Handler {
	m := &manejador{reg: reg, tiempos: t, acceso: a, porIP: map[string]int{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", m.ws)
	mux.HandleFunc("GET /salud", salud)
	return mux
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

// ipDe usa la IP que agregó el proxy (la última de X-Forwarded-For) solo si hay un proxy confiable delante.
func (m *manejador) ipDe(r *http.Request) string {
	if m.acceso.ProxyConfiable {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			partes := strings.Split(xff, ",")
			return strings.TrimSpace(partes[len(partes)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (m *manejador) entrar(ip string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.porIP[ip] >= m.acceso.ConexionesPorIP {
		return false
	}
	m.porIP[ip]++
	return true
}

func (m *manejador) salir(ip string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.porIP[ip]--; m.porIP[ip] <= 0 {
		delete(m.porIP, ip)
	}
}
