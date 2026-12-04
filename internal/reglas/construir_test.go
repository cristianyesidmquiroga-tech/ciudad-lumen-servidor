package reglas

import "testing"

func TestConstruir_Errores(t *testing.T) {
	pv := callesLumen(puertoViejo)
	completo := func(p *Partida) { dar(p, 0, pv...) }
	casos := []struct {
		nombre   string
		preparar func(p *Partida)
		jugador  int
		casilla  int
		quiere   error
	}{
		{"estación", func(p *Partida) { dar(p, 0, 5) }, 0, 5, ErrNoEsCalle},
		{"casilla especial", completo, 0, 2, ErrNoEsCalle},
		{"fuera del tablero", completo, 0, 36, ErrNoEsCalle},
		{"negativa", completo, 0, -1, ErrNoEsCalle},
		{"calle ajena", func(p *Partida) { dar(p, 1, pv...) }, 0, 1, ErrNoEsDueno},
		{"barrio incompleto", func(p *Partida) { dar(p, 0, 1, 3) }, 0, 1, ErrBarrioIncompleto},
		{"barrio con hipoteca", func(p *Partida) { completo(p); p.Propiedades[4].Hipotecada = true }, 0, 1, ErrBarrioHipotecado},
		{"disparejo", func(p *Partida) { completo(p); niveles(p, pv, 1, 0, 0) }, 0, 1, ErrConstruirDisparejo},
		{"edificio sin las demás en cuatro", func(p *Partida) { completo(p); niveles(p, pv, 4, 3, 4) }, 0, 1, ErrConstruirDisparejo},
		{"ya tiene edificio", func(p *Partida) { completo(p); niveles(p, pv, 5, 5, 5) }, 0, 1, ErrConstruccionTope},
		{"sin efectivo", func(p *Partida) { completo(p); p.Jugadores[0].Efectivo = 59 }, 0, 1, ErrSinFondos},
		{"con deuda pendiente", func(p *Partida) { completo(p); p.Deudas = []Deuda{{Deudor: 0, Acreedor: 1, Monto: 500}} }, 0, 1, ErrDeudaPendiente},
		{"banco sin casas", func(p *Partida) { completo(p); p.CasasBanco = 0 }, 0, 1, ErrSinCasasBanco},
		{"banco sin edificios", func(p *Partida) { completo(p); niveles(p, pv, 4, 4, 4); p.EdificiosBanco = 0 }, 0, 1, ErrSinEdificiosBanco},
		{"no es su turno", func(p *Partida) { dar(p, 1, pv...) }, 1, 1, ErrNoEsSuTurno},
		{"mientras decide comprar", func(p *Partida) { completo(p); p.Fase = FaseComprar }, 0, 1, ErrFaseInvalida},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			p, _ := partidaDePrueba(t, 2)
			tc.preparar(p)
			esperarError(t, p.Construir(tc.jugador, tc.casilla), tc.quiere)
		})
	}
}

func TestConstruir_Casa(t *testing.T) {
	for _, fase := range []Fase{FaseTirar, FaseFinal} {
		p, _ := partidaDePrueba(t, 2)
		pv := callesLumen(puertoViejo)
		dar(p, 0, pv...)
		p.Fase = fase
		if err := p.Construir(0, 4); err != nil {
			t.Fatal(err)
		}
		if p.Propiedades[4].Nivel != 1 || p.Jugadores[0].Efectivo != 1940 || p.CasasBanco != 35 {
			t.Fatalf("fase %d: nivel %d efectivo %d casas %d", fase, p.Propiedades[4].Nivel, p.Jugadores[0].Efectivo, p.CasasBanco)
		}
	}
}

func TestConstruir_ParejoHastaCuatro(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	pv := callesLumen(puertoViejo)
	dar(p, 0, pv...)
	for ronda := 1; ronda <= MaxCasasPorCalle; ronda++ {
		if err := p.Construir(0, pv[0]); err != nil {
			t.Fatalf("ronda %d: %v", ronda, err)
		}
		esperarError(t, p.Construir(0, pv[0]), ErrConstruirDisparejo)
		for _, c := range pv[1:] {
			if err := p.Construir(0, c); err != nil {
				t.Fatalf("ronda %d calle %d: %v", ronda, c, err)
			}
		}
	}
	if p.CasasBanco != 36-12 || p.Jugadores[0].Efectivo != 2000-12*60 {
		t.Fatalf("casas %d efectivo %d", p.CasasBanco, p.Jugadores[0].Efectivo)
	}
}

func TestConstruir_Edificio(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	pv := callesLumen(puertoViejo)
	dar(p, 0, pv...)
	niveles(p, pv, 4, 4, 4)
	p.CasasBanco = 24
	if err := p.Construir(0, 3); err != nil {
		t.Fatal(err)
	}
	if p.Propiedades[3].Nivel != NivelEdificio || p.EdificiosBanco != 11 || p.CasasBanco != 28 || p.Jugadores[0].Efectivo != 1940 {
		t.Fatalf("nivel %d edificios %d casas %d efectivo %d",
			p.Propiedades[3].Nivel, p.EdificiosBanco, p.CasasBanco, p.Jugadores[0].Efectivo)
	}
	if err := p.Construir(0, 1); err != nil {
		t.Fatalf("otra calle en cuatro casas también puede tener edificio: %v", err)
	}
}
