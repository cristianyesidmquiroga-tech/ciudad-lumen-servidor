package sala

import (
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/maquina"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

var (
	niveles = map[string]maquina.Nivel{"facil": maquina.Facil, "normal": maquina.Normal, "dificil": maquina.Dificil}
)

type puesto struct {
	nombre    string
	personaje string
	color     string
	ficha     string
	maquina   bool
	nivel     maquina.Nivel
	cliente   *Cliente
	numero    int
}

// Sala vive en su propia goroutine: todo lo que toca puestos o partida pasa por ordenes.
type Sala struct {
	Codigo    string
	reg       *Registro
	op        Opciones
	ordenes   chan func()
	fin       chan struct{}
	cerrada   bool
	ultima    time.Time
	puestos   []*puesto
	anfitrion *puesto
	juego     *juego
}

func nuevaSala(codigo string, r *Registro) *Sala {
	return &Sala{Codigo: codigo, reg: r, op: r.op, ordenes: make(chan func()), fin: make(chan struct{}), ultima: time.Now()}
}

// correr atiende las órdenes y cierra la sala si ninguna persona hace nada durante Inactividad.
func (s *Sala) correr() {
	var revisar <-chan time.Time
	if s.op.Inactividad > 0 {
		t := time.NewTicker(min(time.Minute, s.op.Inactividad/2))
		defer t.Stop()
		revisar = t.C
	}
	for !s.cerrada {
		select {
		case f := <-s.ordenes:
			s.paso(f)
		case <-revisar:
			if time.Since(s.ultima) > s.op.Inactividad {
				s.cerrarInactiva()
			}
		}
	}
	close(s.fin)
}

func (s *Sala) cerrarInactiva() {
	for _, pu := range s.puestos {
		if pu.cliente != nil {
			pu.cliente.Enviar(Mensaje{T: "error", D: map[string]string{"codigo": ErrInactiva.Codigo, "texto": ErrInactiva.Texto}})
			pu.cliente.cerrar()
		}
	}
	s.cerrar()
}

// paso corre una orden; si algo entra en pánico, se cierra solo esta sala y el servidor sigue.
func (s *Sala) paso(f func()) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("una sala falló y se cerró", "sala", s.Codigo, "panico", r)
			s.cerrar()
		}
	}()
	f()
}

// hacer corre f dentro de la sala y espera su resultado; si la sala se cerró sin responder, lo dice.
func (s *Sala) hacer(f func() error) error {
	res := make(chan error, 1)
	select {
	case s.ordenes <- func() { s.ultima = time.Now(); res <- f() }:
	case <-s.fin:
		return ErrSalaNoExiste
	}
	select {
	case err := <-res:
		return err
	case <-s.fin:
		select {
		case err := <-res:
			return err
		default:
			return ErrSalaNoExiste
		}
	}
}

func (s *Sala) despues(d time.Duration, f func()) *time.Timer {
	return time.AfterFunc(d, func() {
		select {
		case s.ordenes <- f:
		case <-s.fin:
		}
	})
}

func (s *Sala) unirse(nombre string, c *Cliente) error {
	nombre = limpiarNombre(nombre)
	return s.hacer(func() error {
		switch {
		case s.juego != nil:
			return ErrYaEmpezo
		case len(s.puestos) >= reglas.MaxJugadores:
			return ErrSalaLlena
		case !nombreValido(nombre) || s.nombreUsado(nombre):
			return ErrNombre
		}
		pu := &puesto{nombre: nombre, cliente: c}
		s.puestos = append(s.puestos, pu)
		if s.anfitrion == nil {
			s.anfitrion = pu
		}
		c.Enviar(Mensaje{T: "bienvenida", D: map[string]any{"puesto": len(s.puestos) - 1, "codigo": s.Codigo}})
		s.avisarSala()
		return nil
	})
}

// Elegir cambia lo que venga: personaje, color o ficha, de las listas cerradas y sin repetir entre personas.
func (s *Sala) Elegir(c *Cliente, personaje, color, ficha string) error {
	color = strings.ToLower(color)
	if !vacioOEn(personaje, Personajes) || !vacioOEn(color, Colores) || !vacioOEn(ficha, Fichas) {
		return ErrFormato
	}
	return s.enEspera(c, false, func(pu *puesto) error {
		switch {
		case personaje != "" && s.usadoPorPersona(pu, func(o *puesto) string { return o.personaje }, personaje):
			return ErrPersonaje
		case color != "" && s.usadoPorPersona(pu, func(o *puesto) string { return o.color }, color):
			return ErrColor
		case ficha != "" && s.usadoPorPersona(pu, func(o *puesto) string { return o.ficha }, ficha):
			return ErrFicha
		}
		pu.personaje = cambiar(pu.personaje, personaje)
		pu.color = cambiar(pu.color, color)
		pu.ficha = cambiar(pu.ficha, ficha)
		return nil
	})
}

func vacioOEn(v string, lista []string) bool {
	return v == "" || slices.Contains(lista, v)
}

func (s *Sala) AgregarMaquina(c *Cliente, nivel string) error {
	n, ok := niveles[nivel]
	if !ok {
		return ErrFormato
	}
	return s.enEspera(c, true, func(*puesto) error {
		if len(s.puestos) >= reglas.MaxJugadores {
			return ErrSalaLlena
		}
		s.puestos = append(s.puestos, &puesto{maquina: true, nivel: n})
		return nil
	})
}

func (s *Sala) QuitarMaquina(c *Cliente, i int) error {
	return s.enEspera(c, true, func(*puesto) error {
		if i < 0 || i >= len(s.puestos) || !s.puestos[i].maquina {
			return ErrPuesto
		}
		s.puestos = slices.Delete(s.puestos, i, i+1)
		return nil
	})
}

func (s *Sala) Empezar(c *Cliente) error {
	return s.hacer(func() error {
		if err := s.revisarEspera(c, true); err != nil {
			return err
		}
		if len(s.puestos) < reglas.MinJugadores {
			return ErrPocosJugadores
		}
		g, err := nuevoJuego(s.op, s.puestos)
		if err != nil {
			return err
		}
		s.juego = g
		s.difundir()
		return nil
	})
}

// Salir en la sala de espera libera el puesto; en partida lo deja a una máquina normal.
func (s *Sala) Salir(c *Cliente) {
	_ = s.hacer(func() error {
		i := s.indice(c)
		if i < 0 {
			return nil
		}
		if s.juego != nil {
			s.puestos[i].cliente = nil
		} else {
			s.quitarPersona(i)
		}
		if !s.hayPersonas() {
			s.cerrar()
			return nil
		}
		if s.juego != nil {
			s.difundir()
		} else {
			s.avisarSala()
		}
		return nil
	})
}

func (s *Sala) quitarPersona(i int) {
	salio := s.puestos[i]
	s.puestos = slices.Delete(s.puestos, i, i+1)
	if s.anfitrion != salio {
		return
	}
	s.anfitrion = nil
	for _, pu := range s.puestos {
		if !pu.maquina {
			s.anfitrion = pu
			return
		}
	}
}

// cerrar saca la sala del registro antes de responder, para que nadie más entre.
func (s *Sala) cerrar() {
	s.cerrada = true
	s.reg.quitar(s.Codigo)
	if s.juego != nil {
		s.juego.parar()
	}
}

// enEspera aplica un cambio de la sala de espera y avisa a todos.
func (s *Sala) enEspera(c *Cliente, soloAnfitrion bool, f func(*puesto) error) error {
	return s.hacer(func() error {
		if err := s.revisarEspera(c, soloAnfitrion); err != nil {
			return err
		}
		if err := f(s.puestos[s.indice(c)]); err != nil {
			return err
		}
		s.avisarSala()
		return nil
	})
}

func (s *Sala) revisarEspera(c *Cliente, soloAnfitrion bool) error {
	i := s.indice(c)
	switch {
	case i < 0:
		return ErrSalaNoExiste
	case s.juego != nil:
		return ErrYaEmpezo
	case soloAnfitrion && s.puestos[i] != s.anfitrion:
		return ErrNoAnfitrion
	}
	return nil
}

func (s *Sala) avisarSala() {
	s.nombrarMaquinas()
	for i, pu := range s.puestos {
		if pu.cliente != nil {
			pu.cliente.Enviar(Mensaje{T: "sala", D: s.vista(i)})
		}
	}
}

// nombrarMaquinas usa el mismo nombre que maquina.Mesa, para encontrar cada puesto en la partida,
// y le da a cada máquina el primer personaje, color y ficha que nadie más tenga.
func (s *Sala) nombrarMaquinas() {
	k := 0
	for _, pu := range s.puestos {
		if !pu.maquina {
			continue
		}
		pu.nombre = maquina.NombreMaquina(k, pu.nivel)
		k++
		pu.personaje = s.libre(pu, func(o *puesto) string { return o.personaje }, Personajes)
		pu.color = s.libre(pu, func(o *puesto) string { return o.color }, Colores)
		pu.ficha = s.libre(pu, func(o *puesto) string { return o.ficha }, Fichas)
	}
}

// libre conserva el valor de la máquina si nadie antes en la sala lo tiene; si no, toma el primero sin dueño.
func (s *Sala) libre(yo *puesto, campo func(*puesto) string, lista []string) string {
	ocupado := func(v string) bool {
		return slices.ContainsFunc(s.puestos, func(o *puesto) bool {
			return o != yo && campo(o) == v && (!o.maquina || slices.Index(s.puestos, o) < slices.Index(s.puestos, yo))
		})
	}
	if actual := campo(yo); actual != "" && !ocupado(actual) {
		return actual
	}
	for _, v := range lista {
		if !ocupado(v) {
			return v
		}
	}
	return ""
}

func (s *Sala) indice(c *Cliente) int {
	return slices.IndexFunc(s.puestos, func(pu *puesto) bool { return pu.cliente == c && c != nil })
}

func (s *Sala) hayPersonas() bool {
	return slices.ContainsFunc(s.puestos, func(pu *puesto) bool { return pu.cliente != nil })
}

func (s *Sala) nombreUsado(nombre string) bool {
	return slices.ContainsFunc(s.puestos, func(pu *puesto) bool { return !pu.maquina && mismoNombre(pu.nombre, nombre) })
}

// usadoPorPersona dice si otra persona ya tiene ese valor; las máquinas ceden el suyo.
func (s *Sala) usadoPorPersona(yo *puesto, campo func(*puesto) string, valor string) bool {
	return slices.ContainsFunc(s.puestos, func(pu *puesto) bool { return pu != yo && !pu.maquina && campo(pu) == valor })
}

func cambiar(actual, nuevo string) string {
	if nuevo == "" {
		return actual
	}
	return nuevo
}

func claveNivel(n maquina.Nivel) string {
	for clave, v := range niveles {
		if v == n {
			return clave
		}
	}
	return ""
}
