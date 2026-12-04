package reglas

import (
	"slices"
	"testing"
)

func TestCartas_Mazos(t *testing.T) {
	porMazo := map[TipoMazo]int{}
	fianzas := map[TipoMazo]int{}
	for i, c := range TableroLumen().Cartas {
		if c.ID != i+1 {
			t.Fatalf("la carta en la posición %d tiene ID %d", i, c.ID)
		}
		if c.Texto == "" {
			t.Errorf("carta %d sin texto", c.ID)
		}
		porMazo[c.Mazo]++
		if c.Accion == AccionFianza {
			fianzas[c.Mazo]++
		}
	}
	for _, m := range []TipoMazo{MazoSorpresa, MazoCajaVecinal} {
		if porMazo[m] != 16 || fianzas[m] != 1 {
			t.Errorf("mazo %d: %d cartas y %d fianzas", m, porMazo[m], fianzas[m])
		}
	}
}

func TestCartas_MazosBarajados(t *testing.T) {
	p, err := NuevaPartida(TableroLumen(), []string{"Ana", "Beto"}, AzarSeguro{})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []Mazo{p.Sorpresa, p.CajaVecinal} {
		ids := slices.Clone(m.Cartas)
		slices.Sort(ids)
		if len(slices.Compact(ids)) != 16 {
			t.Fatalf("mazo %d con cartas repetidas o faltantes: %v", m.Tipo, m.Cartas)
		}
		for _, id := range ids {
			if TableroLumen().Carta(id).Mazo != m.Tipo {
				t.Fatalf("carta %d en el mazo equivocado", id)
			}
		}
	}
}

func TestCartas_RobarVuelveAlFondo(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	ponerArriba(&p.Sorpresa, 7)
	p.Jugadores[0].Posicion = 12
	p.sacarCarta(0, &p.Sorpresa)
	m := p.Sorpresa.Cartas
	if len(m) != 16 || m[15] != 7 || m[0] == 7 {
		t.Fatalf("mazo = %v", m)
	}
}

func TestCartas_Efectos(t *testing.T) {
	casos := []struct {
		id        int
		desde     int
		preparar  func(p *Partida)
		efectivo  int
		otros     int
		posicion  int
		comisaria bool
		comprar   bool
	}{
		{id: 1, desde: 12, efectivo: 2000, otros: 2000, posicion: 14, comprar: true},
		{id: 1, desde: 30, efectivo: 2000, otros: 2000, posicion: 32, comprar: true},
		{id: 2, desde: 12, efectivo: 2000, otros: 2000, posicion: 9},
		{id: 2, desde: 30, efectivo: 2000, otros: 2000, posicion: 9, comisaria: true},
		{id: 3, desde: 12, efectivo: 2000, otros: 2000, posicion: 16, comprar: true},
		{id: 3, desde: 30, efectivo: 2250, otros: 2000, posicion: 16, comprar: true},
		{id: 4, desde: 12, efectivo: 2000, otros: 2000, posicion: 35, comprar: true},
		{id: 5, desde: 12, efectivo: 2250, otros: 2000, posicion: 0},
		{id: 6, desde: 30, efectivo: 2000, otros: 2000, posicion: 9, comisaria: true},
		{id: 7, desde: 12, efectivo: 2050, otros: 2000, posicion: 12},
		{id: 8, desde: 12, efectivo: 2100, otros: 2000, posicion: 12},
		{id: 9, desde: 12, efectivo: 1970, otros: 2000, posicion: 12},
		{id: 10, desde: 12, efectivo: 1960, otros: 2020, posicion: 12},
		{id: 11, desde: 12, preparar: construido, efectivo: 2000 - 2*25 - 100, otros: 2000, posicion: 12},
		{id: 12, desde: 12, efectivo: 2000, otros: 2000, posicion: 12},
		{id: 13, desde: 12, efectivo: 2200, otros: 2000, posicion: 12},
		{id: 13, desde: 12, preparar: otroMasPobre, efectivo: 2050, otros: 1000, posicion: 12},
		{id: 14, desde: 12, efectivo: 1850, otros: 2000, posicion: 12},
		{id: 14, desde: 12, preparar: otroMasRico, efectivo: 2025, otros: 3000, posicion: 12},
		{id: 15, desde: 12, efectivo: 2000, otros: 2000, posicion: 18},
		{id: 15, desde: 30, efectivo: 2250, otros: 2000, posicion: 18},
		{id: 16, desde: 12, efectivo: 2120, otros: 2000, posicion: 12},
		{id: 17, desde: 20, efectivo: 2100, otros: 2000, posicion: 20},
		{id: 18, desde: 20, efectivo: 1920, otros: 2000, posicion: 20},
		{id: 19, desde: 20, efectivo: 2040, otros: 1980, posicion: 20},
		{id: 20, desde: 20, preparar: construido, efectivo: 2000 - 2*40 - 115, otros: 2000, posicion: 20},
		{id: 21, desde: 20, efectivo: 2025, otros: 2000, posicion: 20},
		{id: 22, desde: 20, efectivo: 2060, otros: 2000, posicion: 20},
		{id: 23, desde: 20, efectivo: 1950, otros: 2000, posicion: 20},
		{id: 24, desde: 20, efectivo: 2150, otros: 2000, posicion: 20},
		{id: 24, desde: 20, preparar: otroMasPobre, efectivo: 2020, otros: 1000, posicion: 20},
		{id: 25, desde: 2, efectivo: 2000, otros: 2000, posicion: 9, comisaria: true},
		{id: 26, desde: 20, efectivo: 2250, otros: 2000, posicion: 0},
		{id: 27, desde: 2, efectivo: 2000, otros: 2000, posicion: 2},
		{id: 28, desde: 20, efectivo: 1925, otros: 2000, posicion: 20},
		{id: 29, desde: 20, efectivo: 2045, otros: 2000, posicion: 20},
		{id: 30, desde: 20, efectivo: 2075, otros: 2000, posicion: 20},
		{id: 31, desde: 20, efectivo: 1900, otros: 2000, posicion: 20},
		{id: 32, desde: 20, efectivo: 2000, otros: 1985, posicion: 20},
	}
	for _, tc := range casos {
		c := TableroLumen().Carta(tc.id)
		t.Run(c.Texto, func(t *testing.T) {
			p, _ := partidaDePrueba(t, 3)
			p.Fase = FaseFinal
			p.Jugadores[0].Posicion = tc.desde
			if tc.preparar != nil {
				tc.preparar(p)
			}
			mazo := p.mazo(c.Mazo)
			ponerArriba(mazo, tc.id)
			p.sacarCarta(0, mazo)
			j := p.Jugadores[0]
			fase := FaseFinal
			if tc.comprar {
				fase = FaseComprar
			}
			if j.Efectivo != tc.efectivo || j.Posicion != tc.posicion || j.EnComisaria != tc.comisaria || p.Fase != fase {
				t.Fatalf("efectivo %d posición %d comisaría %v fase %d", j.Efectivo, j.Posicion, j.EnComisaria, p.Fase)
			}
			if got := p.Jugadores[1].Efectivo; got != tc.otros {
				t.Fatalf("el otro jugador quedó con %d; quería %d", got, tc.otros)
			}
			if c.Accion == AccionFianza && !slices.Equal(j.Fianzas, []TipoMazo{c.Mazo}) {
				t.Fatalf("fianzas = %v", j.Fianzas)
			}
		})
	}
}

func TestCartas_SalidaConPredial(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	construido(p)
	p.Jugadores[0].Posicion = 30
	ponerArriba(&p.Sorpresa, 15)
	p.sacarCarta(0, &p.Sorpresa)
	if got := p.Jugadores[0].Efectivo; got != 2000+250-60 {
		t.Fatalf("efectivo = %d; quería Salida menos 60 de predial", got)
	}
}

func TestCartas_PagarACadaUnoSinFondos(t *testing.T) {
	p, _ := partidaDePrueba(t, 3)
	p.Jugadores[0].Efectivo = 25
	ponerArriba(&p.Sorpresa, 10)
	p.sacarCarta(0, &p.Sorpresa)
	if p.Jugadores[0].Efectivo != 5 || len(p.Deudas) != 1 || p.Deudas[0] != (Deuda{Deudor: 0, Acreedor: 2, Monto: 20}) {
		t.Fatalf("efectivo %d deudas %v", p.Jugadores[0].Efectivo, p.Deudas)
	}
}

func TestCartas_CobrarDeCadaUnoIgnoraQuebrados(t *testing.T) {
	p, _ := partidaDePrueba(t, 3)
	p.Jugadores[2].Quebrado = true
	ponerArriba(&p.CajaVecinal, 19)
	p.sacarCarta(0, &p.CajaVecinal)
	if p.Jugadores[0].Efectivo != 2020 || p.Jugadores[2].Efectivo != 2000 {
		t.Fatalf("efectivo %d y quebrado %d", p.Jugadores[0].Efectivo, p.Jugadores[2].Efectivo)
	}
}

func TestCartas_AlCaerEnLaCasilla(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	p.Jugadores[0].Posicion = 8
	ponerArriba(&p.Sorpresa, 8)
	az.dados([2]int{1, 3})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	quiere := []TipoEvento{EventoDados, EventoMovimiento, EventoCarta, EventoCobro}
	if !slices.Equal(tipos(p.Eventos), quiere) || p.Eventos[2].Carta != 8 || p.Jugadores[0].Efectivo != 2100 {
		t.Fatalf("eventos %v efectivo %d", p.Eventos, p.Jugadores[0].Efectivo)
	}
}

// construido le da a j=0 Puerto Viejo con 1, 1 casas y un edificio: 2 casas, 1 edificio, predial 60.
func construido(p *Partida) {
	pv := callesLumen(puertoViejo)
	dar(p, 0, pv...)
	niveles(p, pv, 1, 1, 5)
}

func otroMasPobre(p *Partida) { p.Jugadores[1].Efectivo = 1000 }

func otroMasRico(p *Partida) { p.Jugadores[1].Efectivo = 3000 }
