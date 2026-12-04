package reglas

import (
	"errors"
	"slices"
)

// RecargoDeshipoteca es el 10 % de 1.13 sobre el valor de la hipoteca.
const RecargoDeshipoteca = 10

var (
	ErrSinConstruccion  = errors.New("la calle no tiene construcciones")
	ErrVentaDispareja   = errors.New("primero hay que vender en las otras calles del barrio")
	ErrNoHipotecable    = errors.New("esa casilla no se puede hipotecar")
	ErrYaHipotecada     = errors.New("la casilla ya está hipotecada")
	ErrNoHipotecada     = errors.New("la casilla no está hipotecada")
	ErrBarrioConstruido = errors.New("primero hay que vender las construcciones del barrio")
	ErrSinDeudas        = errors.New("el jugador no tiene deudas")
)

// VenderConstruccion baja un nivel y paga la mitad de la casa (1.12); el edificio vuelve como 4 casas si el banco las tiene.
func (p *Partida) VenderConstruccion(j, casilla int) error {
	if err := p.validarJuntar(j); err != nil {
		return err
	}
	if err := p.validarVenta(j, casilla); err != nil {
		return err
	}
	c := p.Tablero.Casillas[casilla]
	pr := p.Propiedades[casilla]
	niveles := 1
	if pr.Nivel == NivelEdificio {
		casas := min(MaxCasasPorCalle, p.CasasBanco)
		niveles = NivelEdificio - casas
		p.EdificiosBanco++
		p.CasasBanco -= casas
	} else {
		p.CasasBanco++
	}
	pr.Nivel -= niveles
	monto := niveles * c.Casa / 2
	p.Jugadores[j].Efectivo += monto
	p.evento(Evento{Tipo: EventoVenta, Jugador: j, Casilla: casilla, Monto: monto})
	return nil
}

func (p *Partida) validarVenta(j, casilla int) error {
	if casilla < 0 || casilla >= p.Tablero.NumCasillas() || p.Tablero.Casillas[casilla].Tipo != TipoCalle {
		return ErrNoEsCalle
	}
	pr := p.Propiedades[casilla]
	switch {
	case pr.Dueno != j:
		return ErrNoEsDueno
	case pr.Nivel == 0:
		return ErrSinConstruccion
	}
	for _, i := range p.Tablero.CallesDeBarrio(p.Tablero.Casillas[casilla].Barrio) {
		if p.Propiedades[i].Nivel > pr.Nivel {
			return ErrVentaDispareja
		}
	}
	return nil
}

// Hipotecar entrega la mitad del precio; una calle exige su barrio sin construcciones (1.13).
func (p *Partida) Hipotecar(j, casilla int) error {
	if err := p.validarJuntar(j); err != nil {
		return err
	}
	if !p.Tablero.Comprable(casilla) {
		return ErrNoHipotecable
	}
	c := p.Tablero.Casillas[casilla]
	pr := p.Propiedades[casilla]
	switch {
	case pr.Dueno != j:
		return ErrNoEsDueno
	case pr.Hipotecada:
		return ErrYaHipotecada
	}
	if c.Tipo == TipoCalle {
		for _, i := range p.Tablero.CallesDeBarrio(c.Barrio) {
			if p.Propiedades[i].Nivel > 0 {
				return ErrBarrioConstruido
			}
		}
	}
	pr.Hipotecada = true
	p.Jugadores[j].Efectivo += c.Hipoteca
	p.evento(Evento{Tipo: EventoHipoteca, Jugador: j, Casilla: casilla, Monto: c.Hipoteca})
	return nil
}

// Deshipotecar solo va en el turno propio y sin deudas: cuesta la hipoteca más el recargo.
func (p *Partida) Deshipotecar(j, casilla int) error {
	if err := p.validarTurno(j, FaseTirar, FaseFinal); err != nil {
		return err
	}
	if !p.Tablero.Comprable(casilla) {
		return ErrNoHipotecable
	}
	pr := p.Propiedades[casilla]
	costo := p.CostoDeshipoteca(casilla)
	switch {
	case pr.Dueno != j:
		return ErrNoEsDueno
	case !pr.Hipotecada:
		return ErrNoHipotecada
	case p.tieneDeudas(j):
		return ErrDeudaPendiente
	case p.Jugadores[j].Efectivo < costo:
		return ErrSinFondos
	}
	pr.Hipotecada = false
	p.Jugadores[j].Efectivo -= costo
	p.evento(Evento{Tipo: EventoDeshipoteca, Jugador: j, Casilla: casilla, Monto: costo})
	return nil
}

func (p *Partida) CostoDeshipoteca(casilla int) int {
	h := p.Tablero.Casillas[casilla].Hipoteca
	return h + h*RecargoDeshipoteca/100
}

// DeudaDe suma lo que j debe hoy.
func (p *Partida) DeudaDe(j int) int {
	total := 0
	for _, d := range p.Deudas {
		if d.Deudor == j {
			total += d.Monto
		}
	}
	return total
}

// PagarDeudas salda todas las deudas de j de una vez; si no alcanza no paga ninguna.
func (p *Partida) PagarDeudas(j int) error {
	if err := p.validarDeudor(j); err != nil {
		return err
	}
	if p.Jugadores[j].Efectivo < p.DeudaDe(j) {
		return ErrSinFondos
	}
	var quedan []Deuda
	for _, d := range p.Deudas {
		if d.Deudor == j {
			p.saldar(d)
		} else {
			quedan = append(quedan, d)
		}
	}
	p.Deudas = quedan
	return nil
}

// Quebrar entrega todo al primer acreedor de j, jugador o banco (1.17), y lo saca de la partida.
func (p *Partida) Quebrar(j int) error {
	if err := p.validarDeudor(j); err != nil {
		return err
	}
	heredero := p.Deudas[slices.IndexFunc(p.Deudas, func(d Deuda) bool { return d.Deudor == j })].Acreedor
	p.Deudas = slices.DeleteFunc(p.Deudas, func(d Deuda) bool { return d.Deudor == j })
	for i := range p.Deudas {
		if p.Deudas[i].Acreedor == j {
			p.Deudas[i].Acreedor = heredero
		}
	}
	p.liquidar(j, heredero)
	p.Jugadores[j].Quebrado = true
	p.evento(Evento{Tipo: EventoQuiebra, Jugador: j, A: heredero})
	p.despuesDeQuiebra(j)
	return nil
}

func (p *Partida) validarDeudor(j int) error {
	if p.Fase == FaseTerminada {
		return ErrPartidaTerminada
	}
	if j < 0 || j >= len(p.Jugadores) || !p.tieneDeudas(j) {
		return ErrSinDeudas
	}
	return nil
}

// validarJuntar deja vender e hipotecar en el turno propio o, fuera de él, a quien debe (1.17).
func (p *Partida) validarJuntar(j int) error {
	if p.Fase == FaseTerminada {
		return ErrPartidaTerminada
	}
	if j >= 0 && j < len(p.Jugadores) && p.tieneDeudas(j) {
		return nil
	}
	return p.validarTurno(j, FaseTirar, FaseFinal)
}

// liquidar recorre en orden de casilla para que una partida con la misma semilla dé lo mismo.
func (p *Partida) liquidar(j, heredero int) {
	jug := p.Jugadores[j]
	for i := range p.Tablero.Casillas {
		pr, ok := p.Propiedades[i]
		if !ok || pr.Dueno != j {
			continue
		}
		if pr.Nivel == NivelEdificio {
			p.EdificiosBanco++
		} else {
			p.CasasBanco += pr.Nivel
		}
		if heredero != Banco {
			jug.Efectivo += pr.Nivel * p.Tablero.Casillas[i].Casa / 2
		}
		pr.Nivel = 0
		p.traspasar(i, heredero)
	}
	if heredero == Banco {
		for _, f := range jug.Fianzas {
			p.mazo(f).devolverFianza(p.Tablero)
		}
	} else {
		h := p.Jugadores[heredero]
		h.Fianzas = append(h.Fianzas, jug.Fianzas...)
		h.Efectivo += jug.Efectivo
	}
	jug.Fianzas = nil
	jug.Efectivo = 0
}

// traspasar: al banco vuelve libre; quien la recibe hipotecada paga el 10 % de la hipoteca.
func (p *Partida) traspasar(casilla, heredero int) {
	pr := p.Propiedades[casilla]
	pr.Dueno = heredero
	if heredero == Banco {
		pr.Hipotecada = false
		return
	}
	if pr.Hipotecada {
		p.pagar(heredero, Banco, p.Tablero.Casillas[casilla].Hipoteca*RecargoDeshipoteca/100)
	}
}

// TerminarPorPatrimonio cierra la partida y gana el activo con más patrimonio (1.18); Monto es ese patrimonio.
func (p *Partida) TerminarPorPatrimonio() error {
	if p.Fase == FaseTerminada {
		return ErrPartidaTerminada
	}
	mejor := -1
	for i, j := range p.Jugadores {
		if !j.Quebrado && (mejor < 0 || p.Patrimonio(i) > p.Patrimonio(mejor)) {
			mejor = i
		}
	}
	p.Fase = FaseTerminada
	p.Subasta = nil
	p.evento(Evento{Tipo: EventoFin, Jugador: mejor, Monto: p.Patrimonio(mejor)})
	return nil
}

// despuesDeQuiebra cierra la partida con un solo jugador en pie o pasa el turno de quien quebró.
func (p *Partida) despuesDeQuiebra(j int) {
	if s := p.Subasta; s != nil && s.Postor == j {
		s.Postor, s.Oferta = Banco, 0
	}
	if activos := p.otrosActivos(j); len(activos) == 1 {
		p.Fase = FaseTerminada
		p.Subasta = nil
		p.evento(Evento{Tipo: EventoFin, Jugador: activos[0]})
		return
	}
	if p.Turno == j {
		p.Subasta = nil
		p.pasarTurno()
	}
}
