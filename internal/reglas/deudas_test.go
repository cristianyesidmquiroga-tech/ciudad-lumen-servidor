package reglas

import "testing"

func TestVenderConstruccion_MitadDePrecioYParejo(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	calles := callesLumen(puertoViejo)
	dar(p, 0, calles...)
	niveles(p, calles, 2, 2, 1)
	casa := p.Tablero.Casillas[calles[0]].Casa
	esperarError(t, p.VenderConstruccion(0, calles[2]), ErrVentaDispareja)
	if err := p.VenderConstruccion(0, calles[0]); err != nil {
		t.Fatal(err)
	}
	if p.Propiedades[calles[0]].Nivel != 1 || p.Jugadores[0].Efectivo != EfectivoInicial+casa/2 || p.CasasBanco != p.Tablero.CasasBanco+1 {
		t.Fatalf("nivel %d efectivo %d banco %d", p.Propiedades[calles[0]].Nivel, p.Jugadores[0].Efectivo, p.CasasBanco)
	}
	esperarError(t, p.VenderConstruccion(1, calles[1]), ErrNoEsSuTurno)
	esperarError(t, p.VenderConstruccion(0, 0), ErrNoEsCalle)
	niveles(p, calles, 0, 0, 0)
	esperarError(t, p.VenderConstruccion(0, calles[0]), ErrSinConstruccion)
}

func TestVenderConstruccion_EdificioVuelveComoCasas(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	calles := callesLumen(puertoViejo)
	dar(p, 0, calles...)
	niveles(p, calles, NivelEdificio, NivelEdificio, NivelEdificio)
	p.EdificiosBanco--
	if err := p.VenderConstruccion(0, calles[0]); err != nil {
		t.Fatal(err)
	}
	if p.Propiedades[calles[0]].Nivel != MaxCasasPorCalle || p.CasasBanco != p.Tablero.CasasBanco-MaxCasasPorCalle {
		t.Fatalf("nivel %d casas en banco %d", p.Propiedades[calles[0]].Nivel, p.CasasBanco)
	}
	p.CasasBanco = 1
	casa := p.Tablero.Casillas[calles[1]].Casa
	antes := p.Jugadores[0].Efectivo
	if err := p.VenderConstruccion(0, calles[1]); err != nil {
		t.Fatal(err)
	}
	if p.Propiedades[calles[1]].Nivel != 1 || p.CasasBanco != 0 || p.Jugadores[0].Efectivo != antes+4*casa/2 {
		t.Fatalf("sin casas en el banco: nivel %d efectivo %d", p.Propiedades[calles[1]].Nivel, p.Jugadores[0].Efectivo-antes)
	}
}

func TestHipotecar(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	calles := callesLumen(puertoViejo)
	dar(p, 0, calles...)
	niveles(p, calles, 0, 0, 1)
	esperarError(t, p.Hipotecar(0, calles[0]), ErrBarrioConstruido)
	niveles(p, calles, 0, 0, 0)
	if err := p.Hipotecar(0, calles[0]); err != nil {
		t.Fatal(err)
	}
	c := p.Tablero.Casillas[calles[0]]
	if !p.Propiedades[calles[0]].Hipotecada || p.Jugadores[0].Efectivo != EfectivoInicial+c.Precio/2 || p.Arriendo(calles[0]) != 0 {
		t.Fatalf("efectivo %d arriendo %d", p.Jugadores[0].Efectivo, p.Arriendo(calles[0]))
	}
	esperarError(t, p.Hipotecar(0, calles[0]), ErrYaHipotecada)
	esperarError(t, p.Construir(0, calles[1]), ErrBarrioHipotecado)
	esperarError(t, p.Hipotecar(0, 0), ErrNoHipotecable)
	esperarError(t, p.Hipotecar(0, calles[0]+100), ErrNoHipotecable)
	esperarError(t, p.Deshipotecar(0, -1), ErrNoHipotecable)
	esperarError(t, p.Hipotecar(1, calles[1]), ErrNoEsSuTurno)
	estacion := primeraDeTipo(p.Tablero, TipoEstacion)
	dar(p, 0, estacion)
	if err := p.Hipotecar(0, estacion); err != nil {
		t.Fatal(err)
	}
}

func TestDeshipotecar_CuestaDiezPorCientoMas(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	calle := callesLumen(puertoViejo)[0]
	dar(p, 0, calle)
	esperarError(t, p.Deshipotecar(0, calle), ErrNoHipotecada)
	p.Propiedades[calle].Hipotecada = true
	h := p.Tablero.Casillas[calle].Hipoteca
	if err := p.Deshipotecar(0, calle); err != nil {
		t.Fatal(err)
	}
	if p.Propiedades[calle].Hipotecada || p.Jugadores[0].Efectivo != EfectivoInicial-h-h/10 {
		t.Fatalf("efectivo %d", p.Jugadores[0].Efectivo)
	}
	p.Propiedades[calle].Hipotecada = true
	p.pagar(0, 1, EfectivoInicial*2)
	esperarError(t, p.Deshipotecar(0, calle), ErrDeudaPendiente)
	p.Deudas = nil
	p.Jugadores[0].Efectivo = 1
	esperarError(t, p.Deshipotecar(0, calle), ErrSinFondos)
	esperarError(t, p.Deshipotecar(1, calle), ErrNoEsSuTurno)
}

func TestDeuda_FueraDeTurnoJuntaYPaga(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	calle := callesLumen(puertoViejo)[0]
	dar(p, 1, calle)
	p.Jugadores[1].Efectivo = 10
	p.pagar(1, 0, 60)
	p.Fase = FaseFinal
	esperarError(t, p.TerminarTurno(0), ErrDeudaPendiente)
	esperarError(t, p.PagarDeudas(1), ErrSinFondos)
	esperarError(t, p.PagarDeudas(0), ErrSinDeudas)
	esperarError(t, p.Comprar(1), ErrNoEsSuTurno)
	if err := p.Hipotecar(1, calle); err != nil {
		t.Fatalf("el deudor no pudo hipotecar fuera de su turno: %v", err)
	}
	if err := p.PagarDeudas(1); err != nil {
		t.Fatal(err)
	}
	if len(p.Deudas) != 0 || p.Jugadores[0].Efectivo != EfectivoInicial+60 || p.DeudaDe(1) != 0 {
		t.Fatalf("deudas %v efectivo %d", p.Deudas, p.Jugadores[0].Efectivo)
	}
	if err := p.TerminarTurno(0); err != nil {
		t.Fatal(err)
	}
}

func TestDeuda_NoTiraConDeudas(t *testing.T) {
	p, az := partidaDePrueba(t, 2)
	p.pagar(0, Banco, EfectivoInicial+1)
	az.dados([2]int{1, 2})
	esperarError(t, p.Tirar(0), ErrDeudaPendiente)
}

func TestQuebrar_AnteUnJugador(t *testing.T) {
	p, _ := partidaDePrueba(t, 3)
	calles := callesLumen(puertoViejo)
	estacion := primeraDeTipo(p.Tablero, TipoEstacion)
	dar(p, 1, calles...)
	dar(p, 1, estacion)
	niveles(p, calles, 1, 1, 1)
	p.Propiedades[estacion].Hipotecada = true
	p.Jugadores[1].Fianzas = []TipoMazo{MazoSorpresa}
	p.Jugadores[1].Efectivo = 40
	p.pagar(1, 2, 5000)
	casa := p.Tablero.Casillas[calles[0]].Casa
	if err := p.Quebrar(1); err != nil {
		t.Fatal(err)
	}
	recibe := 40 + 3*casa/2 - p.Tablero.Casillas[estacion].Hipoteca/10
	if j := p.Jugadores[2]; j.Efectivo != EfectivoInicial+recibe || len(j.Fianzas) != 1 {
		t.Fatalf("heredero con %d y %d fianzas; quería %d", j.Efectivo, len(j.Fianzas), EfectivoInicial+recibe)
	}
	for _, c := range append(calles, estacion) {
		if pr := p.Propiedades[c]; pr.Dueno != 2 || pr.Nivel != 0 {
			t.Fatalf("casilla %d: %+v", c, pr)
		}
	}
	if !p.Jugadores[1].Quebrado || p.Jugadores[1].Efectivo != 0 || p.CasasBanco != p.Tablero.CasasBanco+3 || len(p.Deudas) != 0 {
		t.Fatalf("quebrado %+v banco %d deudas %v", p.Jugadores[1], p.CasasBanco, p.Deudas)
	}
	esperarError(t, p.Quebrar(1), ErrSinDeudas)
	if p.Fase == FaseTerminada || p.Turno != 0 {
		t.Fatalf("fase %d turno %d", p.Fase, p.Turno)
	}
}

func TestQuebrar_AnteElBancoDevuelveLibre(t *testing.T) {
	p, _ := partidaDePrueba(t, 3)
	calle := callesLumen(puertoViejo)[0]
	dar(p, 0, calle)
	p.Propiedades[calle].Hipotecada = true
	p.Jugadores[0].Fianzas = []TipoMazo{MazoCajaVecinal}
	cartas := len(p.CajaVecinal.Cartas)
	p.pagar(0, Banco, EfectivoInicial+1)
	p.pagar(2, 0, EfectivoInicial+1)
	if err := p.Quebrar(0); err != nil {
		t.Fatal(err)
	}
	if pr := p.Propiedades[calle]; pr.Dueno != Banco || pr.Hipotecada {
		t.Fatalf("calle %+v", pr)
	}
	if len(p.CajaVecinal.Cartas) != cartas+1 || p.Turno != 1 || p.Fase != FaseTirar {
		t.Fatalf("mazo %d turno %d fase %d", len(p.CajaVecinal.Cartas), p.Turno, p.Fase)
	}
	if len(p.Deudas) != 1 || p.Deudas[0].Acreedor != Banco {
		t.Fatalf("la deuda con el quebrado pasa a su heredero: %v", p.Deudas)
	}
}

func TestQuebrar_ElUltimoEnPieGana(t *testing.T) {
	p, _ := partidaDePrueba(t, 2)
	p.Subasta = &Subasta{Casilla: callesLumen(puertoViejo)[0], Postor: 0, Oferta: 100}
	p.Fase = FaseSubasta
	p.pagar(0, 1, EfectivoInicial+1)
	if err := p.Quebrar(0); err != nil {
		t.Fatal(err)
	}
	ultimo := p.Eventos[len(p.Eventos)-1]
	if p.Fase != FaseTerminada || ultimo.Tipo != EventoFin || ultimo.Jugador != 1 || p.Subasta != nil {
		t.Fatalf("fase %d último evento %+v", p.Fase, ultimo)
	}
	esperarError(t, p.Quebrar(1), ErrPartidaTerminada)
	esperarError(t, p.Hipotecar(1, 0), ErrPartidaTerminada)
}

func TestCualquierTablero_HipotecarPagarYQuebrar(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, _ := partidaEn(t, tab, 3)
		calles := tab.CallesDeBarrio(1)
		dar(p, 0, calles...)
		p.Jugadores[0].Efectivo = 0
		p.pagar(0, 1, tab.Casillas[calles[0]].Hipoteca)
		if err := p.Hipotecar(0, calles[0]); err != nil {
			t.Fatal(err)
		}
		if err := p.PagarDeudas(0); err != nil {
			t.Fatal(err)
		}
		p.pagar(0, 1, 100000)
		if err := p.Quebrar(0); err != nil {
			t.Fatal(err)
		}
		for _, c := range calles {
			if p.Propiedades[c].Dueno != 1 {
				t.Fatalf("calle %d con dueño %d", c, p.Propiedades[c].Dueno)
			}
		}
	})
}
