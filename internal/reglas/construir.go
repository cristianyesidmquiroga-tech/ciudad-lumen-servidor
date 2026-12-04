package reglas

import "errors"

var (
	ErrNoEsCalle          = errors.New("solo se construye en calles")
	ErrNoEsDueno          = errors.New("la calle no es del jugador")
	ErrBarrioIncompleto   = errors.New("falta completar el barrio")
	ErrBarrioHipotecado   = errors.New("hay una calle del barrio hipotecada")
	ErrConstruccionTope   = errors.New("la calle ya tiene edificio")
	ErrConstruirDisparejo = errors.New("primero hay que emparejar las otras calles del barrio")
	ErrSinCasasBanco      = errors.New("el banco no tiene casas")
	ErrSinEdificiosBanco  = errors.New("el banco no tiene edificios")
)

// Construir sube un nivel: casa hasta 4 y luego edificio, que devuelve las 4 casas al banco.
func (p *Partida) Construir(j, casilla int) error {
	if err := p.validarTurno(j, FaseTirar, FaseFinal); err != nil {
		return err
	}
	if err := p.validarConstruccion(j, casilla); err != nil {
		return err
	}
	c := p.Tablero.Casillas[casilla]
	pr := p.Propiedades[casilla]
	if pr.Nivel == MaxCasasPorCalle {
		p.EdificiosBanco--
		p.CasasBanco += MaxCasasPorCalle
	} else {
		p.CasasBanco--
	}
	p.Jugadores[j].Efectivo -= c.Casa
	pr.Nivel++
	p.evento(Evento{Tipo: EventoConstruccion, Jugador: j, Casilla: casilla, Monto: c.Casa})
	return nil
}

func (p *Partida) validarConstruccion(j, casilla int) error {
	if casilla < 0 || casilla >= p.Tablero.NumCasillas() || p.Tablero.Casillas[casilla].Tipo != TipoCalle {
		return ErrNoEsCalle
	}
	c := p.Tablero.Casillas[casilla]
	pr := p.Propiedades[casilla]
	if pr.Dueno != j {
		return ErrNoEsDueno
	}
	minimo := NivelEdificio
	for _, i := range p.Tablero.CallesDeBarrio(c.Barrio) {
		otra := p.Propiedades[i]
		if otra.Dueno != j {
			return ErrBarrioIncompleto
		}
		if otra.Hipotecada {
			return ErrBarrioHipotecado
		}
		minimo = min(minimo, otra.Nivel)
	}
	switch {
	case p.tieneDeudas(j):
		return ErrDeudaPendiente
	case pr.Nivel == NivelEdificio:
		return ErrConstruccionTope
	case pr.Nivel != minimo:
		return ErrConstruirDisparejo
	case p.Jugadores[j].Efectivo < c.Casa:
		return ErrSinFondos
	case pr.Nivel == MaxCasasPorCalle && p.EdificiosBanco == 0:
		return ErrSinEdificiosBanco
	case pr.Nivel < MaxCasasPorCalle && p.CasasBanco == 0:
		return ErrSinCasasBanco
	}
	return nil
}
