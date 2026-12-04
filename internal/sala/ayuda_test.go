package sala

import (
	"errors"
	"math/rand/v2"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

type azarSemilla struct{ r *rand.Rand }

func (a azarSemilla) Intn(n int) int { return a.r.IntN(n) }

func opcionesPrueba(semilla uint64) Opciones {
	az := azarSemilla{rand.New(rand.NewPCG(semilla, 2026))}
	return Opciones{PausaMaquina: 0, TiempoSubasta: time.Hour, Azar: az, AzarMaquina: az, Tablero: reglas.TableroLumen()}
}

// persona es un cliente falso que guarda lo que le manda la sala.
type persona struct {
	*Cliente
	cortada atomic.Bool
}

func nuevaPersona() *persona {
	p := &persona{}
	p.Cliente = NuevoCliente(func() { p.cortada.Store(true) })
	return p
}

// esperar lee hasta un mensaje del tipo pedido y que cumpla la condición.
func (p *persona) esperar(t *testing.T, tipo string, cumple func(Mensaje) bool) Mensaje {
	t.Helper()
	limite := time.After(10 * time.Second)
	for {
		select {
		case m := <-p.Salida:
			if m.T == tipo && (cumple == nil || cumple(m)) {
				return m
			}
		case <-limite:
			t.Fatalf("no llegó %q", tipo)
		}
	}
}

func (p *persona) ultimaSala(t *testing.T) SalaVista {
	t.Helper()
	return p.esperar(t, "sala", nil).D.(SalaVista)
}

func (p *persona) vaciar() {
	for {
		select {
		case <-p.Salida:
		default:
			return
		}
	}
}

func crearSala(t *testing.T, r *Registro, nombre string) (*Sala, *persona) {
	t.Helper()
	p := nuevaPersona()
	s, err := r.Crear(nombre, p.Cliente)
	if err != nil {
		t.Fatal(err)
	}
	return s, p
}

func esError(t *testing.T, got error, want *Error) {
	t.Helper()
	var e *Error
	if !errors.As(got, &e) || e.Codigo != want.Codigo {
		t.Fatalf("error = %v; quería %s", got, want.Codigo)
	}
}

func ok(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// enSala lee el estado de la sala desde su goroutine, sin carreras.
func enSala[T any](s *Sala, f func() T) T {
	var v T
	_ = s.hacer(func() error { v = f(); return nil })
	return v
}
