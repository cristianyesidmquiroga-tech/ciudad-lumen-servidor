package maquina

import (
	"slices"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

// mejorar hace a lo sumo una cosa en el turno propio: deshipotecar o construir una casa.
func (m maquina) mejorar() (bool, error) {
	if m.nivel != Facil && !m.puedeConstruirMas() {
		if c, ok := m.porDeshipotecar(); ok {
			return true, m.p.Deshipotecar(m.j, c)
		}
	}
	if m.nivel == Facil && m.azar.Intn(10) != 0 {
		return false, nil
	}
	falta := false
	for _, c := range m.callesParaConstruir() {
		if m.yo().Efectivo-m.p.Tablero.Casillas[c].Casa < m.reservaConstruir() {
			falta = falta || m.completo(c) && m.p.Propiedades[c].Nivel < nivelObjetivo
			continue
		}
		if m.p.Construir(m.j, c) == nil {
			return true, nil
		}
	}
	if falta && m.nivel == Dificil {
		return m.hipotecarParaConstruir()
	}
	return false, nil
}

// nivelObjetivo: con 3 casas el arriendo ya se multiplica; ahí Difícil deja de hipotecar para construir.
const nivelObjetivo = 3

// hipotecarParaConstruir saca plata de calles sueltas para levantar casas en un barrio completo.
func (m maquina) hipotecarParaConstruir() (bool, error) {
	for _, c := range m.ordenarPorValor(m.propias()) {
		if !m.completo(c) && !m.p.Propiedades[c].Hipotecada && m.p.Hipotecar(m.j, c) == nil {
			return true, nil
		}
	}
	return false, nil
}

// reservaConstruir sigue al piloto automático (2.3) en Normal; Difícil guarda lo del peor arriendo.
func (m maquina) reservaConstruir() int {
	switch m.nivel {
	case Facil:
		return reservaMinimaDificil
	case Normal:
		return 500
	}
	return m.reserva()
}

// puedeConstruirMas evita que Difícil deshipoteque y vuelva a hipotecar en el mismo turno.
func (m maquina) puedeConstruirMas() bool {
	if m.nivel != Dificil {
		return false
	}
	for _, c := range m.propias() {
		if m.completo(c) && m.p.Propiedades[c].Nivel < nivelObjetivo {
			return true
		}
	}
	return false
}

func (m maquina) porDeshipotecar() (int, bool) {
	for _, c := range m.propias() {
		if m.p.Propiedades[c].Hipotecada && m.yo().Efectivo-m.p.CostoDeshipoteca(c) >= 2*m.reserva()+reservaNormal {
			return c, true
		}
	}
	return 0, false
}

// callesParaConstruir: Difícil pone primero donde más se cae y, contra personas, donde ellas están por caer.
func (m maquina) callesParaConstruir() []int {
	var calles []int
	for _, c := range m.propias() {
		if m.p.Tablero.Casillas[c].Tipo == reglas.TipoCalle {
			calles = append(calles, c)
		}
	}
	if m.nivel != Dificil {
		return calles
	}
	frec := frecuencias(m.p.Tablero)
	puntos := map[int]float64{}
	for _, c := range calles {
		puntos[c] = (frec[c] + m.riesgoPersonas(c)) * m.rendimiento(c)
	}
	slices.SortStableFunc(calles, func(a, b int) int {
		switch {
		case puntos[a] > puntos[b]:
			return -1
		case puntos[a] < puntos[b]:
			return 1
		}
		return 0
	})
	return calles
}

// rendimiento es cuánto sube el arriendo por cada lumen de la próxima casa.
func (m maquina) rendimiento(calle int) float64 {
	c := m.p.Tablero.Casillas[calle]
	nivel := m.p.Propiedades[calle].Nivel
	if nivel == reglas.NivelEdificio {
		return 0
	}
	return float64(c.Arriendos[nivel+1]-m.p.Arriendo(calle)) / float64(c.Casa)
}

// riesgoPersonas es la probabilidad de que alguna persona caiga en la casilla con su próxima tirada.
func (m maquina) riesgoPersonas(casilla int) float64 {
	n := m.p.Tablero.NumCasillas()
	total := 0.0
	for i, jug := range m.p.Jugadores {
		if jug.Quebrado || !m.esPersona(i) {
			continue
		}
		d := (casilla - jug.Posicion + n) % n
		if d >= 2 && d <= 12 {
			total += float64(6-abs(d-7)) / 36
		}
	}
	return total
}

// propias recorre el tablero en orden para que la misma semilla dé la misma partida.
func (m maquina) propias() []int {
	var lista []int
	for i := range m.p.Tablero.Casillas {
		if pr, ok := m.p.Propiedades[i]; ok && pr.Dueno == m.j {
			lista = append(lista, i)
		}
	}
	return lista
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
