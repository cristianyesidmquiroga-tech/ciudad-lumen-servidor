package maquina

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

// azarFijo devuelve los valores en orden y luego ceros.
type azarFijo struct{ valores []int }

func (a *azarFijo) Intn(n int) int {
	if len(a.valores) == 0 {
		return 0
	}
	v := a.valores[0]
	a.valores = a.valores[1:]
	return v % n
}

// mesa deja a la máquina en el índice 0 con el turno; persona dice si el 1 es una persona.
func mesa(t *testing.T, persona bool) *reglas.Partida {
	t.Helper()
	asientos := []reglas.Asiento{{Nombre: "A", Maquina: true}, {Nombre: "B", Maquina: !persona}, {Nombre: "C", Maquina: true}}
	p, err := reglas.NuevaPartidaConAsientos(reglas.TableroLumen(), asientos, &azarFijo{})
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(p.Jugadores, func(a, b *reglas.Jugador) int { return int(a.Nombre[0]) - int(b.Nombre[0]) })
	p.Eventos = nil
	return p
}

// Barrio 1 del tablero de ejemplo (Puerto Viejo): calles 1, 3 y 4; la estación 5.
var puerto = []int{1, 3, 4}

func dar(p *reglas.Partida, j int, casillas ...int) {
	for _, c := range casillas {
		p.Propiedades[c].Dueno = j
	}
}

func pendiente(p *reglas.Partida, casilla, efectivo int) {
	p.Fase = reglas.FaseComprar
	p.Pendiente = casilla
	p.Jugadores[0].Efectivo = efectivo
}

func subasta(p *reglas.Partida, casilla, oferta, postor int) {
	p.Fase = reglas.FaseSubasta
	p.Subasta = &reglas.Subasta{Casilla: casilla, Oferta: oferta, Postor: postor}
}

func ultimo(p *reglas.Partida) reglas.TipoEvento {
	if len(p.Eventos) == 0 {
		return ""
	}
	return p.Eventos[len(p.Eventos)-1].Tipo
}

func TestJugar_PorNivelYFase(t *testing.T) {
	casos := []struct {
		nombre  string
		nivel   Nivel
		persona bool
		azar    []int
		armar   func(p *reglas.Partida)
		error   error
		quiere  reglas.TipoEvento
	}{
		{"tirar", Facil, false, nil, func(p *reglas.Partida) {}, nil, reglas.EventoMovimiento},
		{"no es su turno", Normal, false, nil, func(p *reglas.Partida) { p.Turno = 1 }, ErrSinAccion, ""},
		{"fácil compra al azar", Facil, false, []int{0}, func(p *reglas.Partida) { pendiente(p, 1, 2000) }, nil, reglas.EventoCompra},
		{"fácil deja pasar al azar", Facil, false, []int{1}, func(p *reglas.Partida) { pendiente(p, 1, 2000) }, nil, reglas.EventoSubasta},
		{"sin plata nadie compra", Dificil, false, nil, func(p *reglas.Partida) { pendiente(p, 1, 50) }, nil, reglas.EventoSubasta},
		{"normal compra con reserva", Normal, false, nil, func(p *reglas.Partida) { pendiente(p, 1, 400) }, nil, reglas.EventoCompra},
		{"normal no se queda sin reserva", Normal, false, nil, func(p *reglas.Partida) { pendiente(p, 1, 350) }, nil, reglas.EventoSubasta},
		{"difícil completa el barrio aunque gaste la reserva", Dificil, false, nil, func(p *reglas.Partida) {
			dar(p, 0, 1, 3)
			dar(p, 1, 6, 7, 8, 5)
			pendiente(p, 4, 250)
		}, nil, reglas.EventoCompra},
		{"difícil bloquea el barrio del rival", Dificil, false, nil, func(p *reglas.Partida) {
			dar(p, 1, 1, 3, 6, 7, 8, 5)
			pendiente(p, 4, 250)
		}, nil, reglas.EventoCompra},
		{"normal puja hasta el precio", Normal, false, nil, func(p *reglas.Partida) { subasta(p, 1, 90, 1) }, nil, reglas.EventoPuja},
		{"normal no pasa del precio", Normal, false, nil, func(p *reglas.Partida) { subasta(p, 1, 100, 1) }, ErrSinAccion, ""},
		{"fácil puja hasta la mitad", Facil, false, nil, func(p *reglas.Partida) { subasta(p, 1, 50, 1) }, ErrSinAccion, ""},
		{"no se puja a sí misma", Dificil, false, nil, func(p *reglas.Partida) { subasta(p, 1, 10, 0) }, ErrSinAccion, ""},
		{"difícil no le sube a otra máquina si hay persona", Dificil, true, nil, func(p *reglas.Partida) { subasta(p, 1, 10, 2) }, ErrSinAccion, ""},
		{"difícil sí le sube a la persona", Dificil, true, nil, func(p *reglas.Partida) { subasta(p, 1, 10, 1) }, nil, reglas.EventoPuja},
		{"normal construye en barrio completo", Normal, false, nil, func(p *reglas.Partida) {
			dar(p, 0, puerto...)
			p.Fase = reglas.FaseFinal
		}, nil, reglas.EventoConstruccion},
		{"normal no construye sin reserva", Normal, false, nil, func(p *reglas.Partida) {
			dar(p, 0, puerto...)
			p.Fase = reglas.FaseFinal
			p.Jugadores[0].Efectivo = 500
		}, nil, reglas.EventoTurno},
		{"fácil casi nunca construye", Facil, false, []int{3}, func(p *reglas.Partida) {
			dar(p, 0, puerto...)
			p.Fase = reglas.FaseFinal
		}, nil, reglas.EventoTurno},
		{"difícil hipoteca una calle suelta para construir", Dificil, false, nil, func(p *reglas.Partida) {
			dar(p, 0, append(puerto, 39%36, 11)...)
			p.Fase = reglas.FaseFinal
			p.Jugadores[0].Efectivo = 100
		}, nil, reglas.EventoHipoteca},
		{"termina el turno", Normal, false, nil, func(p *reglas.Partida) { p.Fase = reglas.FaseFinal }, nil, reglas.EventoTurno},
		{"espera a que otro pague", Normal, false, nil, func(p *reglas.Partida) {
			p.Fase = reglas.FaseFinal
			p.Deudas = []reglas.Deuda{{Deudor: 1, Acreedor: 0, Monto: 10}}
		}, ErrSinAccion, ""},
		{"normal usa la carta fianza", Normal, false, nil, func(p *reglas.Partida) {
			p.Jugadores[0].EnComisaria = true
			p.Jugadores[0].Fianzas = []reglas.TipoMazo{reglas.MazoSorpresa}
		}, nil, reglas.EventoLibre},
		{"normal paga la fianza", Normal, false, nil, func(p *reglas.Partida) { p.Jugadores[0].EnComisaria = true }, nil, reglas.EventoLibre},
		{"fácil busca par en la comisaría", Facil, false, nil, func(p *reglas.Partida) { p.Jugadores[0].EnComisaria = true }, nil, reglas.EventoLibre},
		{"difícil se queda adentro cuando todo tiene dueño", Dificil, false, nil, func(p *reglas.Partida) {
			for i := range p.Tablero.Casillas {
				if p.Tablero.Comprable(i) {
					dar(p, 1, i)
				}
			}
			p.Jugadores[0].EnComisaria = true
			p.Jugadores[0].Fianzas = []reglas.TipoMazo{reglas.MazoSorpresa}
		}, nil, reglas.EventoDados},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p := mesa(t, tc.persona)
			tc.armar(p)
			err := Jugar(p, 0, tc.nivel, &azarFijo{valores: tc.azar})
			if !errors.Is(err, tc.error) {
				t.Fatalf("error = %v; quería %v", err, tc.error)
			}
			if tc.quiere != "" && !slices.Contains(tipos(p), tc.quiere) {
				t.Fatalf("eventos %v; quería %s", tipos(p), tc.quiere)
			}
			if tc.quiere == reglas.EventoLibre && tc.nivel == Normal && slices.Contains(tipos(p), reglas.EventoDados) {
				t.Fatal("Normal sale pagando o con la carta, sin tirar")
			}
		})
	}
}

func tipos(p *reglas.Partida) []reglas.TipoEvento {
	var ts []reglas.TipoEvento
	for _, e := range p.Eventos {
		ts = append(ts, e.Tipo)
	}
	return ts
}

func TestJugar_DeudasPagaVendeHipotecaYQuiebra(t *testing.T) {
	p := mesa(t, false)
	dar(p, 1, puerto...)
	p.Propiedades[1].Nivel = 1
	p.Jugadores[1].Efectivo = 0
	p.Deudas = []reglas.Deuda{{Deudor: 1, Acreedor: 0, Monto: 1000}}
	pasos := []reglas.TipoEvento{reglas.EventoVenta, reglas.EventoHipoteca, reglas.EventoHipoteca, reglas.EventoHipoteca, reglas.EventoQuiebra}
	for i, quiere := range pasos {
		if err := Jugar(p, 1, Normal, &azarFijo{}); err != nil {
			t.Fatalf("paso %d: %v", i, err)
		}
		if ultimo(p) != quiere {
			t.Fatalf("paso %d: %s; quería %s", i, ultimo(p), quiere)
		}
	}
	if p.Propiedades[1].Dueno != 0 || !p.Jugadores[1].Quebrado {
		t.Fatal("el acreedor no recibió las calles")
	}
}

func TestJugar_DeudaQueAlcanzaSePaga(t *testing.T) {
	p := mesa(t, false)
	p.Deudas = []reglas.Deuda{{Deudor: 2, Acreedor: reglas.Banco, Monto: 300}}
	if err := Jugar(p, 2, Facil, &azarFijo{}); err != nil {
		t.Fatal(err)
	}
	if len(p.Deudas) != 0 || p.Jugadores[2].Efectivo != reglas.EfectivoInicial-300 {
		t.Fatalf("deudas %v efectivo %d", p.Deudas, p.Jugadores[2].Efectivo)
	}
}

func TestJugar_DificilConstruyeDondeVaACaerLaPersona(t *testing.T) {
	p := mesa(t, true)
	dar(p, 0, puerto...)
	dar(p, 0, 6, 7, 8)
	p.Fase = reglas.FaseFinal
	p.Jugadores[1].Posicion = 0
	if err := Jugar(p, 0, Dificil, &azarFijo{}); err != nil {
		t.Fatal(err)
	}
	if c := p.Eventos[len(p.Eventos)-1].Casilla; c != 6 && c != 7 && c != 8 {
		t.Fatalf("construyó en %d; la persona está a 6, 7 u 8 casillas de Barrio Jardín", c)
	}
}

func TestJugar_PartidaTerminada(t *testing.T) {
	p := mesa(t, false)
	p.Fase = reglas.FaseTerminada
	if err := Jugar(p, 0, Normal, &azarFijo{}); !errors.Is(err, reglas.ErrPartidaTerminada) {
		t.Fatalf("error = %v", err)
	}
	if err := Jugar(p, 9, Normal, &azarFijo{}); !errors.Is(err, reglas.ErrPartidaTerminada) {
		t.Fatalf("error = %v", err)
	}
}

func TestMesa(t *testing.T) {
	asientos, niveles, err := Mesa([]string{"Ana", "Beto"}, []Nivel{Normal, Dificil})
	if err != nil {
		t.Fatal(err)
	}
	if len(asientos) != 4 || len(niveles) != 2 || asientos[0].Condiciones != CondicionesDificil || asientos[0].Maquina || !asientos[3].Maquina {
		t.Fatalf("asientos %+v", asientos)
	}
	if niveles[asientos[3].Nombre] != Dificil {
		t.Fatalf("niveles %v", niveles)
	}
	sinDificil, _, _ := Mesa([]string{"Ana"}, []Nivel{Normal})
	if sinDificil[0].Condiciones != (reglas.Condiciones{}) {
		t.Fatal("sin máquinas difíciles la persona juega con el reglamento")
	}
	for _, mal := range []struct {
		personas []string
		maquinas []Nivel
	}{
		{nil, []Nivel{Facil}},
		{[]string{"a", "b", "c", "d", "e", "f"}, []Nivel{Facil}},
		{[]string{"a"}, nil},
		{[]string{"a", "b", "c"}, []Nivel{Facil, Facil, Facil, Facil}},
		{[]string{"a", "a"}, []Nivel{Facil}},
		{[]string{""}, []Nivel{Facil}},
		{[]string{"Máquina 1 (Fácil)"}, []Nivel{Facil}},
	} {
		if _, _, err := Mesa(mal.personas, mal.maquinas); !errors.Is(err, ErrMesa) {
			t.Fatalf("%v + %v: error = %v", mal.personas, mal.maquinas, err)
		}
	}
	if len(Dificil.Ventajas()) < 5 || Facil.String() != "Fácil" || Normal.String() != "Normal" {
		t.Fatal("textos de nivel")
	}
}

func TestLumenes(t *testing.T) {
	for n, quiere := range map[int]string{0: "L 0", 150: "L 150", 1500: "L 1.500", 2000: "L 2.000", 1234567: "L 1.234.567", -1500: "L -1.500"} {
		if got := Lumenes(n); got != quiere {
			t.Fatalf("%d da %q; quería %q", n, got, quiere)
		}
	}
	if !strings.Contains(strings.Join(Dificil.Ventajas(), " "), "L 1.500") {
		t.Fatal("las ventajas no usan el formato del juego")
	}
}
