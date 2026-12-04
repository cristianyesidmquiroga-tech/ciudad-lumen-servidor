package sala

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

// DatosAccion es el `d` de un mensaje `accion`; casilla y monto solo cuentan en las acciones que los usan.
type DatosAccion struct {
	Accion  string `json:"accion"`
	Casilla int    `json:"casilla"`
	Monto   int    `json:"monto"`
}

// Posible es una acción que el jugador puede hacer ahora, con lo que necesita para mostrar el botón.
type Posible struct {
	Accion   string         `json:"accion"`
	Casilla  int            `json:"casilla,omitempty"`
	Precio   int            `json:"precio,omitempty"`
	Monto    int            `json:"monto,omitempty"`
	Montos   []int          `json:"montos,omitempty"`
	Casillas map[string]int `json:"casillas,omitempty"`
}

type accion func(p *reglas.Partida, j int, d DatosAccion) error

var acciones = map[string]accion{
	"tirar":          func(p *reglas.Partida, j int, _ DatosAccion) error { return p.Tirar(j) },
	"comprar":        func(p *reglas.Partida, j int, _ DatosAccion) error { return p.Comprar(j) },
	"no_comprar":     func(p *reglas.Partida, j int, _ DatosAccion) error { return p.NoComprar(j) },
	"pujar":          func(p *reglas.Partida, j int, d DatosAccion) error { return p.Pujar(j, d.Monto) },
	"construir":      func(p *reglas.Partida, j int, d DatosAccion) error { return p.Construir(j, d.Casilla) },
	"vender":         func(p *reglas.Partida, j int, d DatosAccion) error { return p.VenderConstruccion(j, d.Casilla) },
	"hipotecar":      func(p *reglas.Partida, j int, d DatosAccion) error { return p.Hipotecar(j, d.Casilla) },
	"deshipotecar":   func(p *reglas.Partida, j int, d DatosAccion) error { return p.Deshipotecar(j, d.Casilla) },
	"pagar_fianza":   func(p *reglas.Partida, j int, _ DatosAccion) error { return p.PagarFianza(j) },
	"usar_carta":     func(p *reglas.Partida, j int, _ DatosAccion) error { return p.UsarCartaFianza(j) },
	"pagar_deuda":    func(p *reglas.Partida, j int, _ DatosAccion) error { return p.PagarDeudas(j) },
	"quebrar":        func(p *reglas.Partida, j int, _ DatosAccion) error { return p.Quebrar(j) },
	"terminar_turno": func(p *reglas.Partida, j int, _ DatosAccion) error { return p.TerminarTurno(j) },
}

var conCasilla = []string{"construir", "vender", "hipotecar", "deshipotecar"}

// azarCero hace que una tirada de prueba no gaste el azar de la partida.
type azarCero struct{}

func (azarCero) Intn(int) int { return 0 }

// prueba corre la acción sobre una copia: lo que el motor acepta ahí es lo que se ofrece.
func prueba(p *reglas.Partida, j int, d DatosAccion) (bool, int) {
	c := p.Copia(azarCero{})
	if acciones[d.Accion](c, j, d) != nil {
		return false, 0
	}
	return true, abs(c.Jugadores[j].Efectivo - p.Jugadores[j].Efectivo)
}

// posibles arma acciones_posibles de j en el orden de la tabla del protocolo.
func (g *juego) posibles(j int) []Posible {
	p := g.p
	out := []Posible{}
	if p.Fase == reglas.FaseTerminada || p.Jugadores[j].Quebrado {
		return out
	}
	simple := func(nombre string, extra func(*Posible)) {
		if ok, _ := prueba(p, j, DatosAccion{Accion: nombre}); ok {
			pos := Posible{Accion: nombre}
			if extra != nil {
				extra(&pos)
			}
			out = append(out, pos)
		}
	}
	simple("tirar", nil)
	simple("comprar", func(pos *Posible) { pos.Casilla, pos.Precio = p.Pendiente, p.Tablero.Casillas[p.Pendiente].Precio })
	simple("no_comprar", nil)
	if montos := g.montosPuja(j); len(montos) > 0 && !g.retirados[j] {
		out = append(out, Posible{Accion: "pujar", Montos: montos})
	}
	if g.puedeRetirarse(j) {
		out = append(out, Posible{Accion: "retirarse"})
	}
	for _, nombre := range conCasilla {
		if casillas := g.casillasPara(j, nombre); len(casillas) > 0 {
			out = append(out, Posible{Accion: nombre, Casillas: casillas})
		}
	}
	simple("pagar_fianza", func(pos *Posible) { pos.Monto = reglas.MultaComisaria })
	simple("usar_carta", nil)
	simple("pagar_deuda", func(pos *Posible) { pos.Monto = p.DeudaDe(j) })
	simple("quebrar", nil)
	simple("terminar_turno", nil)
	return out
}

func (g *juego) montosPuja(j int) []int {
	if g.p.Subasta == nil {
		return nil
	}
	var montos []int
	for _, s := range reglas.SubidasPuja() {
		monto := g.p.Subasta.Oferta + s
		if ok, _ := prueba(g.p, j, DatosAccion{Accion: "pujar", Monto: monto}); ok {
			montos = append(montos, monto)
		}
	}
	return montos
}

// casillasPara solo prueba las casillas de j: las cuatro acciones exigen ser el dueño.
func (g *juego) casillasPara(j int, nombre string) map[string]int {
	out := map[string]int{}
	for i, pr := range g.p.Propiedades {
		if pr.Dueno != j {
			continue
		}
		if ok, monto := prueba(g.p, j, DatosAccion{Accion: nombre, Casilla: i}); ok {
			out[strconv.Itoa(i)] = monto
		}
	}
	return out
}

// traducir pasa el error del motor al código del protocolo, con su texto para el jugador.
func traducir(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, reglas.ErrNoEsSuTurno):
		return ErrNoEsTuTurno
	case errors.Is(err, reglas.ErrSinFondos):
		return ErrSinFondos
	}
	return &Error{"accion_invalida", frase(err.Error())}
}

func frase(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + strings.TrimSuffix(s[n:], ".") + "."
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
