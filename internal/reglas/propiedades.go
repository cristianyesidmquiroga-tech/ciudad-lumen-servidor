package reglas

func (p *Partida) Comprar(j int) error {
	if err := p.validarTurno(j, FaseComprar); err != nil {
		return err
	}
	precio := p.Tablero.Casillas[p.Pendiente].Precio
	jug := p.Jugadores[j]
	switch {
	case p.tieneDeudas(j):
		return ErrDeudaPendiente
	case jug.Efectivo < precio:
		return ErrSinFondos
	}
	jug.Efectivo -= precio
	p.Propiedades[p.Pendiente].Dueno = j
	p.evento(Evento{Tipo: EventoCompra, Jugador: j, Casilla: p.Pendiente, Monto: precio})
	p.Fase = FaseFinal
	p.cerrarAccion()
	return nil
}

// NoComprar abre la subasta obligatoria de 1.8.
func (p *Partida) NoComprar(j int) error {
	if err := p.validarTurno(j, FaseComprar); err != nil {
		return err
	}
	p.evento(Evento{Tipo: EventoSinCompra, Jugador: j, Casilla: p.Pendiente})
	p.abrirSubasta(j, p.Pendiente)
	return nil
}

// Arriendo es lo que cobra hoy la casilla; 0 si es del banco o está hipotecada.
func (p *Partida) Arriendo(casilla int) int {
	pr, ok := p.Propiedades[casilla]
	if !ok || pr.Dueno == Banco || pr.Hipotecada {
		return 0
	}
	c := p.Tablero.Casillas[casilla]
	if c.Tipo == TipoEstacion {
		return p.Tablero.ArriendoEstacion[p.estacionesDe(pr.Dueno)]
	}
	if pr.Nivel == 0 && p.barrioCompleto(pr.Dueno, c.Barrio) {
		return 2 * c.Arriendos[0]
	}
	return c.Arriendos[pr.Nivel]
}

func (p *Partida) caerEnPropiedad(j, casilla int) {
	pr := p.Propiedades[casilla]
	switch {
	case pr.Dueno == Banco:
		p.Pendiente = casilla
		p.Fase = FaseComprar
	case pr.Dueno != j:
		if monto := p.Arriendo(casilla); monto > 0 {
			p.evento(Evento{Tipo: EventoArriendo, Jugador: j, Casilla: casilla, Monto: monto, A: pr.Dueno})
			p.saldar(Deuda{Deudor: j, Acreedor: pr.Dueno, Monto: monto, Arriendo: true})
		}
	}
}

func (p *Partida) barrioCompleto(j int, b Barrio) bool {
	for _, i := range p.Tablero.CallesDeBarrio(b) {
		if p.Propiedades[i].Dueno != j {
			return false
		}
	}
	return true
}

func (p *Partida) estacionesDe(j int) int {
	n := 0
	for i, pr := range p.Propiedades {
		if p.Tablero.Casillas[i].Tipo == TipoEstacion && pr.Dueno == j {
			n++
		}
	}
	return n
}
