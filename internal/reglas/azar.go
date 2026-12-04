package reglas

import (
	"crypto/rand"
	"math/big"
)

// Azar se inyecta para que las pruebas fijen dados y barajas.
type Azar interface {
	Intn(n int) int
}

type AzarSeguro struct{}

func (AzarSeguro) Intn(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		// Desde Go 1.24 crypto/rand no falla; si pasa, seguir sería tirar dados falsos.
		panic("crypto/rand: " + err.Error())
	}
	return int(v.Int64())
}

// Rescate de suerte del modo Difícil: tras dos tiradas seguidas de 5 o menos, otra baja se repite una vez.
const (
	SumaBaja            = 5
	TiradasBajasRescate = 2
)

type Tirada struct {
	A, B int
}

func TirarDados(a Azar) Tirada {
	return Tirada{A: a.Intn(6) + 1, B: a.Intn(6) + 1}
}

func (t Tirada) Suma() int { return t.A + t.B }

func (t Tirada) Dobles() bool { return t.A == t.B }

func barajar[T any](a Azar, s []T) {
	for i := len(s) - 1; i > 0; i-- {
		j := a.Intn(i + 1)
		s[i], s[j] = s[j], s[i]
	}
}
