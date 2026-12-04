package sala

import (
	"crypto/rand"
	"strings"
	"sync"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

const (
	letrasCodigo = "ABCDEFGHJKMNPQRSTUVWXYZ2346789"
	largoCodigo  = 6
)

// Opciones son los tiempos y el azar de las salas; las pruebas los acortan y fijan la semilla.
type Opciones struct {
	PausaMaquina  time.Duration
	TiempoSubasta time.Duration
	Azar          reglas.Azar
	AzarMaquina   reglas.Azar
	Tablero       *reglas.Tablero
	MaxSalas      int
	Inactividad   time.Duration
}

// OpcionesLocales son las del juego real: dados con crypto/rand y una pausa para ver a las máquinas.
func OpcionesLocales() Opciones {
	return Opciones{
		PausaMaquina:  800 * time.Millisecond,
		TiempoSubasta: reglas.SegundosSubasta * time.Second,
		Azar:          reglas.AzarSeguro{},
		AzarMaquina:   reglas.AzarSeguro{},
		Tablero:       reglas.TableroLumen(),
		MaxSalas:      200,
		Inactividad:   30 * time.Minute,
	}
}

// Registro guarda las salas abiertas en memoria por código.
type Registro struct {
	mu    sync.Mutex
	salas map[string]*Sala
	op    Opciones
}

func NuevoRegistro(op Opciones) *Registro {
	return &Registro{salas: map[string]*Sala{}, op: op}
}

// Crear abre una sala con c como anfitrión en el puesto 0.
func (r *Registro) Crear(nombre string, c *Cliente) (*Sala, error) {
	if !nombreValido(limpiarNombre(nombre)) {
		return nil, ErrNombre
	}
	r.mu.Lock()
	if r.op.MaxSalas > 0 && len(r.salas) >= r.op.MaxSalas {
		r.mu.Unlock()
		return nil, ErrServidorLleno
	}
	codigo := nuevoCodigo()
	for r.salas[codigo] != nil {
		codigo = nuevoCodigo()
	}
	s := nuevaSala(codigo, r)
	r.salas[codigo] = s
	r.mu.Unlock()
	go s.correr()
	return s, s.unirse(nombre, c)
}

func (r *Registro) Unirse(codigo, nombre string, c *Cliente) (*Sala, error) {
	r.mu.Lock()
	s := r.salas[strings.ToUpper(strings.TrimSpace(codigo))]
	r.mu.Unlock()
	if s == nil {
		return nil, ErrSalaNoExiste
	}
	return s, s.unirse(nombre, c)
}

// Abiertas cuenta las salas vivas.
func (r *Registro) Abiertas() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.salas)
}

func (r *Registro) quitar(codigo string) {
	r.mu.Lock()
	delete(r.salas, codigo)
	r.mu.Unlock()
}

// nuevoCodigo descarta los bytes que darían más peso a unas letras que a otras.
func nuevoCodigo() string {
	var b strings.Builder
	tope := byte(256 / len(letrasCodigo) * len(letrasCodigo))
	buf := make([]byte, 1)
	for b.Len() < largoCodigo {
		_, _ = rand.Read(buf)
		if buf[0] < tope {
			b.WriteByte(letrasCodigo[int(buf[0])%len(letrasCodigo)])
		}
	}
	return b.String()
}
