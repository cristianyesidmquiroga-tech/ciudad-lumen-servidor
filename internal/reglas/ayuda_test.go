package reglas

import (
	"slices"
	"sort"
	"testing"
)

func partidaDePrueba(t *testing.T, n int) (*Partida, *azarFijo) {
	t.Helper()
	return partidaEn(t, TableroLumen(), n)
}

// partidaEn deja a los jugadores en orden alfabético para que el índice 0 sea Ana.
func partidaEn(t *testing.T, tab *Tablero, n int) (*Partida, *azarFijo) {
	t.Helper()
	az := &azarFijo{}
	nombres := []string{"Ana", "Beto", "Caro", "Dani", "Eva", "Fede"}[:n]
	p, err := NuevaPartida(tab, nombres, az)
	if err != nil {
		t.Fatalf("NuevaPartida: %v", err)
	}
	sort.Slice(p.Jugadores, func(a, b int) bool { return p.Jugadores[a].Nombre < p.Jugadores[b].Nombre })
	p.Eventos = nil
	return p, az
}

// rechazarCalle no la compra y deja la subasta desierta.
func rechazarCalle(t *testing.T, p *Partida, j int) {
	t.Helper()
	if err := p.NoComprar(j); err != nil {
		t.Fatal(err)
	}
	if err := p.CerrarSubasta(); err != nil {
		t.Fatal(err)
	}
}

func dar(p *Partida, j int, casillas ...int) {
	for _, c := range casillas {
		p.Propiedades[c].Dueno = j
	}
}

func niveles(p *Partida, casillas []int, nivel ...int) {
	for i, c := range casillas {
		p.Propiedades[c].Nivel = nivel[i]
	}
}

func ponerArriba(m *Mazo, id int) {
	i := slices.Index(m.Cartas, id)
	m.Cartas = append([]int{id}, slices.Delete(m.Cartas, i, i+1)...)
}

func tipos(eventos []Evento) []TipoEvento {
	var ts []TipoEvento
	for _, e := range eventos {
		ts = append(ts, e.Tipo)
	}
	return ts
}

func esperarError(t *testing.T, got, want error) {
	t.Helper()
	if got != want {
		t.Fatalf("error = %v; quería %v", got, want)
	}
}

// Barrios del tablero de ejemplo, en el orden de tableros/lumen.json.
const (
	puertoViejo      Barrio = 1
	centroFinanciero Barrio = 7
	lasColinas       Barrio = 8
)

func callesLumen(b Barrio) []int {
	return TableroLumen().CallesDeBarrio(b)
}
