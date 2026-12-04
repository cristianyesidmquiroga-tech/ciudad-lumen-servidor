package reglas

import "slices"

// Copia sirve para probar una acción sin tocar la partida; el tablero se comparte porque no cambia.
func (p *Partida) Copia(azar Azar) *Partida {
	c := *p
	c.azar = azar
	c.Eventos = nil
	c.Deudas = slices.Clone(p.Deudas)
	c.Sorpresa.Cartas = slices.Clone(p.Sorpresa.Cartas)
	c.CajaVecinal.Cartas = slices.Clone(p.CajaVecinal.Cartas)
	c.Jugadores = make([]*Jugador, len(p.Jugadores))
	for i, j := range p.Jugadores {
		copia := *j
		copia.Fianzas = slices.Clone(j.Fianzas)
		c.Jugadores[i] = &copia
	}
	c.Propiedades = make(map[int]*Propiedad, len(p.Propiedades))
	for i, pr := range p.Propiedades {
		copia := *pr
		c.Propiedades[i] = &copia
	}
	if p.Subasta != nil {
		s := *p.Subasta
		c.Subasta = &s
	}
	return &c
}

// SubidasPuja son los saltos válidos sobre la mejor oferta (1.8).
func SubidasPuja() []int {
	return slices.Clone(subidasPuja)
}
