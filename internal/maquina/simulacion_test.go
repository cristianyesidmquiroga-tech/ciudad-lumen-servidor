package maquina

import (
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

const (
	semillas      = 200
	turnosPartida = 300
	pasosMaximos  = 200000
)

type azarSemilla struct{ r *rand.Rand }

func (a azarSemilla) Intn(n int) int { return a.r.IntN(n) }

func nuevoAzar(semilla uint64) azarSemilla {
	return azarSemilla{rand.New(rand.NewPCG(semilla, 2026))}
}

// mesaDeMaquinas sienta una máquina por nivel con nombre único y devuelve el nivel de cada jugador ya barajado.
func mesaDeMaquinas(t *testing.T, semilla uint64, niveles ...Nivel) (*reglas.Partida, []Nivel) {
	t.Helper()
	var asientos []reglas.Asiento
	porNombre := map[string]Nivel{}
	for i, n := range niveles {
		a := reglas.Asiento{Nombre: string(rune('A' + i)), Maquina: true}
		asientos = append(asientos, a)
		porNombre[a.Nombre] = n
	}
	p, err := reglas.NuevaPartidaConAsientos(reglas.TableroLumen(), asientos, nuevoAzar(semilla))
	if err != nil {
		t.Fatal(err)
	}
	return p, nivelesDe(p, porNombre)
}

func nivelesDe(p *reglas.Partida, porNombre map[string]Nivel) []Nivel {
	var ns []Nivel
	for _, j := range p.Jugadores {
		ns = append(ns, porNombre[j.Nombre])
	}
	return ns
}

// simular hace de capa de red: deudores primero, luego la subasta (cierra cuando nadie puja) y luego quien tiene el turno.
func simular(t *testing.T, p *reglas.Partida, niveles []Nivel, azar reglas.Azar, turnos int) {
	t.Helper()
	jugados := 0
	for paso := 0; jugados < turnos && p.Fase != reglas.FaseTerminada; paso++ {
		if paso == pasosMaximos {
			t.Fatalf("la partida no avanza: fase %d turno %d deudas %v", p.Fase, p.Turno, p.Deudas)
		}
		if err := pasoDeMesa(p, niveles, azar); err != nil && !errors.Is(err, ErrSinAccion) {
			t.Fatalf("paso %d: error del motor: %v", paso, err)
		}
		for _, e := range p.Eventos {
			if e.Tipo == reglas.EventoTurno {
				jugados++
			}
		}
		p.Eventos = p.Eventos[:0]
	}
}

func pasoDeMesa(p *reglas.Partida, niveles []Nivel, azar reglas.Azar) error {
	for _, d := range p.Deudas {
		return Jugar(p, d.Deudor, niveles[d.Deudor], azar)
	}
	if p.Fase != reglas.FaseSubasta {
		return Jugar(p, p.Turno, niveles[p.Turno], azar)
	}
	n := len(p.Jugadores)
	for k := 1; k <= n; k++ {
		j := (p.Turno + k) % n
		if err := Jugar(p, j, niveles[j], azar); !errors.Is(err, ErrSinAccion) {
			return err
		}
	}
	return p.CerrarSubasta()
}

func TestSimulacion_CuatroMaquinasSinErrores(t *testing.T) {
	for s := range uint64(semillas) {
		niveles := []Nivel{Facil, Normal, Dificil, Nivel(s % 3)}
		p, ns := mesaDeMaquinas(t, s, niveles...)
		simular(t, p, ns, nuevoAzar(s+1000), turnosPartida)
		revisarMesa(t, p)
	}
}

// revisarMesa comprueba que el banco y las propiedades sigan cuadrando al final.
func revisarMesa(t *testing.T, p *reglas.Partida) {
	t.Helper()
	casas, edificios := 0, 0
	for i, pr := range p.Propiedades {
		if pr.Dueno != reglas.Banco && p.Jugadores[pr.Dueno].Quebrado {
			t.Fatalf("casilla %d de un quebrado", i)
		}
		if pr.Nivel == reglas.NivelEdificio {
			edificios++
		} else {
			casas += pr.Nivel
		}
	}
	if p.CasasBanco+casas != p.Tablero.CasasBanco || p.EdificiosBanco+edificios != p.Tablero.EdificiosBanco {
		t.Fatalf("el banco no cuadra: %d+%d casas, %d+%d edificios", p.CasasBanco, casas, p.EdificiosBanco, edificios)
	}
	for _, j := range p.Jugadores {
		if j.Efectivo < 0 {
			t.Fatalf("%s con efectivo negativo", j.Nombre)
		}
	}
}

// ganador es el último en pie o, si siguen varios, el de mayor patrimonio (1.18).
func ganador(p *reglas.Partida) int {
	mejor := -1
	for i, j := range p.Jugadores {
		if j.Quebrado {
			continue
		}
		if mejor < 0 || p.Patrimonio(i) > p.Patrimonio(mejor) {
			mejor = i
		}
	}
	return mejor
}

func victorias(t *testing.T, a, b Nivel) float64 {
	t.Helper()
	gana := 0
	for s := range uint64(semillas) {
		p, ns := mesaDeMaquinas(t, s, a, b)
		simular(t, p, ns, nuevoAzar(s+5000), turnosPartida)
		if ns[ganador(p)] == a {
			gana++
		}
	}
	return float64(gana) * 100 / semillas
}

func TestSimulacion_DificilGanaMasQueFacilYNormal(t *testing.T) {
	contraFacil := victorias(t, Dificil, Facil)
	contraNormal := victorias(t, Dificil, Normal)
	t.Logf("Difícil gana %.1f %% contra Fácil y %.1f %% contra Normal en %d partidas", contraFacil, contraNormal, semillas)
	if contraFacil <= 50 || contraNormal <= 50 {
		t.Fatalf("Difícil debe ganar la mayoría: %.1f %% contra Fácil, %.1f %% contra Normal", contraFacil, contraNormal)
	}
}

func TestSimulacion_DificilTerminaConMasPatrimonioQueFacil(t *testing.T) {
	mas := 0
	for s := range uint64(semillas) {
		p, ns := mesaDeMaquinas(t, s, Dificil, Dificil, Facil, Facil)
		simular(t, p, ns, nuevoAzar(s+9000), turnosPartida)
		suma := map[Nivel]int{}
		for i := range p.Jugadores {
			suma[ns[i]] += p.Patrimonio(i)
		}
		if suma[Dificil] > suma[Facil] {
			mas++
		}
	}
	if mas*2 <= semillas {
		t.Fatalf("Difícil tuvo más patrimonio que Fácil solo en %d de %d semillas", mas, semillas)
	}
	t.Logf("Difícil con más patrimonio que Fácil en %d de %d semillas", mas, semillas)
}
