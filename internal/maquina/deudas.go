package maquina

import (
	"slices"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

// juntar paga si alcanza; si no, vende construcciones y luego hipoteca, de lo que menos vale a lo que más (2.3), y al final quiebra.
// Difícil hipoteca primero las calles sueltas para no perder casas que cobran.
func (m maquina) juntar() error {
	if m.yo().Efectivo >= m.p.DeudaDe(m.j) {
		return m.p.PagarDeudas(m.j)
	}
	propias := m.ordenarPorValor(m.propias())
	if m.nivel == Dificil {
		for _, c := range propias {
			if !m.completo(c) && !m.p.Propiedades[c].Hipotecada && m.p.Hipotecar(m.j, c) == nil {
				return nil
			}
		}
	}
	for _, c := range propias {
		if m.p.Propiedades[c].Nivel > 0 && m.p.VenderConstruccion(m.j, c) == nil {
			return nil
		}
	}
	for _, c := range propias {
		if !m.p.Propiedades[c].Hipotecada && m.p.Hipotecar(m.j, c) == nil {
			return nil
		}
	}
	return m.p.Quebrar(m.j)
}

// ordenarPorValor deja primero lo más barato; Difícil protege antes sus barrios completos.
func (m maquina) ordenarPorValor(casillas []int) []int {
	puntos := map[int]int{}
	for _, c := range casillas {
		puntos[c] = m.p.Tablero.Casillas[c].Precio
		if m.nivel == Dificil && m.completo(c) {
			puntos[c] += 10000
		}
	}
	slices.SortStableFunc(casillas, func(a, b int) int { return puntos[a] - puntos[b] })
	return casillas
}

func (m maquina) completo(casilla int) bool {
	c := m.p.Tablero.Casillas[casilla]
	if c.Tipo != reglas.TipoCalle {
		return false
	}
	for _, i := range m.p.Tablero.CallesDeBarrio(c.Barrio) {
		if m.p.Propiedades[i].Dueno != m.j {
			return false
		}
	}
	return true
}
