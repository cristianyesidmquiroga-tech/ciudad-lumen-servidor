package maquina

import (
	"sync"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

const vueltasFrecuencia = 200

var cacheFrecuencias sync.Map

// frecuencias da la probabilidad de terminar una tirada en cada casilla, con dos dados y ¡A la comisaría!.
// Solo usa lo que está impreso en el tablero; nunca mira el orden de las cartas.
func frecuencias(t *reglas.Tablero) []float64 {
	if f, ok := cacheFrecuencias.Load(t); ok {
		return f.([]float64)
	}
	n := t.NumCasillas()
	dist := make([]float64, n)
	dist[0] = 1
	for range vueltasFrecuencia {
		sig := make([]float64, n)
		for desde, prob := range dist {
			for suma := 2; suma <= 12; suma++ {
				hasta := (desde + suma) % n
				if t.Casillas[hasta].Tipo == reglas.TipoALaComisaria {
					hasta = t.Comisaria
				}
				sig[hasta] += prob * float64(6-abs(suma-7)) / 36
			}
		}
		for i := range dist {
			dist[i] = (dist[i] + sig[i]) / 2
		}
	}
	cacheFrecuencias.Store(t, dist)
	return dist
}

// valor es lo máximo que Difícil paga por una casilla: precio ajustado por cuánto se cae ahí y por su papel en el barrio.
func (m maquina) valor(casilla int) int {
	c := m.p.Tablero.Casillas[casilla]
	frec := frecuencias(m.p.Tablero)
	media := 1 / float64(len(frec))
	ajuste := min(max(frec[casilla]/media, 0.8), 1.3)
	extra := 1.0
	switch {
	case c.Tipo == reglas.TipoEstacion:
		extra += 0.25 * float64(m.estacionesPropias())
	case m.estrategica(casilla):
		extra += 0.5
	}
	return int(float64(c.Precio) * ajuste * extra)
}

func (m maquina) estacionesPropias() int {
	n := 0
	for _, c := range m.propias() {
		if m.p.Tablero.Casillas[c].Tipo == reglas.TipoEstacion {
			n++
		}
	}
	return n
}
