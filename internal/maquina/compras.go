package maquina

import "github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"

func (m maquina) decidirCompra() error {
	casilla := m.p.Pendiente
	precio := m.p.Tablero.Casillas[casilla].Precio
	queda := m.yo().Efectivo - precio
	compra := false
	switch {
	case queda < 0:
	case m.nivel == Facil:
		compra = m.azar.Intn(2) == 0
	case m.nivel == Normal:
		compra = queda >= reservaNormal
	default:
		compra = queda >= m.reserva() || (m.inicio() || m.estrategica(casilla)) && queda >= reservaMinimaDificil/2
	}
	if compra {
		return m.p.Comprar(m.j)
	}
	return m.p.NoComprar(m.j)
}

// estrategica: completa un barrio propio o es la última calle que le falta a un rival.
func (m maquina) estrategica(casilla int) bool {
	c := m.p.Tablero.Casillas[casilla]
	if c.Tipo != reglas.TipoCalle {
		return false
	}
	calles := m.p.Tablero.CallesDeBarrio(c.Barrio)
	otras := len(calles) - 1
	duenos := map[int]int{}
	for _, i := range calles {
		if i != casilla {
			duenos[m.p.Propiedades[i].Dueno]++
		}
	}
	if duenos[m.j] == otras {
		return true
	}
	for d, n := range duenos {
		if d != reglas.Banco && n == otras {
			return true
		}
	}
	return false
}

// pujar sube lo mínimo que alcance hasta el límite del nivel; si no le conviene, pasa.
func (m maquina) pujar() error {
	s := m.p.Subasta
	if s.Postor == m.j || m.noCompite(s) {
		return ErrSinAccion
	}
	limite := m.limitePuja(s.Casilla)
	for _, subida := range []int{100, 50, 10} {
		oferta := s.Oferta + subida
		if oferta > limite || subida > 10 && limite-oferta < 2*subida {
			continue
		}
		if m.yo().Efectivo-oferta < m.reserva()/2 {
			return ErrSinAccion
		}
		return m.p.Pujar(m.j, oferta)
	}
	return ErrSinAccion
}

// noCompite: una difícil no le sube la oferta a otra máquina si ninguna persona va ganando.
func (m maquina) noCompite(s *reglas.Subasta) bool {
	return m.nivel == Dificil && m.hayPersonas() && s.Postor != reglas.Banco && !m.esPersona(s.Postor)
}

func (m maquina) limitePuja(casilla int) int {
	precio := m.p.Tablero.Casillas[casilla].Precio
	switch m.nivel {
	case Facil:
		return precio / 2
	case Normal:
		return precio
	}
	return m.valor(casilla)
}
