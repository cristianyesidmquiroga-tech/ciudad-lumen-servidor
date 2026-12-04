package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRouter_Salud(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	res, err := http.Get(srv.URL + "/salud")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	cuerpo, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK || string(cuerpo) != "ok" {
		t.Fatalf("salud %d %q", res.StatusCode, cuerpo)
	}
}

func TestRouter_OrigenesDeProduccion(t *testing.T) {
	srv, _ := servidorCon(t, tiemposPrueba, Acceso{Origenes: []string{"juego.dominio.co"}, ExigirOrigen: true, ConexionesPorIP: 12}, 0)
	if _, err := conectar(t, srv, "https://juego.dominio.co"); err != nil {
		t.Fatalf("rechazó el dominio del juego: %v", err)
	}
	for _, malo := range []string{"", "http://localhost:5173", "https://juego.dominio.co.otro.com"} {
		if _, err := conectar(t, srv, malo); err == nil {
			t.Fatalf("aceptó %s", malo)
		}
	}
}

func TestRouter_ConexionesPorIP(t *testing.T) {
	srv, _ := servidorCon(t, tiemposPrueba, Acceso{Origenes: accesoPrueba.Origenes, ConexionesPorIP: 2}, 0)
	a := conectado(t, srv)
	conectado(t, srv)
	if _, err := conectar(t, srv, ""); err == nil {
		t.Fatal("aceptó una tercera conexión desde la misma IP")
	}
	_ = a.ws.CloseNow()
	for range 100 {
		if _, err := conectar(t, srv, ""); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no liberó el cupo al cerrar")
}

func TestRouter_IPDetrasDelProxy(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/ws", nil)
	r.RemoteAddr = "10.0.0.2:5555"
	r.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.7")
	sinProxy := &manejador{acceso: Acceso{}}
	conProxy := &manejador{acceso: Acceso{ProxyConfiable: true}}
	if got := sinProxy.ipDe(r); got != "10.0.0.2" {
		t.Fatalf("sin proxy usó %s", got)
	}
	if got := conProxy.ipDe(r); got != "203.0.113.7" {
		t.Fatalf("con proxy usó %s", got)
	}
}

func TestRouter_IPDetrasDeCloudflare(t *testing.T) {
	conProxy := &manejador{acceso: Acceso{ProxyConfiable: true}}
	casos := []struct {
		nombre, xff, cf, quiere string
	}{
		{"borde de Cloudflare: vale CF-Connecting-IP", "190.0.0.1, 172.70.1.2", "190.0.0.1", "190.0.0.1"},
		{"borde IPv6 de Cloudflare", "x, 2606:4700::1", "190.0.0.9", "190.0.0.9"},
		{"sin pasar por Cloudflare no se cree la cabecera", "203.0.113.7", "1.2.3.4", "203.0.113.7"},
		{"IPv6 del jugador se agrupa por /64", "x, 172.70.1.2", "2001:db8:1:2:aaaa::1", "2001:db8:1:2::/64"},
		{"IPv6 sin Cloudflare también", "2001:db8:1:2:ffff::9", "", "2001:db8:1:2::/64"},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/ws", nil)
			r.RemoteAddr = "10.0.0.2:5555"
			r.Header.Set("X-Forwarded-For", tc.xff)
			if tc.cf != "" {
				r.Header.Set("CF-Connecting-IP", tc.cf)
			}
			if got := conProxy.ipDe(r); got != tc.quiere {
				t.Fatalf("usó %s; quería %s", got, tc.quiere)
			}
		})
	}
	sinProxy := &manejador{acceso: Acceso{}}
	r := httptest.NewRequest(http.MethodGet, "/ws", nil)
	r.RemoteAddr = "[2001:db8::5]:4000"
	r.Header.Set("CF-Connecting-IP", "1.1.1.1")
	if got := sinProxy.ipDe(r); got != "2001:db8::/64" {
		t.Fatalf("sin proxy usó %s", got)
	}
}

func TestRouter_ServidorLleno(t *testing.T) {
	srv, _ := servidorCon(t, tiemposPrueba, accesoPrueba, 1)
	ana := saludado(t, srv)
	ana.mandar("crear_sala", map[string]string{"nombre": "Ana"})
	ana.esperar("bienvenida", nil)
	leo := saludado(t, srv)
	if got := leo.error(leo.mandar("crear_sala", map[string]string{"nombre": "Leo"})); got != "servidor_lleno" {
		t.Fatalf("código %s", got)
	}
}
