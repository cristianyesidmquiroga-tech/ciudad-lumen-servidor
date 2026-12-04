package reglas

import (
	"encoding/json"
	"fmt"
	"testing"
)

// datosSinteticos arma un tablero válido de n casillas (múltiplo de 4, desde 20) con barrios de 3 calles.
func datosSinteticos(n int) datosTablero {
	lado := n / 4
	esquinas := map[int]string{0: "salida", lado: "comisaria", 2 * lado: "parque", 3 * lado: "a_la_comisaria"}
	d := datosTablero{Nombre: fmt.Sprintf("Sintético %d", n), CasasBanco: 3 * n / 2, EdificiosBanco: n / 3}
	calles, estaciones := 0, 0
	for i := range n {
		if tipo, ok := esquinas[i]; ok {
			d.Casillas = append(d.Casillas, datosCasilla{Nombre: tipo, Tipo: tipo})
			continue
		}
		k := i % lado
		switch {
		case k == 1 && i/lado%2 == 0:
			d.Casillas = append(d.Casillas, datosCasilla{Nombre: fmt.Sprintf("Sorpresa %d", i), Tipo: "sorpresa"})
		case k == 1:
			d.Casillas = append(d.Casillas, datosCasilla{Nombre: fmt.Sprintf("Caja %d", i), Tipo: "caja_vecinal"})
		case k == lado/2:
			estaciones++
			d.Casillas = append(d.Casillas, datosCasilla{Nombre: fmt.Sprintf("Estación %d", i), Tipo: "estacion", Precio: 200})
		default:
			precio := 60 + 20*calles
			base := precio / 10
			d.Casillas = append(d.Casillas, datosCasilla{
				Nombre: fmt.Sprintf("Calle %d", i), Tipo: "calle", Barrio: calles/3 + 1,
				Precio: precio, Casa: 50, Arriendos: []int{base, 5 * base, 15 * base, 30 * base, 40 * base, 50 * base},
			})
			calles++
		}
	}
	for b := range (calles + 2) / 3 {
		d.Barrios = append(d.Barrios, fmt.Sprintf("Barrio %d", b+1))
	}
	d.ArriendoEstacion = []int{0}
	for e := range estaciones {
		d.ArriendoEstacion = append(d.ArriendoEstacion, 25<<e)
	}
	for _, mazo := range []string{"sorpresa", "caja_vecinal"} {
		d.Cartas = append(d.Cartas,
			datosCarta{Mazo: mazo, Accion: "cobrar", Monto: 50, Texto: "Cobra"},
			datosCarta{Mazo: mazo, Accion: "pagar", Monto: 30, Texto: "Paga"},
			datosCarta{Mazo: mazo, Accion: "avanzar_a", Destino: d.Casillas[n-1].Nombre, Texto: "Avanza"},
			datosCarta{Mazo: mazo, Accion: "siguiente_estacion", Texto: "Estación"},
			datosCarta{Mazo: mazo, Accion: "retroceder", Monto: 3, Texto: "Retrocede"},
			datosCarta{Mazo: mazo, Accion: "comisaria", Texto: "Comisaría"},
			datosCarta{Mazo: mazo, Accion: "fianza", Texto: "Fianza"},
			datosCarta{Mazo: mazo, Accion: "vaca", Monto: 15, Extra: 30, Texto: "Vaca"},
		)
	}
	return d
}

func cargarDatos(t *testing.T, d datosTablero) (*Tablero, error) {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return CargarTablero(b)
}

// tablerosValidos es el de ejemplo más sintéticos de otros tamaños, incluido uno de 48.
func tablerosValidos(t *testing.T) map[string]*Tablero {
	t.Helper()
	ts := map[string]*Tablero{"lumen": TableroLumen()}
	for _, n := range []int{20, 40, 48, 64} {
		tab, err := cargarDatos(t, datosSinteticos(n))
		if err != nil {
			t.Fatalf("sintético %d: %v", n, err)
		}
		ts[tab.Nombre] = tab
	}
	return ts
}

func enCadaTablero(t *testing.T, prueba func(t *testing.T, tab *Tablero)) {
	t.Helper()
	for nombre, tab := range tablerosValidos(t) {
		t.Run(nombre, func(t *testing.T) { prueba(t, tab) })
	}
}

func primeraDeTipo(tab *Tablero, tipo TipoCasilla) int {
	for _, c := range tab.Casillas {
		if c.Tipo == tipo {
			return c.Indice
		}
	}
	return -1
}
