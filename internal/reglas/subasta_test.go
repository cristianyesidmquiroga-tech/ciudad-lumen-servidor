package reglas

import "testing"

type puja struct{ jugador, monto int }

// subastaAbierta deja a Ana sin comprar Calle Faro Chico (casilla 4), que queda en subasta.
func subastaAbierta(t *testing.T, n int) (*Partida, *azarFijo) {
	t.Helper()
	p, az := partidaDePrueba(t, n)
	az.dados([2]int{1, 3})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	if err := p.NoComprar(0); err != nil {
		t.Fatal(err)
	}
	return p, az
}

func pujar(t *testing.T, p *Partida, pujas ...puja) {
	t.Helper()
	for _, pj := range pujas {
		if err := p.Pujar(pj.jugador, pj.monto); err != nil {
			t.Fatalf("puja %+v: %v", pj, err)
		}
	}
}

func TestPujar(t *testing.T) {
	casos := []struct {
		nombre   string
		preparar func(p *Partida)
		previas  []puja
		puja     puja
		err      error
	}{
		{"primera puja de 10", nil, nil, puja{1, 10}, nil},
		{"primera puja de 50", nil, nil, puja{1, 50}, nil},
		{"primera puja de 100", nil, nil, puja{1, 100}, nil},
		{"primera puja bajo el mínimo", nil, nil, puja{1, 5}, ErrPujaInvalida},
		{"primera puja que no es 10, 50 ni 100", nil, nil, puja{1, 20}, ErrPujaInvalida},
		{"puja en cero", nil, nil, puja{1, 0}, ErrPujaInvalida},
		{"puja negativa", nil, nil, puja{1, -10}, ErrPujaInvalida},
		{"sube 10", nil, []puja{{1, 50}}, puja{2, 60}, nil},
		{"sube 50", nil, []puja{{1, 10}}, puja{2, 60}, nil},
		{"sube 100", nil, []puja{{1, 10}}, puja{2, 110}, nil},
		{"iguala la mejor oferta", nil, []puja{{1, 10}, {2, 60}}, puja{1, 60}, ErrPujaInvalida},
		{"sube 30", nil, []puja{{1, 10}, {2, 60}}, puja{1, 90}, ErrPujaInvalida},
		{"sube 150", nil, []puja{{1, 10}}, puja{2, 160}, ErrPujaInvalida},
		{"baja la oferta", nil, []puja{{1, 10}, {2, 60}}, puja{1, 50}, ErrPujaInvalida},
		{"el que no compró también puja", nil, []puja{{1, 10}}, puja{0, 20}, nil},
		{"más que su efectivo", func(p *Partida) { p.Jugadores[1].Efectivo = 40 }, nil, puja{1, 50}, ErrSinFondos},
		{"todo su efectivo", func(p *Partida) { p.Jugadores[1].Efectivo = 50 }, nil, puja{1, 50}, nil},
		{"se sube a sí mismo", nil, []puja{{1, 10}}, puja{1, 20}, ErrYaVaGanando},
		{"jugador quebrado", func(p *Partida) { p.Jugadores[2].Quebrado = true }, nil, puja{2, 10}, ErrNoPuedePujar},
		{"jugador que no existe", nil, nil, puja{3, 10}, ErrNoPuedePujar},
		{"índice negativo", nil, nil, puja{-1, 10}, ErrNoPuedePujar},
		{"con deudas sin pagar", func(p *Partida) {
			p.Deudas = []Deuda{{Deudor: 1, Acreedor: Banco, Monto: 10}}
		}, nil, puja{1, 10}, ErrDeudaPendiente},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, _ := subastaAbierta(t, 3)
			if tc.preparar != nil {
				tc.preparar(p)
			}
			pujar(t, p, tc.previas...)
			antes := *p.Subasta
			esperarError(t, p.Pujar(tc.puja.jugador, tc.puja.monto), tc.err)
			if tc.err != nil {
				if *p.Subasta != antes {
					t.Fatalf("una puja rechazada cambió la subasta: %+v", p.Subasta)
				}
				return
			}
			quiere := Subasta{Casilla: 4, Oferta: tc.puja.monto, Postor: tc.puja.jugador}
			ultimo := p.Eventos[len(p.Eventos)-1]
			if *p.Subasta != quiere || ultimo != (Evento{Tipo: EventoPuja, Jugador: tc.puja.jugador, Casilla: 4, Monto: tc.puja.monto}) {
				t.Fatalf("subasta %+v último evento %+v", p.Subasta, ultimo)
			}
		})
	}
}

func TestPujar_SinSubasta(t *testing.T) {
	casos := []struct {
		nombre   string
		preparar func(t *testing.T) *Partida
	}{
		{"al empezar el turno", func(t *testing.T) *Partida { p, _ := partidaDePrueba(t, 2); return p }},
		{"mientras decide comprar", func(t *testing.T) *Partida {
			p, az := partidaDePrueba(t, 2)
			az.dados([2]int{1, 3})
			_ = p.Tirar(0)
			return p
		}},
		{"después de cerrarla", func(t *testing.T) *Partida {
			p, _ := subastaAbierta(t, 2)
			_ = p.CerrarSubasta()
			return p
		}},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p := tc.preparar(t)
			esperarError(t, p.Pujar(1, 10), ErrSinSubasta)
			esperarError(t, p.CerrarSubasta(), ErrSinSubasta)
		})
	}
}

func TestCerrarSubasta_GanadorPagaAlBanco(t *testing.T) {
	casos := []struct {
		nombre  string
		pujas   []puja
		ganador int
		monto   int
	}{
		{"gana otro jugador", []puja{{1, 10}, {2, 60}, {1, 160}}, 1, 160},
		{"gana el que no compró", []puja{{1, 10}, {0, 110}}, 0, 110},
		{"gana con la única puja", []puja{{2, 10}}, 2, 10},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, _ := subastaAbierta(t, 3)
			pujar(t, p, tc.pujas...)
			if err := p.CerrarSubasta(); err != nil {
				t.Fatal(err)
			}
			if p.Propiedades[4].Dueno != tc.ganador || p.Subasta != nil || p.Fase != FaseFinal {
				t.Fatalf("dueño %d subasta %+v fase %d", p.Propiedades[4].Dueno, p.Subasta, p.Fase)
			}
			for i, jug := range p.Jugadores {
				quiere := EfectivoInicial
				if i == tc.ganador {
					quiere -= tc.monto
				}
				if jug.Efectivo != quiere {
					t.Fatalf("%s tiene %d; quería %d", jug.Nombre, jug.Efectivo, quiere)
				}
			}
			ultimo := p.Eventos[len(p.Eventos)-1]
			if ultimo != (Evento{Tipo: EventoSubastaGanada, Jugador: tc.ganador, Casilla: 4, Monto: tc.monto}) {
				t.Fatalf("último evento %+v", ultimo)
			}
		})
	}
}

func TestCerrarSubasta_Desierta(t *testing.T) {
	p, _ := subastaAbierta(t, 3)
	if err := p.CerrarSubasta(); err != nil {
		t.Fatal(err)
	}
	if p.Propiedades[4].Dueno != Banco || p.Subasta != nil || p.Fase != FaseFinal {
		t.Fatalf("dueño %d subasta %+v fase %d", p.Propiedades[4].Dueno, p.Subasta, p.Fase)
	}
	for _, jug := range p.Jugadores {
		if jug.Efectivo != EfectivoInicial {
			t.Fatalf("%s tiene %d", jug.Nombre, jug.Efectivo)
		}
	}
	if ultimo := p.Eventos[len(p.Eventos)-1]; ultimo != (Evento{Tipo: EventoSubastaDesierta, Jugador: 0, Casilla: 4}) {
		t.Fatalf("último evento %+v", ultimo)
	}
	if err := p.TerminarTurno(0); err != nil {
		t.Fatal(err)
	}
}

func TestSubasta_BloqueaLasAccionesDelTurno(t *testing.T) {
	casos := []struct {
		nombre string
		accion func(p *Partida) error
	}{
		{"tirar", func(p *Partida) error { return p.Tirar(0) }},
		{"comprar", func(p *Partida) error { return p.Comprar(0) }},
		{"no comprar otra vez", func(p *Partida) error { return p.NoComprar(0) }},
		{"construir", func(p *Partida) error { return p.Construir(0, 1) }},
		{"terminar turno", func(p *Partida) error { return p.TerminarTurno(0) }},
		{"pagar fianza", func(p *Partida) error { return p.PagarFianza(0) }},
		{"usar carta fianza", func(p *Partida) error { return p.UsarCartaFianza(0) }},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, _ := subastaAbierta(t, 2)
			dar(p, 0, callesLumen(puertoViejo)...)
			esperarError(t, tc.accion(p), ErrFaseInvalida)
			if p.Fase != FaseSubasta || p.Subasta == nil {
				t.Fatalf("fase %d subasta %+v", p.Fase, p.Subasta)
			}
		})
	}
}

func TestCerrarSubasta_ConDoblesVuelveATirar(t *testing.T) {
	casos := []struct {
		nombre string
		pujas  []puja
	}{
		{"desierta", nil},
		{"ganada por otro", []puja{{1, 10}}},
		{"ganada por el que tiró", []puja{{1, 10}, {0, 20}}},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, az := partidaDePrueba(t, 2)
			az.dados([2]int{2, 2}, [2]int{1, 2})
			_ = p.Tirar(0)
			if err := p.NoComprar(0); err != nil {
				t.Fatal(err)
			}
			pujar(t, p, tc.pujas...)
			if err := p.CerrarSubasta(); err != nil {
				t.Fatal(err)
			}
			if p.Fase != FaseTirar {
				t.Fatalf("tras dobles la fase es %d; quería volver a tirar", p.Fase)
			}
			if err := p.Tirar(0); err != nil || p.Jugadores[0].Posicion != 7 {
				t.Fatalf("segunda tirada: %v posición %d", err, p.Jugadores[0].Posicion)
			}
		})
	}
}
