package reglas

import (
	"sort"
	"testing"
)

var desventajas = Condiciones{EfectivoInicial: 1500, PagoSalida: 150, Impuesto: 10, Rescate: true}

// partidaConPersona deja a la persona (con desventajas) en el índice 0 y a la máquina en el 1.
func partidaConPersona(t *testing.T) (*Partida, *azarFijo) {
	t.Helper()
	az := &azarFijo{}
	asientos := []Asiento{{Nombre: "Ana", Condiciones: desventajas}, {Nombre: "Beto", Maquina: true}}
	p, err := NuevaPartidaConAsientos(TableroLumen(), asientos, az)
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(p.Jugadores, func(a, b int) bool { return p.Jugadores[a].Nombre < p.Jugadores[b].Nombre })
	p.Eventos = nil
	return p, az
}

func TestCondiciones_EfectivoInicialYMaquina(t *testing.T) {
	p, _ := partidaConPersona(t)
	if p.Jugadores[0].Efectivo != 1500 || p.Jugadores[1].Efectivo != EfectivoInicial {
		t.Fatalf("efectivo %d y %d", p.Jugadores[0].Efectivo, p.Jugadores[1].Efectivo)
	}
	if p.Jugadores[0].Maquina || !p.Jugadores[1].Maquina {
		t.Fatal("se perdió quién es máquina")
	}
}

func TestCondiciones_SalidaPagaMenosYConImpuesto(t *testing.T) {
	p, az := partidaConPersona(t)
	calle := callesLumen(puertoViejo)[0]
	dar(p, 0, calle)
	p.Propiedades[calle].Nivel = 1
	if got := p.CobroSalida(0); got != (150-PredialCasa)*9/10 {
		t.Fatalf("Salida de la persona = %d", got)
	}
	if got := p.CobroSalida(1); got != PagoSalida {
		t.Fatalf("Salida de la máquina = %d", got)
	}
	p.Jugadores[0].Posicion = 34
	az.dados([2]int{1, 2}) // cae en su propia calle: solo cambia la plata por Salida
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	if p.Jugadores[0].Efectivo != 1500+126 {
		t.Fatalf("efectivo %d tras pasar por Salida", p.Jugadores[0].Efectivo)
	}
}

func TestCondiciones_ImpuestoSoloEnArriendos(t *testing.T) {
	p, az := partidaConPersona(t)
	calle := callesLumen(puertoViejo)[0]
	dar(p, 0, calle)
	p.Turno = 1
	p.Jugadores[1].Posicion = calle - 3
	az.dados([2]int{1, 2})
	if err := p.Tirar(1); err != nil {
		t.Fatal(err)
	}
	arriendo := p.Tablero.Casillas[calle].Arriendos[0]
	if p.Jugadores[0].Efectivo != 1500+arriendo-arriendo/10 || p.Jugadores[1].Efectivo != EfectivoInicial-arriendo {
		t.Fatalf("persona %d máquina %d", p.Jugadores[0].Efectivo, p.Jugadores[1].Efectivo)
	}
	p.pagar(1, 0, 100)
	if p.Jugadores[0].Efectivo != 1500+arriendo-arriendo/10+100 {
		t.Fatal("el impuesto no aplica a pagos que no son arriendo")
	}
}

func TestCondiciones_ImpuestoTambienAlPagarLaDeuda(t *testing.T) {
	p, _ := partidaConPersona(t)
	p.Jugadores[1].Efectivo = 0
	p.saldar(Deuda{Deudor: 1, Acreedor: 0, Monto: 200, Arriendo: true})
	p.Jugadores[1].Efectivo = 200
	if err := p.PagarDeudas(1); err != nil {
		t.Fatal(err)
	}
	if p.Jugadores[0].Efectivo != 1500+180 {
		t.Fatalf("efectivo %d", p.Jugadores[0].Efectivo)
	}
}

func TestCondiciones_RescateDeDados(t *testing.T) {
	casos := []struct {
		nombre  string
		rescate bool
		previas int
		dados   [][2]int
		suma    int
	}{
		{"tercera baja se repite", true, 2, [][2]int{{1, 2}, {4, 5}}, 9},
		{"la repetición también puede salir baja", true, 2, [][2]int{{1, 2}, {1, 1}}, 2},
		{"con una sola baja antes no se repite", true, 1, [][2]int{{1, 2}, {4, 5}}, 3},
		{"una tirada alta no se toca", true, 2, [][2]int{{3, 4}}, 7},
		{"sin rescate no se repite", false, 2, [][2]int{{1, 2}, {4, 5}}, 3},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, az := partidaConPersona(t)
			p.Jugadores[0].Condiciones.Rescate = tc.rescate
			p.Jugadores[0].TiradasBajas = tc.previas
			az.dados(tc.dados...)
			if got := p.tirada(0); got.Suma() != tc.suma {
				t.Fatalf("suma %d; quería %d", got.Suma(), tc.suma)
			}
		})
	}
}

func TestCondiciones_CuentaTiradasBajas(t *testing.T) {
	p, az := partidaConPersona(t)
	az.dados([2]int{1, 2}, [2]int{2, 2}, [2]int{3, 3})
	for _, quiere := range []int{1, 2, 0} {
		p.tirada(0)
		if p.Jugadores[0].TiradasBajas != quiere {
			t.Fatalf("tiradas bajas %d; quería %d", p.Jugadores[0].TiradasBajas, quiere)
		}
	}
}

func TestCondiciones_FueraDeRango(t *testing.T) {
	for _, c := range []Condiciones{{EfectivoInicial: -1}, {PagoSalida: -5}, {Impuesto: -1}, {Impuesto: 101}} {
		_, err := NuevaPartidaConAsientos(TableroLumen(), []Asiento{{Nombre: "a", Condiciones: c}, {Nombre: "b"}}, &azarFijo{})
		esperarError(t, err, ErrCondiciones)
	}
}
