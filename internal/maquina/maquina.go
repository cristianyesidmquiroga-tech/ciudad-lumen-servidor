package maquina

import (
	"errors"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

type Nivel int

const (
	Facil Nivel = iota
	Normal
	Dificil
)

// ErrSinAccion dice que a esta máquina no le toca hacer nada ahora (o que no quiere pujar).
var ErrSinAccion = errors.New("la máquina no tiene nada que hacer ahora")

func (n Nivel) String() string {
	switch n {
	case Facil:
		return "Fácil"
	case Normal:
		return "Normal"
	default:
		return "Difícil"
	}
}

// maquina solo lee lo que un jugador ve en la mesa: casillas, dueños, efectivo, deudas y subasta.
type maquina struct {
	p     *reglas.Partida
	j     int
	nivel Nivel
	azar  reglas.Azar
}

// Jugar hace una sola acción de j según la fase; quien la llama repite mientras no reciba ErrSinAccion.
func Jugar(p *reglas.Partida, j int, nivel Nivel, azar reglas.Azar) error {
	if p.Fase == reglas.FaseTerminada {
		return reglas.ErrPartidaTerminada
	}
	if j < 0 || j >= len(p.Jugadores) || p.Jugadores[j].Quebrado {
		return ErrSinAccion
	}
	m := maquina{p: p, j: j, nivel: nivel, azar: azar}
	switch {
	case p.DeudaDe(j) > 0:
		return m.juntar()
	case p.Fase == reglas.FaseSubasta:
		return m.pujar()
	case p.Turno != j:
		return ErrSinAccion
	case p.Fase == reglas.FaseComprar:
		return m.decidirCompra()
	case p.Fase == reglas.FaseTirar:
		if hizo, err := m.mejorar(); hizo || err != nil {
			return err
		}
		return m.tirar()
	}
	if hizo, err := m.mejorar(); hizo || err != nil {
		return err
	}
	if len(p.Deudas) > 0 {
		return ErrSinAccion
	}
	return p.TerminarTurno(j)
}

func (m maquina) yo() *reglas.Jugador { return m.p.Jugadores[m.j] }

func (m maquina) tirar() error {
	jug := m.yo()
	if jug.EnComisaria && m.quiereSalir() {
		if len(jug.Fianzas) > 0 {
			return m.p.UsarCartaFianza(m.j)
		}
		if jug.Efectivo-reglas.MultaComisaria >= m.reserva() {
			return m.p.PagarFianza(m.j)
		}
	}
	return m.p.Tirar(m.j)
}

// quiereSalir: Normal sale siempre que puede; Difícil sale mientras queden calles libres y se queda cuando la mesa ya cobra caro.
func (m maquina) quiereSalir() bool {
	switch m.nivel {
	case Facil:
		return false
	case Normal:
		return true
	}
	return m.inicio()
}

// inicio: todavía queda libre más de un tercio de lo que se puede comprar.
func (m maquina) inicio() bool {
	libres, total := 0, 0
	for i := range m.p.Tablero.Casillas {
		if !m.p.Tablero.Comprable(i) {
			continue
		}
		total++
		if m.p.Propiedades[i].Dueno == reglas.Banco {
			libres++
		}
	}
	return libres*3 > total
}

// reserva es lo que la máquina no gasta para poder pagar el próximo arriendo.
func (m maquina) reserva() int {
	switch m.nivel {
	case Facil:
		return 0
	case Normal:
		return reservaNormal
	}
	peor := 0
	for i := range m.p.Tablero.Casillas {
		if pr, ok := m.p.Propiedades[i]; ok && pr.Dueno != m.j && pr.Dueno != reglas.Banco {
			peor = max(peor, m.p.Arriendo(i))
		}
	}
	return min(max(reservaMinimaDificil, peor*3/4), reservaMaximaDificil)
}

const (
	reservaNormal        = 300
	reservaMinimaDificil = 150
	reservaMaximaDificil = 500
)

// esPersona: en mesas mixtas las máquinas difíciles juegan juntas contra las personas.
func (m maquina) esPersona(j int) bool {
	return j >= 0 && !m.p.Jugadores[j].Maquina
}

func (m maquina) hayPersonas() bool {
	for i, jug := range m.p.Jugadores {
		if !jug.Quebrado && m.esPersona(i) {
			return true
		}
	}
	return false
}
