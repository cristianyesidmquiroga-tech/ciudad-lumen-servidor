package api

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

var tiemposPrueba = Tiempos{Hola: 5 * time.Second, Latido: time.Hour, PorSegundo: 20, Rafaga: 40}

func TestConexion_PrimeroHola(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	c := conectado(t, srv)
	if got := c.error(c.mandar("crear_sala", map[string]string{"nombre": "Ana"})); got != "sin_hola" {
		t.Fatalf("código %s", got)
	}
	if got := c.error(c.mandar("hola", map[string]int{"version": 99})); got != "version_vieja" {
		t.Fatalf("código %s", got)
	}
	c.mandar("hola", map[string]int{"version": VersionProtocolo})
	c.mandar("crear_sala", map[string]string{"nombre": "Ana"})
	c.esperar("bienvenida", nil)
}

func TestConexion_AceptaVersionUno(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	c := conectado(t, srv)
	c.mandar("hola", map[string]int{"version": 1})
	c.mandar("crear_sala", map[string]string{"nombre": "Ana"})
	c.esperar("bienvenida", nil)
	if got := c.error(c.mandar("hola", map[string]int{"version": 0})); got != "version_vieja" {
		t.Fatalf("código %s", got)
	}
}

func TestConexion_SinHolaSeCierra(t *testing.T) {
	srv, _ := servidor(t, Tiempos{Hola: 50 * time.Millisecond, Latido: time.Hour, PorSegundo: 20, Rafaga: 40})
	if c := conectado(t, srv); !c.cerrada() {
		t.Fatal("la conexión sin hola sigue abierta")
	}
}

func TestConexion_Formato(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	c := saludado(t, srv)
	c.crudo([]byte("{roto"))
	if got := c.error(0); got != "formato" {
		t.Fatalf("código %s", got)
	}
	casos := []struct {
		tipo string
		d    any
		cod  string
	}{
		{"volar", nil, "formato"},
		{"accion", map[string]string{"accion": "tirar"}, "sin_sala"},
		{"empezar", nil, "sin_sala"},
		{"crear_sala", map[string]int{"nombre": 3}, "formato"},
		{"crear_sala", map[string]string{"nombre": ""}, "nombre_rechazado"},
		{"unirse", map[string]string{"codigo": "AAAAAA", "nombre": "Leo"}, "sala_no_existe"},
	}
	for _, tc := range casos {
		if got := c.error(c.mandar(tc.tipo, tc.d)); got != tc.cod {
			t.Fatalf("%s: código %s; quería %s", tc.tipo, got, tc.cod)
		}
	}
}

func TestConexion_Origen(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	for _, malo := range []string{"https://otro.com", "http://localhost.otro.com", "http://192.168.1.5:8080"} {
		if _, err := conectar(t, srv, malo); err == nil {
			t.Fatalf("aceptó el origen %s", malo)
		}
	}
	for _, bueno := range []string{"http://localhost:5173", "http://127.0.0.1:8060", "http://localhost"} {
		if _, err := conectar(t, srv, bueno); err != nil {
			t.Fatalf("rechazó el origen %s: %v", bueno, err)
		}
	}
}

func TestConexion_MensajeGrandeCierra(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	c := saludado(t, srv)
	c.mandar("crear_sala", map[string]string{"nombre": strings.Repeat("a", 5000)})
	if !c.cerrada() {
		t.Fatal("aceptó un mensaje de más de 4 KiB")
	}
}

func TestConexion_DiezErroresCierran(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	c := saludado(t, srv)
	for range erroresPorMinuto {
		c.mandar("volar", nil)
	}
	if !c.cerrada() {
		t.Fatal("sigue abierta tras diez errores")
	}
}

func TestConexion_DemasiadosPedidos(t *testing.T) {
	srv, _ := servidor(t, tiemposPrueba)
	c := saludado(t, srv)
	for range int(tiemposPrueba.Rafaga) + 5 {
		c.mandar("latido", nil)
	}
	c.esperar("error", func(r recibido) bool { return strings.Contains(string(r.D), "demasiados_pedidos") })
}

func TestConexion_Latido(t *testing.T) {
	srv, _ := servidor(t, Tiempos{Hola: 5 * time.Second, Latido: 30 * time.Millisecond, PorSegundo: 20, Rafaga: 40})
	saludado(t, srv).esperar("latido", nil)
}

func TestConexion_CubetaSeRecupera(t *testing.T) {
	b := nuevaCubeta(TiemposLocales())
	ahora := b.ultimo
	for range 40 {
		if !b.permitir(ahora) {
			t.Fatal("cortó antes de la ráfaga")
		}
	}
	if b.permitir(ahora) {
		t.Fatal("pasó la ráfaga")
	}
	if !b.permitir(ahora.Add(time.Second / 20)) {
		t.Fatal("no se recuperó")
	}
}

type salaVista struct {
	Codigo    string
	Anfitrion int
	Yo        int
	Puestos   []struct{ Nombre, Personaje, Nivel string }
}

type fotoPrueba struct {
	Fase      string
	Yo        int
	Turno     int
	Ganador   int
	Jugadores []struct {
		Nombre   string
		Puesto   int
		Quebrado bool
		Ficha    string
	}
	Acciones []struct {
		Accion   string
		Casillas map[string]int
	} `json:"acciones_posibles"`
}

func TestConexion_DosPersonasEnUnaSala(t *testing.T) {
	srv, reg := servidor(t, tiemposPrueba)
	ana := saludado(t, srv)
	ana.mandar("crear_sala", map[string]string{"nombre": "Ana"})
	codigo := decodificar[salaVista](t, ana.esperar("sala", nil)).Codigo
	leo := saludado(t, srv)
	leo.mandar("unirse", map[string]string{"codigo": codigo, "nombre": "Leo"})
	if v := decodificar[salaVista](t, leo.esperar("sala", nil)); v.Yo != 1 || len(v.Puestos) != 2 {
		t.Fatalf("sala de Leo %+v", v)
	}
	if got := leo.error(leo.mandar("crear_sala", map[string]string{"nombre": "Leo"})); got != "ya_tienes_sala" {
		t.Fatalf("código %s", got)
	}
	if got := leo.error(leo.mandar("empezar", nil)); got != "no_eres_anfitrion" {
		t.Fatalf("código %s", got)
	}
	ana.mandar("elegir", map[string]string{"personaje": "gato", "color": "#30a46c", "ficha": "torre"})
	ana.mandar("empezar", nil)
	f := decodificar[fotoPrueba](t, leo.esperar("foto", nil))
	otro, yo := leo, ana
	if f.Turno == f.Yo {
		otro, yo = ana, leo
	}
	if got := otro.error(otro.mandar("accion", map[string]string{"accion": "tirar"})); got != "no_es_tu_turno" {
		t.Fatalf("código %s", got)
	}
	n := yo.mandar("accion", map[string]string{"accion": "tirar"})
	yo.esperar("foto", func(r recibido) bool { return r.N == n })
	_ = ana.ws.CloseNow()
	_ = leo.ws.CloseNow()
	esperarCerrada(t, reg)
}

func esperarCerrada(t *testing.T, reg interface{ Abiertas() int }) {
	t.Helper()
	for range 200 {
		if reg.Abiertas() == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("la sala sigue abierta sin nadie conectado")
}

// La prueba juega más rápido que una persona, así que sube el límite de pedidos.
func TestConexion_PartidaCompletaContraLaMaquina(t *testing.T) {
	rapido := tiemposPrueba
	rapido.PorSegundo, rapido.Rafaga = 1e6, 1e6
	srv, reg := servidor(t, rapido)
	ana := saludado(t, srv)
	ana.mandar("crear_sala", map[string]string{"nombre": "Ana"})
	ana.mandar("elegir", map[string]string{"personaje": "llama", "ficha": "paraguas"})
	ana.mandar("agregar_maquina", map[string]string{"nivel": "dificil"})
	ana.mandar("empezar", nil)
	f, eventos := jugarHastaElFin(t, ana)
	if f.Ganador < 0 || f.Jugadores[f.Ganador].Nombre != "Máquina 1 (Difícil)" || !f.Jugadores[f.Yo].Quebrado || f.Jugadores[f.Yo].Ficha != "paraguas" {
		t.Fatalf("final %+v", f)
	}
	for _, tipo := range []string{"dados", "movimiento", "subasta", "retiro", "arriendo", "quiebra", "fin"} {
		if !eventos[tipo] {
			t.Fatalf("no llegó el evento %q", tipo)
		}
	}
	_ = ana.ws.CloseNow()
	esperarCerrada(t, reg)
}

// jugarHastaElFin juega sin comprar hasta perder; tras pedir algo solo actúa con la foto que trae su n.
func jugarHastaElFin(t *testing.T, c *cliente) (fotoPrueba, map[string]bool) {
	t.Helper()
	eventos := map[string]bool{}
	esperando := 0
	limite := time.Now().Add(90 * time.Second)
	for time.Now().Before(limite) {
		r, err := c.leer()
		if err != nil {
			t.Fatal(err)
		}
		if r.T == "eventos" {
			for _, e := range decodificar[struct{ Eventos []struct{ Tipo string } }](t, r).Eventos {
				eventos[e.Tipo] = true
			}
		}
		if r.T == "error" {
			t.Fatalf("error del servidor: %s", r.D)
		}
		if r.T != "foto" || (esperando != 0 && r.N != esperando) {
			continue
		}
		esperando = 0
		f := decodificar[fotoPrueba](t, r)
		if f.Fase == "terminada" {
			return f, eventos
		}
		if a := politica(f); a != nil {
			esperando = c.mandar("accion", a)
		}
	}
	t.Fatal("la partida no terminó a tiempo")
	return fotoPrueba{}, nil
}

func politica(f fotoPrueba) map[string]any {
	var nombres []string
	for _, a := range f.Acciones {
		nombres = append(nombres, a.Accion)
	}
	for _, nombre := range []string{"pagar_deuda", "vender", "hipotecar", "quebrar", "retirarse", "no_comprar", "pagar_fianza", "tirar", "terminar_turno"} {
		i := slices.Index(nombres, nombre)
		if i < 0 {
			continue
		}
		d := map[string]any{"accion": nombre}
		for clave := range f.Acciones[i].Casillas {
			casilla, _ := strconv.Atoi(clave)
			d["casilla"] = casilla
			break
		}
		return d
	}
	return nil
}
