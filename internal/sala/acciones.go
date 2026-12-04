package sala

import (
	"errors"
	"strconv"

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

// erroresMotor da a cada error del motor su código del protocolo y un texto para el jugador.
var erroresMotor = []struct {
	err error
	e   *Error
}{
	{reglas.ErrNoEsSuTurno, ErrNoEsTuTurno},
	{reglas.ErrSinFondos, ErrSinFondos},
	{reglas.ErrPartidaTerminada, &Error{"partida_terminada", "La partida ya terminó."}},
	{reglas.ErrFaseInvalida, &Error{"fase_invalida", "Eso no se puede hacer en este momento del turno."}},
	{reglas.ErrDeudaPendiente, &Error{"deuda_pendiente", "Primero hay que pagar las deudas de la mesa."}},
	{reglas.ErrNoEsCalle, &Error{"no_es_calle", "Solo se construye en calles."}},
	{reglas.ErrNoEsDueno, &Error{"no_es_tuya", "Esa casilla no es tuya."}},
	{reglas.ErrBarrioIncompleto, &Error{"barrio_incompleto", "Para construir necesitas todas las calles del barrio."}},
	{reglas.ErrBarrioHipotecado, &Error{"barrio_hipotecado", "Hay una calle del barrio hipotecada; deshipotécala primero."}},
	{reglas.ErrConstruccionTope, &Error{"tope_construccion", "Esa calle ya tiene edificio."}},
	{reglas.ErrConstruirDisparejo, &Error{"construccion_dispareja", "Primero construye en las otras calles del barrio, para que queden parejas."}},
	{reglas.ErrSinCasasBanco, &Error{"banco_sin_casas", "El banco no tiene casas disponibles."}},
	{reglas.ErrSinEdificiosBanco, &Error{"banco_sin_edificios", "El banco no tiene edificios disponibles."}},
	{reglas.ErrSinConstruccion, &Error{"sin_construccion", "Esa calle no tiene casas ni edificio para vender."}},
	{reglas.ErrVentaDispareja, &Error{"venta_dispareja", "Primero vende en las otras calles del barrio, para que queden parejas."}},
	{reglas.ErrNoHipotecable, &Error{"no_hipotecable", "Esa casilla no se puede hipotecar."}},
	{reglas.ErrYaHipotecada, &Error{"ya_hipotecada", "Esa casilla ya está hipotecada."}},
	{reglas.ErrNoHipotecada, &Error{"no_hipotecada", "Esa casilla no está hipotecada."}},
	{reglas.ErrBarrioConstruido, &Error{"barrio_construido", "Primero vende las casas y edificios del barrio."}},
	{reglas.ErrSinDeudas, &Error{"sin_deudas", "No tienes deudas."}},
	{reglas.ErrSinSubasta, &Error{"sin_subasta", "No hay una subasta abierta."}},
	{reglas.ErrNoPuedePujar, &Error{"no_puede_pujar", "No puedes pujar en esta subasta."}},
	{reglas.ErrPujaInvalida, &Error{"puja_invalida", "La puja sube de a L 10, L 50 o L 100 sobre la mejor oferta."}},
	{reglas.ErrYaVaGanando, &Error{"ya_vas_ganando", "Ya tienes la mejor oferta."}},
	{reglas.ErrNoEstaEnComisaria, &Error{"no_esta_en_comisaria", "No estás en la Comisaría."}},
	{reglas.ErrSinCartaFianza, &Error{"sin_carta_fianza", "No tienes carta de fianza."}},
}

// traducir pasa el error del motor a su código; uno sin código (no debería haber) queda como accion_invalida.
func traducir(err error) error {
	if err == nil {
		return nil
	}
	for _, m := range erroresMotor {
		if errors.Is(err, m.err) {
			return m.e
		}
	}
	return &Error{"accion_invalida", "Eso no se puede hacer ahora."}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
