package reglas

import (
	"slices"
	"testing"
)

func TestNuevaPartida_CantidadDeJugadores(t *testing.T) {
	casos := []struct {
		n   int
		err error
	}{{0, ErrJugadores}, {1, ErrJugadores}, {2, nil}, {4, nil}, {6, nil}, {7, ErrJugadores}}
	for _, tc := range casos {
		nombres := make([]string, tc.n)
		_, err := NuevaPartida(TableroLumen(), nombres, &azarFijo{})
		if err != tc.err {
			t.Errorf("%d jugadores: error %v; quería %v", tc.n, err, tc.err)
		}
	}
}

func TestNuevaPartida_Preparacion(t *testing.T) {
	p, _ := partidaDePrueba(t, 4)
	for _, j := range p.Jugadores {
		if j.Efectivo != 2000 || j.Posicion != 0 || j.EnComisaria {
			t.Errorf("%s arranca con %+v", j.Nombre, *j)
		}
	}
	if p.CasasBanco != 36 || p.EdificiosBanco != 12 {
		t.Errorf("banco con %d casas y %d edificios", p.CasasBanco, p.EdificiosBanco)
	}
	if len(p.Propiedades) != 28 {
		t.Errorf("hay %d propiedades; quería 24 calles + 4 estaciones", len(p.Propiedades))
	}
	for i, pr := range p.Propiedades {
		if pr.Dueno != Banco {
			t.Errorf("casilla %d arranca con dueño %d", i, pr.Dueno)
		}
	}
	if p.Turno != 0 || p.Fase != FaseTirar {
		t.Errorf("turno %d fase %d", p.Turno, p.Fase)
	}
}

func TestNuevaPartida_SorteaElOrden(t *testing.T) {
	p, err := NuevaPartida(TableroLumen(), []string{"Ana", "Beto", "Caro"}, &azarFijo{valores: []int{0, 0}})
	if err != nil {
		t.Fatal(err)
	}
	var orden []string
	for _, j := range p.Jugadores {
		orden = append(orden, j.Nombre)
	}
	if !slices.Equal(orden, []string{"Beto", "Caro", "Ana"}) {
		t.Fatalf("orden = %v", orden)
	}
}

func TestTerminarTurno(t *testing.T) {
	casos := []struct {
		nombre    string
		turno     int
		quebrados []int
		quiere    int
	}{
		{"pasa al siguiente", 0, nil, 1},
		{"vuelve al primero", 2, nil, 0},
		{"salta al quebrado", 0, []int{1}, 2},
		{"salta varios quebrados", 1, []int{2, 0}, 1},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, _ := partidaDePrueba(t, 3)
			p.Turno, p.Fase, p.DoblesSeguidos = tc.turno, FaseFinal, 2
			for _, q := range tc.quebrados {
				p.Jugadores[q].Quebrado = true
			}
			if err := p.TerminarTurno(tc.turno); err != nil {
				t.Fatal(err)
			}
			if p.Turno != tc.quiere || p.Fase != FaseTirar || p.DoblesSeguidos != 0 {
				t.Fatalf("turno %d fase %d dobles %d", p.Turno, p.Fase, p.DoblesSeguidos)
			}
		})
	}
}

func TestTerminarTurno_Errores(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	esperarError(t, p.TerminarTurno(0), ErrFaseInvalida)
	p.Fase = FaseFinal
	esperarError(t, p.TerminarTurno(1), ErrNoEsSuTurno)
	p.Deudas = []Deuda{{Deudor: 0, Acreedor: Banco, Monto: 10}}
	esperarError(t, p.TerminarTurno(0), ErrDeudaPendiente)
	p.Fase = FaseTerminada
	esperarError(t, p.TerminarTurno(0), ErrPartidaTerminada)
}

func TestPredialYCobroDeSalida(t *testing.T) {
	casos := []struct {
		nombre  string
		niveles []int
		predial int
		cobro   int
	}{
		{"sin construcciones", []int{0, 0, 0}, 0, 250},
		{"tres casas", []int{1, 1, 1}, 30, 220},
		{"doce casas", []int{4, 4, 4}, 120, 130},
		{"edificio y ocho casas", []int{5, 4, 4}, 120, 130},
		{"tres edificios", []int{5, 5, 5}, 120, 130},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, _ := partidaDePrueba(t, 2)
			calles := callesLumen(lasColinas)
			dar(p, 0, calles...)
			niveles(p, calles, tc.niveles...)
			if p.Predial(0) != tc.predial || p.CobroSalida(0) != tc.cobro {
				t.Fatalf("predial %d cobro %d", p.Predial(0), p.CobroSalida(0))
			}
		})
	}
}

func TestCobroDeSalida_NuncaNegativo(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	for _, b := range []Barrio{lasColinas, centroFinanciero, puertoViejo} {
		calles := callesLumen(b)
		dar(p, 0, calles...)
		niveles(p, calles, 5, 5, 5)
	}
	if p.Predial(0) != 360 || p.CobroSalida(0) != 0 {
		t.Fatalf("predial %d cobro %d", p.Predial(0), p.CobroSalida(0))
	}
}

func TestPatrimonio(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	dar(p, 0, 1, 3, 4, 5)
	niveles(p, []int{1, 3, 4}, 2, 2, 5)
	p.Propiedades[5].Hipotecada = true
	p.Jugadores[0].Fianzas = []TipoMazo{MazoSorpresa}
	// 2000 efectivo + 320 calles + 125 estación hipotecada + 9 construcciones de 60 + 50 fianza
	if got := p.Patrimonio(0); got != 2000+320+125+9*60+50 {
		t.Fatalf("patrimonio = %d", got)
	}
	if got := p.Patrimonio(1); got != 2000 {
		t.Fatalf("patrimonio del otro = %d", got)
	}
}

func TestPagar_SinFondosDejaDeuda(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	p.Jugadores[0].Efectivo = 30
	p.pagar(0, 1, 50)
	if p.Jugadores[0].Efectivo != 30 || p.Jugadores[1].Efectivo != 2000 {
		t.Fatalf("se movió plata sin alcanzar: %d y %d", p.Jugadores[0].Efectivo, p.Jugadores[1].Efectivo)
	}
	if !slices.Equal(p.Deudas, []Deuda{{Deudor: 0, Acreedor: 1, Monto: 50}}) {
		t.Fatalf("deudas = %v", p.Deudas)
	}
}
