package reglas

import (
	_ "embed"
	"sync"
)

const (
	NivelEdificio    = 5
	MaxCasasPorCalle = 4
)

type TipoCasilla int

const (
	TipoSalida TipoCasilla = iota
	TipoCalle
	TipoEstacion
	TipoCajaVecinal
	TipoSorpresa
	TipoComisaria
	TipoParque
	TipoALaComisaria
)

// Barrio va de 1 a len(Tablero.Barrios); SinBarrio es para lo que no es calle.
type Barrio int

const SinBarrio Barrio = 0

// Arriendos guarda el cobro por nivel: 0 casas, 1 a 4 casas y edificio.
type Casilla struct {
	Indice    int
	Nombre    string
	Tipo      TipoCasilla
	Barrio    Barrio
	Precio    int
	Arriendos [NivelEdificio + 1]int
	Casa      int
	Hipoteca  int
}

// Tablero sale de CargarTablero y no se modifica después: varias partidas lo comparten.
type Tablero struct {
	Nombre           string
	Casillas         []Casilla
	Barrios          []string
	ArriendoEstacion []int
	CasasBanco       int
	EdificiosBanco   int
	Cartas           []Carta
	Comisaria        int
	calles           [][]int
}

//go:embed tableros/lumen.json
var datosLumen []byte

// TableroLumen es el tablero del reglamento; el archivo embebido se valida en las pruebas.
var TableroLumen = sync.OnceValue(func() *Tablero {
	t, err := CargarTablero(datosLumen)
	if err != nil {
		panic("tablero embebido inválido: " + err.Error())
	}
	return t
})

func (t *Tablero) NumCasillas() int {
	return len(t.Casillas)
}

// Comprable es falso para un índice fuera del tablero: el número puede venir del cliente.
func (t *Tablero) Comprable(casilla int) bool {
	if casilla < 0 || casilla >= len(t.Casillas) {
		return false
	}
	tipo := t.Casillas[casilla].Tipo
	return tipo == TipoCalle || tipo == TipoEstacion
}

func (t *Tablero) CallesDeBarrio(b Barrio) []int {
	if b < 1 || int(b) > len(t.calles) {
		return nil
	}
	return t.calles[b-1]
}

func (t *Tablero) SiguienteEstacion(desde int) int {
	n := t.NumCasillas()
	for paso := 1; paso <= n; paso++ {
		i := (desde + paso) % n
		if t.Casillas[i].Tipo == TipoEstacion {
			return i
		}
	}
	return desde
}

func (t *Tablero) Carta(id int) Carta {
	return t.Cartas[id-1]
}
