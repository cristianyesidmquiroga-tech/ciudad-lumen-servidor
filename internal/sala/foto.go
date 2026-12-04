package sala

import (
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/maquina"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

var fases = map[reglas.Fase]string{
	reglas.FaseTirar:     "tirar",
	reglas.FaseComprar:   "comprar",
	reglas.FaseFinal:     "final",
	reglas.FaseSubasta:   "subasta",
	reglas.FaseTerminada: "terminada",
}

var mazos = map[reglas.TipoMazo]string{reglas.MazoSorpresa: "sorpresa", reglas.MazoCajaVecinal: "caja_vecinal"}

type casillaFoto struct {
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Barrio    int    `json:"barrio"`
	Precio    int    `json:"precio"`
	Casa      int    `json:"casa"`
	Hipoteca  int    `json:"hipoteca"`
	Arriendos []int  `json:"arriendos"`
}

type jugadorFoto struct {
	Nombre            string `json:"nombre"`
	Puesto            int    `json:"puesto"`
	Maquina           bool   `json:"maquina"`
	Conectado         bool   `json:"conectado"`
	Personaje         string `json:"personaje"`
	Color             string `json:"color"`
	Ficha             string `json:"ficha"`
	Efectivo          int    `json:"efectivo"`
	Posicion          int    `json:"posicion"`
	EnComisaria       bool   `json:"en_comisaria"`
	IntentosComisaria int    `json:"intentos_comisaria"`
	Fianzas           int    `json:"fianzas"`
	Quebrado          bool   `json:"quebrado"`
	Patrimonio        int    `json:"patrimonio"`
}

type subastaFoto struct {
	Casilla   int   `json:"casilla"`
	Oferta    int   `json:"oferta"`
	Postor    int   `json:"postor"`
	Retirados []int `json:"retirados"`
	Segundos  int   `json:"segundos"`
}

type deudaFoto struct {
	Deudor   int `json:"deudor"`
	Acreedor int `json:"acreedor"`
	Monto    int `json:"monto"`
}

type bancoFoto struct {
	Casas     int `json:"casas"`
	Edificios int `json:"edificios"`
}

// Foto es lo que ve un jugador; nunca lleva el orden de los mazos.
type Foto struct {
	Casillas    []casillaFoto  `json:"casillas"`
	Barrios     []string       `json:"barrios"`
	Jugadores   []jugadorFoto  `json:"jugadores"`
	Duenos      map[string]int `json:"duenos"`
	Niveles     map[string]int `json:"niveles"`
	Hipotecadas []int          `json:"hipotecadas"`
	Turno       int            `json:"turno"`
	Fase        string         `json:"fase"`
	OtraTirada  bool           `json:"otra_tirada"`
	Pares       int            `json:"pares_seguidos"`
	UltimaCarta *eventoFoto    `json:"ultima_carta"`
	Pendiente   int            `json:"pendiente"`
	Subasta     *subastaFoto   `json:"subasta"`
	Deudas      []deudaFoto    `json:"deudas"`
	Banco       bancoFoto      `json:"banco"`
	Ganador     int            `json:"ganador"`
	Yo          int            `json:"yo"`
	Acciones    []Posible      `json:"acciones_posibles"`
}

type eventoFoto struct {
	Tipo    reglas.TipoEvento `json:"tipo"`
	Jugador int               `json:"jugador"`
	Casilla int               `json:"casilla"`
	Monto   int               `json:"monto,omitempty"`
	Dados   [2]int            `json:"dados,omitzero"`
	Carta   int               `json:"carta,omitempty"`
	Texto   string            `json:"texto,omitempty"`
	Mazo    string            `json:"mazo,omitempty"`
	A       *int              `json:"a,omitempty"`
	Motivo  string            `json:"motivo,omitempty"`
}

type puestoVista struct {
	Puesto    int    `json:"puesto"`
	Nombre    string `json:"nombre"`
	Personaje string `json:"personaje"`
	Color     string `json:"color"`
	Ficha     string `json:"ficha"`
	Maquina   bool   `json:"maquina"`
	Nivel     string `json:"nivel"`
	Conectado bool   `json:"conectado"`
}

// SalaVista es el `d` del mensaje `sala`; yo es el puesto de quien lo recibe.
type SalaVista struct {
	Codigo    string        `json:"codigo"`
	Anfitrion int           `json:"anfitrion"`
	Yo        int           `json:"yo"`
	Puestos   []puestoVista `json:"puestos"`
	Ventajas  []string      `json:"ventajas"`
	// Habilidades de personaje: todavía no se aplican en esta versión.
	Habilidades bool `json:"habilidades"`
}

func casillasFoto(t *reglas.Tablero) []casillaFoto {
	out := make([]casillaFoto, len(t.Casillas))
	for i, c := range t.Casillas {
		arriendos := []int{}
		if c.Tipo == reglas.TipoCalle {
			arriendos = c.Arriendos[:]
		}
		out[i] = casillaFoto{c.Nombre, c.Tipo.Clave(), int(c.Barrio), c.Precio, c.Casa, c.Hipoteca, arriendos}
	}
	return out
}

func (g *juego) foto(yo int) Foto {
	p := g.p
	f := Foto{
		Casillas: g.casillas, Barrios: p.Tablero.Barrios,
		Duenos: map[string]int{}, Niveles: map[string]int{}, Hipotecadas: []int{}, Deudas: []deudaFoto{},
		Turno: p.Turno, Fase: fases[p.Fase], OtraTirada: p.OtraTirada, Pares: p.ParesSeguidos, UltimaCarta: g.ultimaCarta, Pendiente: -1,
		Banco:   bancoFoto{p.CasasBanco, p.EdificiosBanco},
		Ganador: g.ganador, Yo: yo, Acciones: g.posibles(yo),
	}
	if p.Fase == reglas.FaseComprar {
		f.Pendiente = p.Pendiente
	}
	for j, jug := range p.Jugadores {
		pu := g.jugadores[j]
		f.Jugadores = append(f.Jugadores, jugadorFoto{
			jug.Nombre, pu.numero, pu.maquina, pu.maquina || pu.cliente != nil, pu.personaje, pu.color, pu.ficha,
			jug.Efectivo, jug.Posicion, jug.EnComisaria, jug.IntentosComisaria, len(jug.Fianzas), jug.Quebrado, p.Patrimonio(j),
		})
	}
	for i, pr := range p.Propiedades {
		if pr.Dueno != reglas.Banco {
			f.Duenos[strconv.Itoa(i)] = pr.Dueno
		}
		if pr.Nivel > 0 {
			f.Niveles[strconv.Itoa(i)] = pr.Nivel
		}
		if pr.Hipotecada {
			f.Hipotecadas = append(f.Hipotecadas, i)
		}
	}
	slices.Sort(f.Hipotecadas)
	for _, d := range p.Deudas {
		f.Deudas = append(f.Deudas, deudaFoto{d.Deudor, d.Acreedor, d.Monto})
	}
	f.Subasta = g.subastaFoto()
	return f
}

func (g *juego) subastaFoto() *subastaFoto {
	s := g.p.Subasta
	if s == nil {
		return nil
	}
	retirados := []int{}
	for j := range g.p.Jugadores {
		if g.retirados[j] {
			retirados = append(retirados, j)
		}
	}
	segundos := int(math.Ceil(time.Until(g.limite).Seconds()))
	return &subastaFoto{s.Casilla, s.Oferta, s.Postor, retirados, max(0, segundos)}
}

// eventosFoto arma los eventos para el cliente y recuerda la última carta y el ganador.
func (g *juego) eventosFoto() []eventoFoto {
	p := g.p
	out := make([]eventoFoto, len(p.Eventos))
	for i, e := range p.Eventos {
		out[i] = eventoFoto{Tipo: e.Tipo, Jugador: e.Jugador, Casilla: e.Casilla, Monto: e.Monto, Dados: e.Dados, Carta: e.Carta}
		switch {
		case e.Tipo.LlevaA():
			a := e.A
			out[i].A = &a
		case e.Tipo == reglas.EventoCarta:
			c := p.Tablero.Carta(e.Carta)
			out[i].Texto, out[i].Mazo = c.Texto, mazos[c.Mazo]
			carta := out[i]
			g.ultimaCarta = &carta
		case e.Tipo == reglas.EventoFin:
			out[i].Motivo = motivoFin(p)
			g.ganador = e.Jugador
		}
	}
	return out
}

// motivoFin: con un solo jugador en pie es "ultimo_en_pie"; si siguen varios, se cerró por patrimonio.
func motivoFin(p *reglas.Partida) string {
	activos := 0
	for _, j := range p.Jugadores {
		if !j.Quebrado {
			activos++
		}
	}
	if activos == 1 {
		return "ultimo_en_pie"
	}
	return "patrimonio"
}

func (s *Sala) vista(yo int) SalaVista {
	v := SalaVista{Codigo: s.Codigo, Anfitrion: slices.Index(s.puestos, s.anfitrion), Yo: yo, Ventajas: []string{}}
	mas := maquina.Nivel(-1)
	for i, pu := range s.puestos {
		nivel := ""
		if pu.maquina {
			nivel = claveNivel(pu.nivel)
			mas = max(mas, pu.nivel)
		}
		v.Puestos = append(v.Puestos, puestoVista{i, pu.nombre, pu.personaje, pu.color, pu.ficha, pu.maquina, nivel, true})
	}
	if mas >= 0 {
		v.Ventajas = mas.Ventajas()
	}
	return v
}
