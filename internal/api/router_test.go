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
