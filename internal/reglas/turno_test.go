package reglas

import (
	"slices"
	"testing"
)

func TestTirar_Movimiento(t *testing.T) {
	casos := []struct {
		nombre   string
		desde    int
		dados    [2]int
		hasta    int
		efectivo int
		fase     Fase
	}{
		{"cae en calle libre", 0, [2]int{3, 4}, 7, 2000, FaseComprar},
		{"cae en Parque Central", 14, [2]int{1, 3}, 18, 2000, FaseFinal},
		{"visita la Comisaría", 5, [2]int{1, 3}, 9, 2000, FaseFinal},
		{"cae justo en Salida", 33, [2]int{1, 2}, 0, 2150, FaseFinal},
		{"pasa por Salida", 32, [2]int{2, 3}, 1, 2150, FaseComprar},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, az := partidaDePrueba(t, 2)
			p.Jugadores[0].Posicion = tc.desde
			az.dados(tc.dados)
			if err := p.Tirar(0); err != nil {
				t.Fatal(err)
			}
			j := p.Jugadores[0]
			if j.Posicion != tc.hasta || j.Efectivo != tc.efectivo || p.Fase != tc.fase || j.EnComisaria {
				t.Fatalf("posición %d efectivo %d fase %d comisaría %v", j.Posicion, j.Efectivo, p.Fase, j.EnComisaria)
			}
		})
	}
}

func TestTirar_SalidaConPredial(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	calles := callesLumen(puertoViejo)
	dar(p, 0, calles...)
	niveles(p, calles, 5, 4, 4)
	p.Jugadores[0].Posicion = 33
	az.dados([2]int{1, 2})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	if got := p.Jugadores[0].Efectivo; got != 2000+150-120 {
		t.Fatalf("efectivo = %d; quería cobrar 150 menos 120 de predial", got)
	}
}

func TestTirar_EventosEnOrden(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	p.Jugadores[0].Posicion = 33
	az.dados([2]int{2, 2})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	quiere := []TipoEvento{EventoDados, EventoSalida, EventoMovimiento}
	if !slices.Equal(tipos(p.Eventos), quiere) {
		t.Fatalf("eventos = %v; quería %v", tipos(p.Eventos), quiere)
	}
	if p.Eventos[0].Dados != [2]int{2, 2} || p.Eventos[2].Casilla != 1 {
		t.Fatalf("eventos = %+v", p.Eventos)
	}
}

func TestTirar_DoblesDanOtraTirada(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	az.dados([2]int{2, 2}, [2]int{1, 2})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	if err := p.NoComprar(0); err != nil {
		t.Fatal(err)
	}
	if p.Fase != FaseTirar {
		t.Fatalf("tras dobles la fase es %d; quería volver a tirar", p.Fase)
	}
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	if err := p.NoComprar(0); err != nil {
		t.Fatal(err)
	}
	if p.Fase != FaseFinal || p.Jugadores[0].Posicion != 7 {
		t.Fatalf("fase %d posición %d", p.Fase, p.Jugadores[0].Posicion)
	}
	esperarError(t, p.Tirar(0), ErrFaseInvalida)
}

func TestTirar_TresDoblesVaALaComisaria(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	az.dados([2]int{2, 2}, [2]int{3, 3}, [2]int{4, 4})
	for range 2 {
		if err := p.Tirar(0); err != nil {
			t.Fatal(err)
		}
		if err := p.NoComprar(0); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	j := p.Jugadores[0]
	if !j.EnComisaria || j.Posicion != TableroLumen().Comisaria || p.Fase != FaseFinal || j.Efectivo != 2000 {
		t.Fatalf("comisaría %v posición %d fase %d efectivo %d", j.EnComisaria, j.Posicion, p.Fase, j.Efectivo)
	}
}

func TestTirar_CasillaALaComisaria(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	p.Jugadores[0].Posicion = 21
	az.dados([2]int{3, 3})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	j := p.Jugadores[0]
	if !j.EnComisaria || j.Posicion != TableroLumen().Comisaria || p.Fase != FaseFinal || p.OtraTirada {
		t.Fatalf("comisaría %v posición %d fase %d otra tirada %v", j.EnComisaria, j.Posicion, p.Fase, p.OtraTirada)
	}
}

func TestTirar_Validaciones(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	esperarError(t, p.Tirar(1), ErrNoEsSuTurno)
	p.Fase = FaseFinal
	esperarError(t, p.Tirar(0), ErrFaseInvalida)
}

func TestComisaria_TirarAdentro(t *testing.T) {
	casos := []struct {
		nombre    string
		intentos  int
		dados     [2]int
		posicion  int
		efectivo  int
		adentro   bool
		intentoDe int
		fase      Fase
	}{
		{"primer fallo se queda", 0, [2]int{1, 2}, 9, 2000, true, 1, FaseFinal},
		{"segundo fallo se queda", 1, [2]int{1, 2}, 9, 2000, true, 2, FaseFinal},
		{"tercer fallo paga y avanza", 2, [2]int{1, 3}, 13, 1950, false, 0, FaseComprar},
		{"dobles sale sin volver a tirar", 0, [2]int{3, 3}, 15, 2000, false, 0, FaseComprar},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, az := partidaDePrueba(t, 2)
			p.enviarAComisaria(0)
			p.Fase = FaseTirar
			p.Jugadores[0].IntentosComisaria = tc.intentos
			az.dados(tc.dados)
			if err := p.Tirar(0); err != nil {
				t.Fatal(err)
			}
			j := p.Jugadores[0]
			if j.Posicion != tc.posicion || j.Efectivo != tc.efectivo || j.EnComisaria != tc.adentro ||
				j.IntentosComisaria != tc.intentoDe || p.Fase != tc.fase {
				t.Fatalf("posición %d efectivo %d adentro %v intentos %d fase %d",
					j.Posicion, j.Efectivo, j.EnComisaria, j.IntentosComisaria, p.Fase)
			}
			if tc.fase == FaseComprar {
				_ = p.NoComprar(0)
				if p.Fase != FaseFinal {
					t.Fatalf("al salir le dejaron tirar otra vez")
				}
			}
		})
	}
}

func TestComisaria_PagarFianza(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	p.enviarAComisaria(0)
	p.Fase = FaseTirar
	if err := p.PagarFianza(0); err != nil {
		t.Fatal(err)
	}
	j := p.Jugadores[0]
	if j.EnComisaria || j.Efectivo != 1950 || p.Fase != FaseTirar {
		t.Fatalf("adentro %v efectivo %d fase %d", j.EnComisaria, j.Efectivo, p.Fase)
	}
	az.dados([2]int{2, 2})
	if err := p.Tirar(0); err != nil {
		t.Fatal(err)
	}
	if j.Posicion != 13 || !p.OtraTirada {
		t.Fatalf("tras pagar no juega normal: posición %d otra tirada %v", j.Posicion, p.OtraTirada)
	}
}

func TestComisaria_Errores(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	esperarError(t, p.PagarFianza(0), ErrNoEstaEnComisaria)
	esperarError(t, p.UsarCartaFianza(0), ErrNoEstaEnComisaria)
	p.enviarAComisaria(0)
	esperarError(t, p.PagarFianza(0), ErrFaseInvalida)
	p.Fase = FaseTirar
	esperarError(t, p.UsarCartaFianza(0), ErrSinCartaFianza)
	p.Jugadores[0].Efectivo = 49
	esperarError(t, p.PagarFianza(0), ErrSinFondos)
	esperarError(t, p.PagarFianza(1), ErrNoEsSuTurno)
}

func TestComisaria_UsarCartaFianza(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	p.Jugadores[0].Posicion = 20
	ponerArriba(&p.CajaVecinal, 27)
	p.sacarCarta(0, &p.CajaVecinal)
	if len(p.CajaVecinal.Cartas) != 15 {
		t.Fatalf("la fianza se quedó en el mazo: %d cartas", len(p.CajaVecinal.Cartas))
	}
	p.enviarAComisaria(0)
	p.Fase = FaseTirar
	if err := p.UsarCartaFianza(0); err != nil {
		t.Fatal(err)
	}
	j := p.Jugadores[0]
	if j.EnComisaria || len(j.Fianzas) != 0 || j.Efectivo != 2000 {
		t.Fatalf("adentro %v fianzas %d efectivo %d", j.EnComisaria, len(j.Fianzas), j.Efectivo)
	}
	m := p.CajaVecinal.Cartas
	if len(m) != 16 || m[len(m)-1] != 27 {
		t.Fatalf("la fianza no volvió al fondo de Caja Vecinal: %v", m)
	}
}
