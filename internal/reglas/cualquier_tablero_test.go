package reglas

import "testing"

func TestCualquierTablero_Preparacion(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, _ := partidaEn(t, tab, 6)
		comprables := 0
		for i := range tab.Casillas {
			if tab.Comprable(i) {
				comprables++
			}
		}
		if len(p.Propiedades) != comprables || p.CasasBanco != tab.CasasBanco || p.EdificiosBanco != tab.EdificiosBanco {
			t.Fatalf("propiedades %d de %d, banco %d casas y %d edificios", len(p.Propiedades), comprables, p.CasasBanco, p.EdificiosBanco)
		}
		for _, m := range []Mazo{p.Sorpresa, p.CajaVecinal} {
			for _, id := range m.Cartas {
				if tab.Carta(id).Mazo != m.Tipo {
					t.Fatalf("carta %d en el mazo equivocado", id)
				}
			}
		}
	})
}

func TestCualquierTablero_DaLaVueltaYCobraSalida(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, az := partidaEn(t, tab, 2)
		n := tab.NumCasillas()
		p.Jugadores[0].Posicion = n - 1
		az.dados([2]int{1, 2})
		if err := p.Tirar(0); err != nil {
			t.Fatal(err)
		}
		if got := primeraMovida(p); got != 2 {
			t.Fatalf("llegó a %d; quería 2", got)
		}
		if p.Eventos[1].Tipo != EventoSalida || p.Eventos[1].Monto != PagoSalida {
			t.Fatalf("eventos = %+v", p.Eventos)
		}
	})
}

func TestCualquierTablero_CaerEnCalleYComprar(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, az := partidaEn(t, tab, 2)
		calle := tab.CallesDeBarrio(1)[0]
		p.Jugadores[0].Posicion = (calle - 4 + tab.NumCasillas()) % tab.NumCasillas()
		az.dados([2]int{1, 3})
		if err := p.Tirar(0); err != nil {
			t.Fatal(err)
		}
		if err := p.Comprar(0); err != nil {
			t.Fatal(err)
		}
		if p.Propiedades[calle].Dueno != 0 || p.Jugadores[0].Efectivo > EfectivoInicial+PagoSalida-tab.Casillas[calle].Precio {
			t.Fatalf("dueño %d efectivo %d", p.Propiedades[calle].Dueno, p.Jugadores[0].Efectivo)
		}
	})
}

func TestCualquierTablero_ArriendoPorNivel(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		for b := Barrio(1); int(b) <= len(tab.Barrios); b++ {
			p, _ := partidaEn(t, tab, 2)
			calles := tab.CallesDeBarrio(b)
			c := tab.Casillas[calles[0]]
			dar(p, 1, calles[0])
			if len(calles) > 1 && p.Arriendo(c.Indice) != c.Arriendos[0] {
				t.Fatalf("%s: base %d", c.Nombre, p.Arriendo(c.Indice))
			}
			dar(p, 1, calles...)
			if p.Arriendo(c.Indice) != 2*c.Arriendos[0] {
				t.Fatalf("%s: barrio completo cobra %d", c.Nombre, p.Arriendo(c.Indice))
			}
			for nivel := 1; nivel <= NivelEdificio; nivel++ {
				p.Propiedades[c.Indice].Nivel = nivel
				if p.Arriendo(c.Indice) != c.Arriendos[nivel] {
					t.Fatalf("%s nivel %d: %d", c.Nombre, nivel, p.Arriendo(c.Indice))
				}
			}
		}
	})
}

func TestCualquierTablero_ArriendoDeEstaciones(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, _ := partidaEn(t, tab, 2)
		var propias []int
		for _, c := range tab.Casillas {
			if c.Tipo != TipoEstacion {
				continue
			}
			propias = append(propias, c.Indice)
			dar(p, 1, c.Indice)
			if got := p.Arriendo(c.Indice); got != tab.ArriendoEstacion[len(propias)] {
				t.Fatalf("con %d estaciones cobra %d", len(propias), got)
			}
		}
	})
}

func TestCualquierTablero_ConstruirParejoHastaEdificio(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, _ := partidaEn(t, tab, 2)
		calles := tab.CallesDeBarrio(Barrio(len(tab.Barrios)))
		dar(p, 0, calles...)
		p.Jugadores[0].Efectivo = 100000
		for nivel := 1; nivel <= NivelEdificio; nivel++ {
			for _, c := range calles {
				if err := p.Construir(0, c); err != nil {
					t.Fatalf("nivel %d calle %d: %v", nivel, c, err)
				}
			}
		}
		if p.CasasBanco != tab.CasasBanco || p.EdificiosBanco != tab.EdificiosBanco-len(calles) {
			t.Fatalf("banco con %d casas y %d edificios", p.CasasBanco, p.EdificiosBanco)
		}
		esperarError(t, p.Construir(0, calles[0]), ErrConstruccionTope)
		esperarError(t, p.Construir(0, tab.NumCasillas()), ErrNoEsCalle)
	})
}

func TestCualquierTablero_CasillaALaComisaria(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, az := partidaEn(t, tab, 2)
		p.Jugadores[0].Posicion = primeraDeTipo(tab, TipoALaComisaria) - 3
		az.dados([2]int{1, 2})
		if err := p.Tirar(0); err != nil {
			t.Fatal(err)
		}
		if j := p.Jugadores[0]; !j.EnComisaria || j.Posicion != tab.Comisaria {
			t.Fatalf("comisaría %v posición %d", j.EnComisaria, j.Posicion)
		}
	})
}

func TestCualquierTablero_SiguienteEstacion(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		n := tab.NumCasillas()
		for desde := range n {
			e := tab.SiguienteEstacion(desde)
			if tab.Casillas[e].Tipo != TipoEstacion {
				t.Fatalf("desde %d llega a %d, que no es estación", desde, e)
			}
			for paso := 1; paso < (e-desde+n)%n; paso++ {
				if tab.Casillas[(desde+paso)%n].Tipo == TipoEstacion {
					t.Fatalf("desde %d se salta la estación %d", desde, (desde+paso)%n)
				}
			}
		}
	})
}

func TestCualquierTablero_CartasDeMovimiento(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		n := tab.NumCasillas()
		for _, c := range tab.Cartas {
			if c.Accion != AccionRetroceder && c.Accion != AccionAvanzarA {
				continue
			}
			p, _ := partidaEn(t, tab, 2)
			p.Fase = FaseFinal
			desde := primeraDeTipo(tab, TipoSorpresa)
			if c.Mazo == MazoCajaVecinal {
				desde = primeraDeTipo(tab, TipoCajaVecinal)
			}
			p.Jugadores[0].Posicion = desde
			mazo := p.mazo(c.Mazo)
			ponerArriba(mazo, c.ID)
			p.sacarCarta(0, mazo)
			quiere := c.Destino
			if c.Accion == AccionRetroceder {
				quiere = (desde - c.Monto + n) % n
			}
			if got := primeraMovida(p); got != quiere {
				t.Fatalf("carta %d desde %d: llegó a %d; quería %d", c.ID, desde, got, quiere)
			}
		}
	})
}

func TestCualquierTablero_SubastaAlNoComprar(t *testing.T) {
	enCadaTablero(t, func(t *testing.T, tab *Tablero) {
		p, az := partidaEn(t, tab, 3)
		calle := tab.CallesDeBarrio(1)[0]
		p.Jugadores[0].Posicion = (calle - 4 + tab.NumCasillas()) % tab.NumCasillas()
		az.dados([2]int{1, 3})
		if err := p.Tirar(0); err != nil {
			t.Fatal(err)
		}
		if err := p.NoComprar(0); err != nil {
			t.Fatal(err)
		}
		antes := p.Jugadores[0].Efectivo
		pujar(t, p, puja{1, 10}, puja{2, 110}, puja{0, 160})
		if err := p.CerrarSubasta(); err != nil {
			t.Fatal(err)
		}
		if p.Propiedades[calle].Dueno != 0 || p.Jugadores[0].Efectivo != antes-160 || p.Fase != FaseFinal {
			t.Fatalf("dueño %d efectivo %d fase %d", p.Propiedades[calle].Dueno, p.Jugadores[0].Efectivo, p.Fase)
		}
	})
}

// primeraMovida ignora lo que pase después, como otra carta en la casilla de llegada.
func primeraMovida(p *Partida) int {
	for _, e := range p.Eventos {
		if e.Tipo == EventoMovimiento {
			return e.Casilla
		}
	}
	return -1
}
