package reglas

import "errors"

const (
	MinJugadores    = 2
	MaxJugadores    = 6
	EfectivoInicial = 2000
	PagoSalida      = 250
	PredialCasa     = 10
	PredialEdificio = 40
	MultaComisaria  = 50
	IntentosSalida  = 3
	ValorFianza     = 50
	Banco           = -1
)

var (
	ErrJugadores        = errors.New("la partida necesita de 2 a 6 jugadores")
	ErrPartidaTerminada = errors.New("la partida ya terminó")
	ErrNoEsSuTurno      = errors.New("no es el turno de ese jugador")
	ErrFaseInvalida     = errors.New("esa acción no va en este momento del turno")
	ErrSinFondos        = errors.New("no alcanza el efectivo")
	ErrDeudaPendiente   = errors.New("hay deudas sin pagar")
	ErrCondiciones      = errors.New("condiciones de jugador fuera de rango")
)

type Fase int

const (
	FaseTirar Fase = iota
	FaseComprar
	FaseFinal
	FaseTerminada
	FaseSubasta
)

// Condiciones cambia las reglas de un solo jugador (modo Difícil contra la máquina); en cero valen las del reglamento.
type Condiciones struct {
	EfectivoInicial int
	PagoSalida      int
	Impuesto        int
	Rescate         bool
}

// Asiento es quien se sienta a jugar: persona o máquina, con sus condiciones.
type Asiento struct {
	Nombre      string
	Maquina     bool
	Condiciones Condiciones
}

type Jugador struct {
	Nombre            string
	Maquina           bool
	Condiciones       Condiciones
	TiradasBajas      int
	Efectivo          int
	Posicion          int
	EnComisaria       bool
	IntentosComisaria int
	Fianzas           []TipoMazo
	Quebrado          bool
}

// Dueno vale Banco mientras nadie la compra; Nivel va de 0 casas a NivelEdificio.
type Propiedad struct {
	Dueno      int
	Nivel      int
	Hipotecada bool
}

// Acreedor vale Banco cuando la deuda es con el banco.
type Deuda struct {
	Deudor   int
	Acreedor int
	Monto    int
	Arriendo bool
}

type Partida struct {
	Jugadores      []*Jugador
	Propiedades    map[int]*Propiedad
	Tablero        *Tablero
	Turno          int
	Fase           Fase
	ParesSeguidos  int
	OtraTirada     bool
	Pendiente      int
	Subasta        *Subasta
	CasasBanco     int
	EdificiosBanco int
	Sorpresa       Mazo
	CajaVecinal    Mazo
	Deudas         []Deuda
	Eventos        []Evento
	azar           Azar
}

func NuevaPartida(t *Tablero, nombres []string, azar Azar) (*Partida, error) {
	asientos := make([]Asiento, len(nombres))
	for i, n := range nombres {
		asientos[i] = Asiento{Nombre: n}
	}
	return NuevaPartidaConAsientos(t, asientos, azar)
}

func NuevaPartidaConAsientos(t *Tablero, asientos []Asiento, azar Azar) (*Partida, error) {
	if len(asientos) < MinJugadores || len(asientos) > MaxJugadores {
		return nil, ErrJugadores
	}
	for _, a := range asientos {
		if c := a.Condiciones; c.EfectivoInicial < 0 || c.PagoSalida < 0 || c.Impuesto < 0 || c.Impuesto > 100 {
			return nil, ErrCondiciones
		}
	}
	p := &Partida{
		Tablero:        t,
		Propiedades:    map[int]*Propiedad{},
		CasasBanco:     t.CasasBanco,
		EdificiosBanco: t.EdificiosBanco,
		Sorpresa:       nuevoMazo(t.Cartas, MazoSorpresa, azar),
		CajaVecinal:    nuevoMazo(t.Cartas, MazoCajaVecinal, azar),
		azar:           azar,
	}
	for _, a := range asientos {
		efectivo := a.Condiciones.EfectivoInicial
		if efectivo == 0 {
			efectivo = EfectivoInicial
		}
		p.Jugadores = append(p.Jugadores, &Jugador{Nombre: a.Nombre, Maquina: a.Maquina, Condiciones: a.Condiciones, Efectivo: efectivo})
	}
	barajar(azar, p.Jugadores)
	for i := range t.Casillas {
		if t.Comprable(i) {
			p.Propiedades[i] = &Propiedad{Dueno: Banco}
		}
	}
	return p, nil
}

func (p *Partida) TerminarTurno(j int) error {
	if err := p.validarTurno(j, FaseFinal); err != nil {
		return err
	}
	if len(p.Deudas) > 0 {
		return ErrDeudaPendiente
	}
	p.pasarTurno()
	return nil
}

func (p *Partida) pasarTurno() {
	p.ParesSeguidos = 0
	p.OtraTirada = false
	p.Fase = FaseTirar
	for paso := 1; paso <= len(p.Jugadores); paso++ {
		sig := (p.Turno + paso) % len(p.Jugadores)
		if !p.Jugadores[sig].Quebrado {
			p.Turno = sig
			break
		}
	}
	p.evento(Evento{Tipo: EventoTurno, Jugador: p.Turno})
}

func (p *Partida) Predial(j int) int {
	total := 0
	for _, pr := range p.Propiedades {
		if pr.Dueno != j {
			continue
		}
		if pr.Nivel == NivelEdificio {
			total += PredialEdificio
		} else {
			total += PredialCasa * pr.Nivel
		}
	}
	return total
}

// CobroSalida es el pago de la vuelta menos el predial y, si el jugador lo tiene, el impuesto.
func (p *Partida) CobroSalida(j int) int {
	c := p.Jugadores[j].Condiciones
	pago := PagoSalida
	if c.PagoSalida > 0 {
		pago = c.PagoSalida
	}
	neto := max(0, pago-p.Predial(j))
	return neto - neto*c.Impuesto/100
}

// Patrimonio sigue la regla 1.18: las construcciones valen lo que se pagó por ellas.
func (p *Partida) Patrimonio(j int) int {
	jug := p.Jugadores[j]
	total := jug.Efectivo + ValorFianza*len(jug.Fianzas)
	for i, pr := range p.Propiedades {
		if pr.Dueno != j {
			continue
		}
		c := p.Tablero.Casillas[i]
		if pr.Hipotecada {
			total += c.Precio / 2
		} else {
			total += c.Precio
		}
		total += pr.Nivel * c.Casa
	}
	return total
}

func (p *Partida) validarTurno(j int, fases ...Fase) error {
	if p.Fase == FaseTerminada {
		return ErrPartidaTerminada
	}
	if j != p.Turno {
		return ErrNoEsSuTurno
	}
	for _, f := range fases {
		if p.Fase == f {
			return nil
		}
	}
	return ErrFaseInvalida
}

func (p *Partida) pagar(deudor, acreedor, monto int) {
	p.saldar(Deuda{Deudor: deudor, Acreedor: acreedor, Monto: monto})
}

// saldar cobra si alcanza; si no, deja la deuda anotada para que el jugador junte la plata.
// Un arriendo le llega al dueño menos su impuesto, si lo tiene.
func (p *Partida) saldar(d Deuda) {
	jug := p.Jugadores[d.Deudor]
	if jug.Efectivo < d.Monto {
		p.Deudas = append(p.Deudas, d)
		p.evento(Evento{Tipo: EventoDeuda, Jugador: d.Deudor, Monto: d.Monto, A: d.Acreedor})
		return
	}
	jug.Efectivo -= d.Monto
	if d.Acreedor != Banco {
		acreedor := p.Jugadores[d.Acreedor]
		recibe := d.Monto
		if d.Arriendo {
			recibe -= d.Monto * acreedor.Condiciones.Impuesto / 100
		}
		acreedor.Efectivo += recibe
	}
	p.evento(Evento{Tipo: EventoPago, Jugador: d.Deudor, Monto: d.Monto, A: d.Acreedor})
}

func (p *Partida) cobrarAlBanco(j, monto int) {
	p.Jugadores[j].Efectivo += monto
	p.evento(Evento{Tipo: EventoCobro, Jugador: j, Monto: monto})
}

func (p *Partida) otrosActivos(j int) []int {
	var otros []int
	for i, jug := range p.Jugadores {
		if i != j && !jug.Quebrado {
			otros = append(otros, i)
		}
	}
	return otros
}
