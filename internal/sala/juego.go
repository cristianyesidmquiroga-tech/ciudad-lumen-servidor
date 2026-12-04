package sala

import (
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/maquina"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

// eventoRetiro lo pone la sala: el motor no sabe de retiros, solo cierra la subasta cuando se le pide.
const eventoRetiro reglas.TipoEvento = "retiro"

// juego es la partida en curso; jugadores[j] es el puesto del jugador j del motor, que baraja el orden.
type juego struct {
	p           *reglas.Partida
	jugadores   []*puesto
	casillas    []casillaFoto
	enCurso     bool
	subasta     *reglas.Subasta
	oferta      int
	retirados   map[int]bool
	reloj       *time.Timer
	limite      time.Time
	fallos      int
	parado      bool
	ganador     int
	ultimaCarta *eventoFoto
}

func nuevoJuego(op Opciones, puestos []*puesto) (*juego, error) {
	var personas []string
	var maquinas []maquina.Nivel
	asientos := []reglas.Asiento{}
	for i, pu := range puestos {
		pu.numero = i
		if pu.maquina {
			maquinas = append(maquinas, pu.nivel)
		} else {
			personas = append(personas, pu.nombre)
			asientos = append(asientos, reglas.Asiento{Nombre: pu.nombre})
		}
	}
	if len(maquinas) > 0 {
		var err error
		if asientos, _, err = maquina.Mesa(personas, maquinas); err != nil {
			return nil, ErrNombre
		}
	}
	p, err := reglas.NuevaPartidaConAsientos(op.Tablero, asientos, op.Azar)
	if err != nil {
		return nil, ErrPocosJugadores
	}
	g := &juego{p: p, casillas: casillasFoto(op.Tablero), retirados: map[int]bool{}, ganador: -1}
	for _, j := range p.Jugadores {
		i := slices.IndexFunc(puestos, func(pu *puesto) bool { return pu.nombre == j.Nombre })
		g.jugadores = append(g.jugadores, puestos[i])
	}
	return g, nil
}

func (g *juego) parar() {
	g.parado = true
	if g.reloj != nil {
		g.reloj.Stop()
	}
}

// Accion aplica la intención de la persona dueña de la conexión; el jugador sale de la conexión.
func (s *Sala) Accion(c *Cliente, n int, d DatosAccion) error {
	return s.hacer(func() error {
		g := s.juego
		if g == nil {
			return ErrNoEmpezo
		}
		j := slices.IndexFunc(g.jugadores, func(pu *puesto) bool { return pu.cliente == c })
		if j < 0 {
			return ErrSalaNoExiste
		}
		if err := s.aplicar(j, d); err != nil {
			return err
		}
		s.difundirA(c, n)
		return nil
	})
}

func (s *Sala) aplicar(j int, d DatosAccion) error {
	g := s.juego
	if d.Accion == "retirarse" {
		if !g.puedeRetirarse(j) {
			return &Error{"sin_subasta", "No hay una subasta de la que te puedas retirar."}
		}
		g.retirar(j)
		return nil
	}
	f, ok := acciones[d.Accion]
	if !ok {
		return ErrFormato
	}
	if d.Accion == "pujar" && g.retirados[j] {
		return ErrRetirado
	}
	return traducir(f(g.p, j, d))
}

func (g *juego) puedeRetirarse(j int) bool {
	s := g.p.Subasta
	return s != nil && g.p.Fase == reglas.FaseSubasta && !g.retirados[j] && s.Postor != j && !g.p.Jugadores[j].Quebrado
}

func (g *juego) retirar(j int) {
	g.retirados[j] = true
	g.p.Eventos = append(g.p.Eventos, reglas.Evento{Tipo: eventoRetiro, Jugador: j, Casilla: g.p.Subasta.Casilla})
}

func (s *Sala) difundir() { s.difundirA(nil, 0) }

// difundirA cierra la subasta si ya nadie puede seguir, manda eventos y fotos, y despierta a las máquinas.
// La foto de quien hizo la acción lleva el número n de su pedido.
func (s *Sala) difundirA(quien *Cliente, n int) {
	g := s.juego
	s.vigilarSubasta()
	if g.p.Subasta != nil && g.subastaSinPostores() {
		_ = g.p.CerrarSubasta()
		s.vigilarSubasta()
	}
	if g.p.Fase != reglas.FaseTerminada && !g.personasEnJuego() {
		_ = g.p.TerminarPorPatrimonio()
		s.vigilarSubasta()
	}
	if len(g.p.Eventos) > 0 {
		evs := g.eventosFoto()
		g.p.Eventos = nil
		s.anotar(evs)
		for _, pu := range g.jugadores {
			if pu.cliente != nil {
				pu.cliente.Enviar(Mensaje{T: "eventos", N: numero(pu.cliente, quien, n), D: map[string]any{"eventos": evs}})
			}
		}
	}
	for j, pu := range g.jugadores {
		if pu.cliente != nil {
			pu.cliente.Enviar(Mensaje{T: "foto", N: numero(pu.cliente, quien, n), D: g.foto(j)})
		}
	}
	s.programarMaquina()
}

// anotar escribe cada evento en el registro de desarrollo, si hay uno.
func (s *Sala) anotar(evs []eventoFoto) {
	if s.op.Registro == nil {
		return
	}
	for _, e := range evs {
		linea, _ := json.Marshal(map[string]any{"sala": s.Codigo, "evento": e})
		_, _ = s.op.Registro.Write(append(linea, '\n'))
	}
}

func numero(c, quien *Cliente, n int) int {
	if c == quien {
		return n
	}
	return 0
}

// vigilarSubasta reinicia el reloj con cada puja y lo para cuando la subasta se cierra.
func (s *Sala) vigilarSubasta() {
	g := s.juego
	sub := g.p.Subasta
	if sub == nil {
		if g.reloj != nil {
			g.reloj.Stop()
		}
		g.subasta, g.reloj = nil, nil
		return
	}
	if sub == g.subasta && sub.Oferta == g.oferta {
		return
	}
	if sub != g.subasta {
		g.subasta, g.retirados = sub, map[int]bool{}
	}
	g.oferta = sub.Oferta
	if g.reloj != nil {
		g.reloj.Stop()
	}
	g.limite = time.Now().Add(s.op.TiempoSubasta)
	oferta := sub.Oferta
	g.reloj = s.despues(s.op.TiempoSubasta, func() {
		if g.parado || g.p.Subasta != sub || sub.Oferta != oferta {
			return
		}
		_ = g.p.CerrarSubasta()
		s.difundir()
	})
}

// subastaSinPostores es verdad cuando todos, menos quien va ganando, se retiraron o no pueden pujar.
func (g *juego) subastaSinPostores() bool {
	for j, jug := range g.p.Jugadores {
		if j != g.p.Subasta.Postor && !jug.Quebrado && !g.retirados[j] && len(g.montosPuja(j)) > 0 {
			return false
		}
	}
	return true
}

func (s *Sala) programarMaquina() {
	g := s.juego
	if g.enCurso || g.parado || g.p.Fase == reglas.FaseTerminada {
		return
	}
	g.enCurso = true
	s.despues(s.op.PausaMaquina, func() {
		g.enCurso = false
		if !g.parado && s.pasoMaquina() {
			s.difundir()
		}
	})
}

// pasoMaquina hace una sola acción de máquina: primero quien debe, luego la subasta y luego el turno.
func (s *Sala) pasoMaquina() bool {
	g := s.juego
	p := g.p
	if p.Fase == reglas.FaseTerminada {
		return false
	}
	for _, d := range p.Deudas {
		if n, ok := g.nivelDe(d.Deudor); ok {
			return g.jugar(d.Deudor, n, s.op.AzarMaquina)
		}
	}
	if p.Fase == reglas.FaseSubasta {
		return g.pujarMaquinas(s.op.AzarMaquina)
	}
	if n, ok := g.nivelDe(p.Turno); ok {
		return g.jugar(p.Turno, n, s.op.AzarMaquina)
	}
	return false
}

func (g *juego) pujarMaquinas(azar reglas.Azar) bool {
	p := g.p
	for k := 1; k <= len(p.Jugadores); k++ {
		j := (p.Turno + k) % len(p.Jugadores)
		n, ok := g.nivelDe(j)
		if !ok || g.retirados[j] || p.Jugadores[j].Quebrado || p.Subasta.Postor == j {
			continue
		}
		err := maquina.Jugar(p, j, n, azar)
		if errors.Is(err, maquina.ErrSinAccion) {
			g.retirar(j)
			return true
		}
		g.anotar(err)
		return true
	}
	return false
}

func (g *juego) jugar(j int, n maquina.Nivel, azar reglas.Azar) bool {
	err := maquina.Jugar(g.p, j, n, azar)
	if errors.Is(err, maquina.ErrSinAccion) {
		return false
	}
	g.anotar(err)
	return err == nil
}

// anotar deja constancia de una jugada de máquina que el motor rechazó; no debería pasar.
func (g *juego) anotar(err error) {
	if err != nil {
		g.fallos++
		slog.Warn("el motor rechazó una jugada de máquina", "error", err)
	}
}

// nivelDe dice si una máquina juega por j: siempre en las máquinas y en una persona que se desconectó.
func (g *juego) nivelDe(j int) (maquina.Nivel, bool) {
	pu := g.jugadores[j]
	if pu.maquina {
		return pu.nivel, true
	}
	return maquina.Normal, pu.cliente == nil
}

// personasEnJuego es falso cuando solo quedan máquinas: ahí la partida se cierra por patrimonio (1.18).
func (g *juego) personasEnJuego() bool {
	for j, pu := range g.jugadores {
		if !pu.maquina && !g.p.Jugadores[j].Quebrado {
			return true
		}
	}
	return false
}
