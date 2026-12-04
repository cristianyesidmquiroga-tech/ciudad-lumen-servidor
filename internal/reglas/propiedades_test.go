package reglas

import (
	"slices"
	"testing"
)

func TestComprar(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	az.dados([2]int{1, 3})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	if p.Fase != FaseComprar || p.Pendiente != 4 {
		t.Fatalf("fase %d pendiente %d", p.Fase, p.Pendiente)
	}
	esperarError(t, p.Comprar(1), ErrNoEsSuTurno)
	if err := p.Comprar(0); err != nil {
		t.Fatal(err)
	}
	if p.Propiedades[4].Dueno != 0 || p.Jugadores[0].Efectivo != 1880 || p.Fase != FaseFinal {
		t.Fatalf("dueño %d efectivo %d fase %d", p.Propiedades[4].Dueno, p.Jugadores[0].Efectivo, p.Fase)
	}
	esperarError(t, p.Comprar(0), ErrFaseInvalida)
}

func TestComprar_SinFondos(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	p.Jugadores[0].Efectivo = 119
	az.dados([2]int{1, 3})
	_ = p.Tirar(0)
	esperarError(t, p.Comprar(0), ErrSinFondos)
	if p.Fase != FaseComprar || p.Propiedades[4].Dueno != Banco {
		t.Fatalf("fase %d dueño %d", p.Fase, p.Propiedades[4].Dueno)
	}
}

func TestNoComprar_AbreLaSubasta(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	esperarError(t, p.NoComprar(0), ErrFaseInvalida)
	az.dados([2]int{1, 3})
	_ = p.Tirar(0)
	esperarError(t, p.NoComprar(1), ErrNoEsSuTurno)
	if err := p.NoComprar(0); err != nil {
		t.Fatal(err)
	}
	if p.Fase != FaseSubasta || *p.Subasta != (Subasta{Casilla: 4, Postor: Banco}) || p.Propiedades[4].Dueno != Banco {
		t.Fatalf("fase %d subasta %+v dueño %d", p.Fase, p.Subasta, p.Propiedades[4].Dueno)
	}
	quiere := []TipoEvento{EventoDados, EventoMovimiento, EventoSinCompra, EventoSubasta}
	if !slices.Equal(tipos(p.Eventos), quiere) {
		t.Fatalf("eventos = %v; quería %v", tipos(p.Eventos), quiere)
	}
}

func TestArriendo(t *testing.T) {
	pv := callesLumen(puertoViejo)
	casos := []struct {
		nombre   string
		preparar func(p *Partida)
		casilla  int
		quiere   int
	}{
		{"del banco no cobra", func(p *Partida) {}, 1, 0},
		{"base", func(p *Partida) { dar(p, 1, 1) }, 1, 8},
		{"barrio completo dobla la base", func(p *Partida) { dar(p, 1, pv...) }, 1, 16},
		{"barrio completo en la calle cara", func(p *Partida) { dar(p, 1, pv...) }, 4, 20},
		{"barrio de dos dueños no dobla", func(p *Partida) { dar(p, 1, 1, 3); dar(p, 0, 4) }, 1, 8},
		{"una casa", func(p *Partida) { dar(p, 1, pv...); niveles(p, pv, 1, 0, 0) }, 1, 40},
		{"dos casas", func(p *Partida) { dar(p, 1, pv...); niveles(p, pv, 2, 1, 1) }, 1, 120},
		{"tres casas", func(p *Partida) { dar(p, 1, pv...); niveles(p, pv, 3, 2, 2) }, 1, 260},
		{"cuatro casas", func(p *Partida) { dar(p, 1, pv...); niveles(p, pv, 4, 4, 4) }, 4, 345},
		{"edificio", func(p *Partida) { dar(p, 1, pv...); niveles(p, pv, 5, 4, 4) }, 1, 400},
		{"sin casas en esa calle dobla aunque las otras tengan", func(p *Partida) { dar(p, 1, pv...); niveles(p, pv, 0, 1, 1) }, 1, 16},
		{"hipotecada no cobra", func(p *Partida) { dar(p, 1, 1); p.Propiedades[1].Hipotecada = true }, 1, 0},
		{"una estación", func(p *Partida) { dar(p, 1, 5) }, 5, 30},
		{"dos estaciones", func(p *Partida) { dar(p, 1, 5, 14) }, 14, 60},
		{"tres estaciones", func(p *Partida) { dar(p, 1, 5, 14, 23) }, 23, 120},
		{"cuatro estaciones", func(p *Partida) { dar(p, 1, 5, 14, 23, 32) }, 32, 240},
		{"estación hipotecada no cobra", func(p *Partida) { dar(p, 1, 5, 14); p.Propiedades[5].Hipotecada = true }, 5, 0},
		{"casilla no comprable", func(p *Partida) {}, 2, 0},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, _ := partidaDePrueba(t, 2)
			tc.preparar(p)
			if got := p.Arriendo(tc.casilla); got != tc.quiere {
				t.Fatalf("arriendo = %d; quería %d", got, tc.quiere)
			}
		})
	}
}

func TestArriendo_AlCaer(t *testing.T) {
	casos := []struct {
		nombre    string
		preparar  func(p *Partida)
		pagador   int
		receptor  int
		comisaria bool
	}{
		{"paga al dueño", func(p *Partida) { dar(p, 1, 4) }, 1990, 2010, false},
		{"en su propia calle no paga", func(p *Partida) { dar(p, 0, 4) }, 2000, 2000, false},
		{"el dueño cobra desde la comisaría", func(p *Partida) { dar(p, 1, 4) }, 1990, 2010, true},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, az := partidaDePrueba(t, 2)
			tc.preparar(p)
			p.Jugadores[1].EnComisaria = tc.comisaria
			az.dados([2]int{1, 3})
			if err := p.Tirar(0); err != nil {
				t.Fatal(err)
			}
			if p.Jugadores[0].Efectivo != tc.pagador || p.Jugadores[1].Efectivo != tc.receptor || p.Fase != FaseFinal {
				t.Fatalf("pagador %d receptor %d fase %d", p.Jugadores[0].Efectivo, p.Jugadores[1].Efectivo, p.Fase)
			}
		})
	}
}

func TestArriendo_SinFondosQuedaDeuda(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	dar(p, 1, callesLumen(lasColinas)...)
	niveles(p, callesLumen(lasColinas), 5, 5, 5)
	p.Jugadores[0].Posicion = 30
	p.Jugadores[0].Efectivo = 100
	az.dados([2]int{1, 2})
	_ = p.Tirar(0) // cae en 33, Mirador Alto con edificio
	if p.Jugadores[0].Efectivo != 100 || len(p.Deudas) != 1 || p.Deudas[0] != (Deuda{Deudor: 0, Acreedor: 1, Monto: 1700, Arriendo: true}) {
		t.Fatalf("efectivo %d deudas %v", p.Jugadores[0].Efectivo, p.Deudas)
	}
	esperarError(t, p.TerminarTurno(0), ErrDeudaPendiente)
}

// 1.17: con una deuda sin pagar no se gasta en otra cosa.
func TestComprar_ConDeudaPendiente(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	p.Fase, p.Pendiente = FaseComprar, 1
	p.Deudas = []Deuda{{Deudor: 0, Acreedor: Banco, Monto: 50}}
	esperarError(t, p.Comprar(0), ErrDeudaPendiente)
	if p.Propiedades[1].Dueno != Banco || p.Jugadores[0].Efectivo != EfectivoInicial {
		t.Fatalf("dueño %d efectivo %d", p.Propiedades[1].Dueno, p.Jugadores[0].Efectivo)
	}
}
