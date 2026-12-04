package reglas

import (
	"errors"
	"slices"
)

// SegundosSubasta es el reloj de 1.8: lo lleva la capa de red y cada puja lo reinicia.
const SegundosSubasta = 8

var subidasPuja = []int{10, 50, 100}

var (
	ErrSinSubasta   = errors.New("no hay subasta abierta")
	ErrNoPuedePujar = errors.New("ese jugador no puede pujar")
	ErrPujaInvalida = errors.New("la puja sube de a L 10, L 50 o L 100 sobre la mejor oferta")
	ErrYaVaGanando  = errors.New("el jugador ya tiene la mejor oferta")
)

// Postor vale Banco mientras nadie puja.
type Subasta struct {
	Casilla int
	Oferta  int
	Postor  int
}

// Pujar recibe la oferta total: una puja sobre una oferta vieja falla en vez de pagar de más.
func (p *Partida) Pujar(j, monto int) error {
	s := p.Subasta
	if p.Fase != FaseSubasta || s == nil {
		return ErrSinSubasta
	}
	if j < 0 || j >= len(p.Jugadores) || p.Jugadores[j].Quebrado {
		return ErrNoPuedePujar
	}
	switch {
	case s.Postor == j:
		return ErrYaVaGanando
	case !slices.Contains(subidasPuja, monto-s.Oferta):
		return ErrPujaInvalida
	case p.tieneDeudas(j):
		return ErrDeudaPendiente
	case p.Jugadores[j].Efectivo < monto:
		return ErrSinFondos
	}
	s.Oferta, s.Postor = monto, j
	p.evento(Evento{Tipo: EventoPuja, Jugador: j, Casilla: s.Casilla, Monto: monto})
	return nil
}

// CerrarSubasta la llama la capa de red cuando vence el reloj sin pujas nuevas.
func (p *Partida) CerrarSubasta() error {
	s := p.Subasta
	if p.Fase != FaseSubasta || s == nil {
		return ErrSinSubasta
	}
	if s.Postor == Banco {
		p.evento(Evento{Tipo: EventoSubastaDesierta, Jugador: p.Turno, Casilla: s.Casilla})
	} else {
		p.Jugadores[s.Postor].Efectivo -= s.Oferta
		p.Propiedades[s.Casilla].Dueno = s.Postor
		p.evento(Evento{Tipo: EventoSubastaGanada, Jugador: s.Postor, Casilla: s.Casilla, Monto: s.Oferta})
	}
	p.Subasta = nil
	p.Fase = FaseFinal
	p.cerrarAccion()
	return nil
}

func (p *Partida) abrirSubasta(j, casilla int) {
	p.Subasta = &Subasta{Casilla: casilla, Postor: Banco}
	p.Fase = FaseSubasta
	p.evento(Evento{Tipo: EventoSubasta, Jugador: j, Casilla: casilla})
}

func (p *Partida) tieneDeudas(j int) bool {
	return slices.ContainsFunc(p.Deudas, func(d Deuda) bool { return d.Deudor == j })
}
