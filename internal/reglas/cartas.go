package reglas

type TipoMazo int

const (
	MazoSorpresa TipoMazo = iota
	MazoCajaVecinal
)

type Accion int

const (
	AccionCobrar Accion = iota
	AccionPagar
	AccionAvanzarA
	AccionSiguienteEstacion
	AccionRetroceder
	AccionComisaria
	AccionPagarACadaUno
	AccionCobrarDeCadaUno
	AccionReparaciones
	AccionFianza
	AccionSubsidio
	AccionImpuestoLujo
	AccionVaca
)

// Monto y Extra cambian de sentido según la acción (ver aplicarCarta).
type Carta struct {
	ID      int
	Mazo    TipoMazo
	Texto   string
	Accion  Accion
	Monto   int
	Extra   int
	Destino int
}

// Mazo guarda IDs de Tablero.Cartas; el índice 0 es la carta de arriba.
type Mazo struct {
	Tipo   TipoMazo
	Cartas []int
}

func nuevoMazo(cartas []Carta, tipo TipoMazo, azar Azar) Mazo {
	m := Mazo{Tipo: tipo}
	for _, c := range cartas {
		if c.Mazo == tipo {
			m.Cartas = append(m.Cartas, c.ID)
		}
	}
	barajar(azar, m.Cartas)
	return m
}

func (m *Mazo) robar(t *Tablero) Carta {
	id := m.Cartas[0]
	m.Cartas = m.Cartas[1:]
	c := t.Carta(id)
	if c.Accion != AccionFianza {
		m.Cartas = append(m.Cartas, id)
	}
	return c
}

func (m *Mazo) devolverFianza(t *Tablero) {
	for _, c := range t.Cartas {
		if c.Mazo == m.Tipo && c.Accion == AccionFianza {
			m.Cartas = append(m.Cartas, c.ID)
			return
		}
	}
}

func (p *Partida) mazo(t TipoMazo) *Mazo {
	if t == MazoSorpresa {
		return &p.Sorpresa
	}
	return &p.CajaVecinal
}

func (p *Partida) sacarCarta(j int, m *Mazo) {
	c := m.robar(p.Tablero)
	p.evento(Evento{Tipo: EventoCarta, Jugador: j, Carta: c.ID})
	p.aplicarCarta(j, c)
}

func (p *Partida) aplicarCarta(j int, c Carta) {
	jug := p.Jugadores[j]
	switch c.Accion {
	case AccionCobrar:
		p.cobrarAlBanco(j, c.Monto)
	case AccionPagar:
		p.pagar(j, Banco, c.Monto)
	case AccionAvanzarA:
		p.avanzarHasta(j, c.Destino)
		p.resolverCasilla(j)
	case AccionSiguienteEstacion:
		p.avanzarHasta(j, p.Tablero.SiguienteEstacion(jug.Posicion))
		p.resolverCasilla(j)
	case AccionRetroceder:
		n := p.Tablero.NumCasillas()
		p.moverA(j, (jug.Posicion-c.Monto+n)%n)
		p.resolverCasilla(j)
	case AccionComisaria:
		p.enviarAComisaria(j)
	case AccionPagarACadaUno:
		for _, o := range p.otrosActivos(j) {
			p.pagar(j, o, c.Monto)
		}
	case AccionCobrarDeCadaUno, AccionVaca:
		for _, o := range p.otrosActivos(j) {
			p.pagar(o, j, c.Monto)
		}
		if c.Accion == AccionVaca {
			p.pagar(j, Banco, c.Extra)
		}
	case AccionReparaciones:
		casas, edificios := p.construccionesDe(j)
		p.pagar(j, Banco, casas*c.Monto+edificios*c.Extra)
	case AccionFianza:
		jug.Fianzas = append(jug.Fianzas, c.Mazo)
	case AccionSubsidio:
		monto := c.Extra
		if p.esExtremo(j, menor) {
			monto = c.Monto
		}
		p.cobrarAlBanco(j, monto)
	case AccionImpuestoLujo:
		if p.esExtremo(j, mayor) {
			p.pagar(j, Banco, c.Monto)
		} else {
			p.cobrarAlBanco(j, c.Extra)
		}
	}
}

func (p *Partida) construccionesDe(j int) (casas, edificios int) {
	for _, pr := range p.Propiedades {
		if pr.Dueno != j {
			continue
		}
		if pr.Nivel == NivelEdificio {
			edificios++
		} else {
			casas += pr.Nivel
		}
	}
	return casas, edificios
}

func menor(a, b int) bool { return a < b }

func mayor(a, b int) bool { return a > b }

// esExtremo es cierto si nadie activo supera a j en esa dirección; un empate cuenta.
func (p *Partida) esExtremo(j int, gana func(a, b int) bool) bool {
	propio := p.Patrimonio(j)
	for _, o := range p.otrosActivos(j) {
		if gana(p.Patrimonio(o), propio) {
			return false
		}
	}
	return true
}
