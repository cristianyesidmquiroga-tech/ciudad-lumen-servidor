package reglas

import "errors"

var (
	ErrNoEstaEnComisaria = errors.New("el jugador no está en la comisaría")
	ErrSinCartaFianza    = errors.New("el jugador no tiene carta fianza")
)

func (p *Partida) Tirar(j int) error {
	if err := p.validarTurno(j, FaseTirar); err != nil {
		return err
	}
	if p.tieneDeudas(j) {
		return ErrDeudaPendiente
	}
	t := p.tirada(j)
	p.evento(Evento{Tipo: EventoDados, Jugador: j, Dados: [2]int{t.A, t.B}})
	p.Fase = FaseFinal
	if p.Jugadores[j].EnComisaria {
		p.tirarEnComisaria(j, t)
		return nil
	}
	p.OtraTirada = false
	if t.Dobles() {
		p.DoblesSeguidos++
		if p.DoblesSeguidos == 3 {
			p.enviarAComisaria(j)
			return nil
		}
		p.OtraTirada = true
	}
	p.avanzar(j, t.Suma())
	p.resolverCasilla(j)
	p.cerrarAccion()
	return nil
}

// tirada usa dados justos; solo el jugador con Rescate repite una tirada baja después de dos seguidas.
func (p *Partida) tirada(j int) Tirada {
	jug := p.Jugadores[j]
	t := TirarDados(p.azar)
	if jug.Condiciones.Rescate && jug.TiradasBajas >= TiradasBajasRescate && t.Suma() <= SumaBaja {
		t = TirarDados(p.azar)
	}
	if t.Suma() <= SumaBaja {
		jug.TiradasBajas++
	} else {
		jug.TiradasBajas = 0
	}
	return t
}

func (p *Partida) PagarFianza(j int) error {
	if err := p.validarSalidaComisaria(j); err != nil {
		return err
	}
	jug := p.Jugadores[j]
	if jug.Efectivo < MultaComisaria {
		return ErrSinFondos
	}
	jug.Efectivo -= MultaComisaria
	p.evento(Evento{Tipo: EventoPago, Jugador: j, Monto: MultaComisaria})
	p.liberar(j)
	return nil
}

func (p *Partida) UsarCartaFianza(j int) error {
	if err := p.validarSalidaComisaria(j); err != nil {
		return err
	}
	jug := p.Jugadores[j]
	if len(jug.Fianzas) == 0 {
		return ErrSinCartaFianza
	}
	tipo := jug.Fianzas[0]
	jug.Fianzas = jug.Fianzas[1:]
	p.mazo(tipo).devolverFianza(p.Tablero)
	p.liberar(j)
	return nil
}

func (p *Partida) validarSalidaComisaria(j int) error {
	if err := p.validarTurno(j, FaseTirar); err != nil {
		return err
	}
	if !p.Jugadores[j].EnComisaria {
		return ErrNoEstaEnComisaria
	}
	return nil
}

// Con dobles sale sin volver a tirar; al tercer fallo paga la multa y avanza igual.
func (p *Partida) tirarEnComisaria(j int, t Tirada) {
	jug := p.Jugadores[j]
	if !t.Dobles() {
		jug.IntentosComisaria++
		if jug.IntentosComisaria < IntentosSalida {
			return
		}
		p.pagar(j, Banco, MultaComisaria)
	}
	p.liberar(j)
	p.OtraTirada = false
	p.avanzar(j, t.Suma())
	p.resolverCasilla(j)
	p.cerrarAccion()
}

func (p *Partida) liberar(j int) {
	jug := p.Jugadores[j]
	jug.EnComisaria = false
	jug.IntentosComisaria = 0
	p.evento(Evento{Tipo: EventoLibre, Jugador: j, Casilla: jug.Posicion})
}

func (p *Partida) enviarAComisaria(j int) {
	jug := p.Jugadores[j]
	jug.Posicion = p.Tablero.Comisaria
	jug.EnComisaria = true
	jug.IntentosComisaria = 0
	p.OtraTirada = false
	p.DoblesSeguidos = 0
	p.Fase = FaseFinal
	p.evento(Evento{Tipo: EventoComisaria, Jugador: j, Casilla: jug.Posicion})
}

// avanzar cobra Salida al pasar o caer; retroceder usa moverA y no cobra.
func (p *Partida) avanzar(j, pasos int) {
	jug := p.Jugadores[j]
	n := p.Tablero.NumCasillas()
	destino := jug.Posicion + pasos
	if destino >= n {
		monto := p.CobroSalida(j)
		jug.Efectivo += monto
		p.evento(Evento{Tipo: EventoSalida, Jugador: j, Monto: monto})
	}
	p.moverA(j, destino%n)
}

func (p *Partida) avanzarHasta(j, casilla int) {
	n := p.Tablero.NumCasillas()
	pasos := (casilla - p.Jugadores[j].Posicion + n) % n
	p.avanzar(j, pasos)
}

func (p *Partida) moverA(j, casilla int) {
	p.Jugadores[j].Posicion = casilla
	p.evento(Evento{Tipo: EventoMovimiento, Jugador: j, Casilla: casilla})
}

func (p *Partida) resolverCasilla(j int) {
	casilla := p.Jugadores[j].Posicion
	switch p.Tablero.Casillas[casilla].Tipo {
	case TipoCalle, TipoEstacion:
		p.caerEnPropiedad(j, casilla)
	case TipoSorpresa:
		p.sacarCarta(j, &p.Sorpresa)
	case TipoCajaVecinal:
		p.sacarCarta(j, &p.CajaVecinal)
	case TipoALaComisaria:
		p.enviarAComisaria(j)
	}
}

// cerrarAccion deja otra tirada solo si hubo dobles y nada la cortó.
func (p *Partida) cerrarAccion() {
	if p.Fase == FaseComprar || p.Fase == FaseTerminada {
		return
	}
	if p.OtraTirada && !p.Jugadores[p.Turno].EnComisaria {
		p.Fase = FaseTirar
		return
	}
	p.Fase = FaseFinal
}
