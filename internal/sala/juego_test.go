package sala

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

// partidaDeDos empieza una partida de Ana y Leo y devuelve primero a quien tiene el turno.
func partidaDeDos(t *testing.T, op Opciones) (*Sala, *persona, *persona) {
	t.Helper()
	r := NuevoRegistro(op)
	s, ana := crearSala(t, r, "Ana")
	leo := nuevaPersona()
	_, err := r.Unirse(s.Codigo, "Leo", leo.Cliente)
	ok(t, err)
	ok(t, s.Empezar(ana.Cliente))
	f := ana.esperar(t, "foto", nil).D.(Foto)
	leo.esperar(t, "foto", nil)
	if f.Turno == f.Yo {
		return s, ana, leo
	}
	return s, leo, ana
}

func nombresDe(ps []Posible) []string {
	var out []string
	for _, p := range ps {
		out = append(out, p.Accion)
	}
	return out
}

func TestJuego_SoloQuienTieneElTurnoPuedeTirar(t *testing.T) {
	s, turno, otro := partidaDeDos(t, opcionesPrueba(3))
	ft := enSala(s, func() Foto { return s.juego.foto(s.juego.p.Turno) })
	fo := enSala(s, func() Foto { return s.juego.foto(1 - s.juego.p.Turno) })
	if !slices.Equal(nombresDe(ft.Acciones), []string{"tirar"}) || len(fo.Acciones) != 0 {
		t.Fatalf("acciones %v y %v", nombresDe(ft.Acciones), nombresDe(fo.Acciones))
	}
	esError(t, s.Accion(otro.Cliente, 1, DatosAccion{Accion: "tirar"}), ErrNoEsTuTurno)
	esError(t, s.Accion(turno.Cliente, 2, DatosAccion{Accion: "volar"}), ErrFormato)
	ok(t, s.Accion(turno.Cliente, 7, DatosAccion{Accion: "tirar"}))
	ev := turno.esperar(t, "eventos", nil)
	if ev.N != 7 || ev.D.(map[string]any)["eventos"].([]eventoFoto)[0].Tipo != reglas.EventoDados {
		t.Fatalf("eventos %+v", ev)
	}
	if m := turno.esperar(t, "foto", nil); m.N != 7 {
		t.Fatalf("la foto de respuesta trae n = %d", m.N)
	}
	if m := otro.esperar(t, "foto", nil); m.N != 0 {
		t.Fatal("la foto de los demás no lleva el n de otro")
	}
}

func TestJuego_CasillaFueraDelTableroNoRompe(t *testing.T) {
	s, turno, _ := partidaDeDos(t, opcionesPrueba(3))
	for _, a := range conCasilla {
		for _, c := range []int{-1, 999} {
			if err := s.Accion(turno.Cliente, 1, DatosAccion{Accion: a, Casilla: c}); err == nil {
				t.Fatalf("%s en %d pasó", a, c)
			}
		}
	}
	esError(t, s.Accion(turno.Cliente, 1, DatosAccion{Accion: "construir", Casilla: 999}), &Error{Codigo: "no_es_calle"})
	esError(t, s.Accion(turno.Cliente, 1, DatosAccion{Accion: "pujar", Monto: 10}), &Error{Codigo: "sin_subasta"})
	esError(t, s.Accion(turno.Cliente, 1, DatosAccion{Accion: "retirarse"}), &Error{Codigo: "sin_subasta"})
}

// enCompra deja al jugador del turno frente a la Calle del Muelle sin comprar.
func enCompra(s *Sala) {
	_ = s.hacer(func() error {
		s.juego.p.Fase, s.juego.p.Pendiente = reglas.FaseComprar, 1
		return nil
	})
}

func TestJuego_CompraYPosibles(t *testing.T) {
	s, turno, _ := partidaDeDos(t, opcionesPrueba(3))
	enCompra(s)
	f := enSala(s, func() Foto { return s.juego.foto(s.juego.p.Turno) })
	if !slices.Equal(nombresDe(f.Acciones), []string{"comprar", "no_comprar"}) || f.Acciones[0].Precio != 100 || f.Acciones[0].Casilla != 1 || f.Pendiente != 1 {
		t.Fatalf("foto %+v", f.Acciones)
	}
	ok(t, s.Accion(turno.Cliente, 1, DatosAccion{Accion: "comprar"}))
	f = turno.esperar(t, "foto", func(m Mensaje) bool { return m.N == 1 }).D.(Foto)
	if f.Duenos["1"] != f.Yo || f.Jugadores[f.Yo].Efectivo != reglas.EfectivoInicial-100 || !slices.Contains(nombresDe(f.Acciones), "hipotecar") {
		t.Fatalf("después de comprar %+v %v", f.Duenos, nombresDe(f.Acciones))
	}
	if f.Acciones[slices.Index(nombresDe(f.Acciones), "hipotecar")].Casillas["1"] != 50 {
		t.Fatalf("hipoteca %+v", f.Acciones)
	}
}

func TestJuego_SubastaConRetiro(t *testing.T) {
	s, turno, otro := partidaDeDos(t, opcionesPrueba(3))
	enCompra(s)
	ok(t, s.Accion(turno.Cliente, 1, DatosAccion{Accion: "no_comprar"}))
	f := otro.esperar(t, "foto", nil).D.(Foto)
	if f.Fase != "subasta" || !slices.Equal(f.Acciones[0].Montos, []int{10, 50, 100}) || f.Subasta.Postor != reglas.Banco {
		t.Fatalf("subasta %+v %+v", f.Subasta, f.Acciones)
	}
	ok(t, s.Accion(otro.Cliente, 2, DatosAccion{Accion: "retirarse"}))
	esError(t, s.Accion(otro.Cliente, 3, DatosAccion{Accion: "pujar", Monto: 10}), ErrRetirado)
	esError(t, s.Accion(turno.Cliente, 4, DatosAccion{Accion: "pujar", Monto: 15}), &Error{Codigo: "puja_invalida"})
	ok(t, s.Accion(turno.Cliente, 5, DatosAccion{Accion: "pujar", Monto: 10}))
	f = turno.esperar(t, "foto", func(m Mensaje) bool { return m.N == 5 }).D.(Foto)
	if f.Subasta != nil || f.Duenos["1"] != f.Yo || f.Fase != "final" {
		t.Fatalf("la subasta no se cerró: %+v %v", f.Subasta, f.Duenos)
	}
}

func TestJuego_SubastaSeCierraConElReloj(t *testing.T) {
	op := opcionesPrueba(3)
	op.TiempoSubasta = 50 * time.Millisecond
	s, turno, _ := partidaDeDos(t, op)
	enCompra(s)
	ok(t, s.Accion(turno.Cliente, 1, DatosAccion{Accion: "no_comprar"}))
	ok(t, s.Accion(turno.Cliente, 2, DatosAccion{Accion: "pujar", Monto: 50}))
	f := turno.esperar(t, "foto", func(m Mensaje) bool { return m.D.(Foto).Subasta == nil }).D.(Foto)
	if f.Duenos["1"] != f.Yo || f.Jugadores[f.Yo].Efectivo != reglas.EfectivoInicial-50 {
		t.Fatalf("subasta cerrada por reloj %+v", f.Duenos)
	}
}

func TestJuego_DesconectadoLoJuegaUnaMaquina(t *testing.T) {
	s, turno, otro := partidaDeDos(t, opcionesPrueba(5))
	s.Salir(otro.Cliente)
	vueltas, antes := 0, -1
	jugar(t, s, turno, func(f Foto) bool {
		if f.Jugadores[1-f.Yo].Conectado {
			t.Fatal("el que se fue sigue conectado")
		}
		if f.Turno == f.Yo && antes != f.Yo {
			vueltas++
		}
		antes = f.Turno
		return vueltas == 4
	})
	if turno.cortada.Load() {
		t.Fatal("se cortó la conexión")
	}
	s.Salir(turno.Cliente)
	if s.reg.Abiertas() != 0 {
		t.Fatal("la sala sin personas sigue abierta")
	}
}

// politica juega como alguien que no compra: así pierde contra la máquina y la partida termina.
func politica(f Foto) DatosAccion {
	orden := []string{"pagar_deuda", "vender", "hipotecar", "quebrar", "retirarse", "no_comprar", "pagar_fianza", "tirar", "terminar_turno"}
	for _, nombre := range orden {
		i := slices.Index(nombresDe(f.Acciones), nombre)
		if i < 0 {
			continue
		}
		d := DatosAccion{Accion: nombre}
		if casillas := f.Acciones[i].Casillas; len(casillas) > 0 {
			var claves []int
			for c := range casillas {
				n, _ := strconv.Atoi(c)
				claves = append(claves, n)
			}
			d.Casilla = slices.Min(claves)
		}
		return d
	}
	return DatosAccion{Accion: f.Acciones[0].Accion}
}

var eventosDocumentados = []reglas.TipoEvento{
	"dados", "movimiento", "salida", "compra", "sin_compra", "subasta", "puja", "retiro", "subasta_ganada", "subasta_desierta",
	"arriendo", "carta", "comisaria", "libre", "construccion", "venta", "hipoteca", "deshipoteca", "pago", "cobro", "deuda",
	"quiebra", "fin", "turno",
}

func TestJuego_PartidaCompletaContraMaquinas(t *testing.T) {
	for _, nivel := range []string{"facil", "dificil"} {
		t.Run(nivel, func(t *testing.T) {
			r := NuevoRegistro(opcionesPrueba(11))
			s, ana := crearSala(t, r, "Ana")
			ok(t, s.AgregarMaquina(ana.Cliente, nivel))
			ok(t, s.Empezar(ana.Cliente))
			f, vistos := jugarHastaElFin(t, s, ana)
			if f.Ganador < 0 || f.Jugadores[f.Ganador].Nombre == "Ana" || !f.Jugadores[f.Yo].Quebrado {
				t.Fatalf("ganador %d %+v", f.Ganador, f.Jugadores)
			}
			if f.Casillas[0].Tipo != "salida" || f.Casillas[1].Tipo != "calle" || f.UltimaCarta == nil || f.UltimaCarta.Mazo == "" {
				t.Fatalf("foto sin tipos en texto o sin última carta: %+v %+v", f.Casillas[:2], f.UltimaCarta)
			}
			for tipo := range vistos {
				if !slices.Contains(eventosDocumentados, tipo) {
					t.Fatalf("evento %q fuera del protocolo", tipo)
				}
			}
			for _, tipo := range []reglas.TipoEvento{"dados", "movimiento", "subasta", "retiro", "arriendo", "quiebra", "fin"} {
				if !vistos[tipo] {
					t.Fatalf("no se vio el evento %q", tipo)
				}
			}
			if fallos := enSala(s, func() int { return s.juego.fallos }); fallos != 0 || ana.cortada.Load() {
				t.Fatalf("%d jugadas de máquina rechazadas", fallos)
			}
		})
	}
}

func jugarHastaElFin(t *testing.T, s *Sala, p *persona) (Foto, map[reglas.TipoEvento]bool) {
	t.Helper()
	return jugar(t, s, p, func(f Foto) bool { return f.Fase == "terminada" })
}

// jugar sigue la politica hasta que parar diga que sí; tras pedir algo solo actúa con la foto que trae su n.
func jugar(t *testing.T, s *Sala, p *persona, parar func(Foto) bool) (Foto, map[reglas.TipoEvento]bool) {
	t.Helper()
	vistos := map[reglas.TipoEvento]bool{}
	n, esperando := 0, false
	limite := time.After(60 * time.Second)
	for {
		var m Mensaje
		select {
		case m = <-p.Salida:
		case <-limite:
			t.Fatal("la partida no terminó a tiempo")
		}
		if m.T == "eventos" {
			for _, e := range m.D.(map[string]any)["eventos"].([]eventoFoto) {
				vistos[e.Tipo] = true
				if e.Tipo.LlevaA() != (e.A != nil) || (e.Tipo == reglas.EventoCarta && e.Texto == "") {
					t.Fatalf("evento sin sus datos: %+v", e)
				}
			}
		}
		if m.T != "foto" || (esperando && m.N != n) {
			continue
		}
		esperando = false
		f := m.D.(Foto)
		if parar(f) {
			return f, vistos
		}
		if len(f.Acciones) == 0 {
			continue
		}
		n++
		if err := s.Accion(p.Cliente, n, politica(f)); err != nil {
			t.Fatalf("acción ofrecida y rechazada: %v (%v)", err, nombresDe(f.Acciones))
		}
		esperando = true
	}
}

func TestJuego_SinPersonasTerminaPorPatrimonio(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(7))
	s, ana := crearSala(t, r, "Ana")
	ok(t, s.AgregarMaquina(ana.Cliente, "facil"))
	ok(t, s.AgregarMaquina(ana.Cliente, "facil"))
	ok(t, s.Empezar(ana.Cliente))
	ana.esperar(t, "foto", nil)
	_ = s.hacer(func() error {
		g := s.juego
		j := slices.IndexFunc(g.jugadores, func(pu *puesto) bool { return !pu.maquina })
		g.p.Jugadores[j].Quebrado = true
		s.difundir()
		return nil
	})
	conFin := func(m Mensaje) bool {
		ev := m.D.(map[string]any)["eventos"].([]eventoFoto)
		return ev[len(ev)-1].Tipo == reglas.EventoFin
	}
	ev := ana.esperar(t, "eventos", conFin).D.(map[string]any)["eventos"].([]eventoFoto)
	fin := ev[len(ev)-1]
	f := ana.esperar(t, "foto", nil).D.(Foto)
	if fin.Tipo != reglas.EventoFin || fin.Motivo != "patrimonio" || f.Fase != "terminada" || f.Ganador != fin.Jugador {
		t.Fatalf("fin %+v foto %s ganador %d", fin, f.Fase, f.Ganador)
	}
	for _, j := range f.Jugadores {
		if !j.Quebrado && j.Patrimonio > f.Jugadores[f.Ganador].Patrimonio {
			t.Fatal("no ganó el de mayor patrimonio")
		}
	}
}
