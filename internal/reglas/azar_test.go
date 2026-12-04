package reglas

import (
	"slices"
	"testing"
)

func TestAzarSeguro_RangoDeDados(t *testing.T) {
	vistos := map[int]bool{}
	for range 2000 {
		d := TirarDados(AzarSeguro{})
		for _, v := range []int{d.A, d.B} {
			if v < 1 || v > 6 {
				t.Fatalf("dado fuera de rango: %d", v)
			}
			vistos[v] = true
		}
	}
	if len(vistos) != 6 {
		t.Fatalf("en 4000 dados solo salieron %d caras", len(vistos))
	}
}

func TestTirada(t *testing.T) {
	casos := []struct {
		dados  [2]int
		suma   int
		dobles bool
	}{
		{[2]int{3, 4}, 7, false},
		{[2]int{2, 2}, 4, true},
		{[2]int{6, 6}, 12, true},
		{[2]int{1, 6}, 7, false},
	}
	for _, tc := range casos {
		az := &azarFijo{}
		az.dados(tc.dados)
		d := TirarDados(az)
		if d.A != tc.dados[0] || d.B != tc.dados[1] || d.Suma() != tc.suma || d.Dobles() != tc.dobles {
			t.Errorf("tirada %v: %+v suma %d dobles %v", tc.dados, d, d.Suma(), d.Dobles())
		}
	}
}

func TestBarajar_ConservaLosElementos(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6, 7, 8}
	barajar(AzarSeguro{}, s)
	ordenado := slices.Clone(s)
	slices.Sort(ordenado)
	if !slices.Equal(ordenado, []int{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("barajar perdió o repitió elementos: %v", s)
	}
}

func TestBarajar_UsaElAzarInyectado(t *testing.T) {
	s := []string{"a", "b", "c"}
	barajar(&azarFijo{valores: []int{0, 0}}, s)
	if !slices.Equal(s, []string{"b", "c", "a"}) {
		t.Fatalf("orden = %v", s)
	}
}

// azarFijo devuelve los valores en orden y luego ceros.
type azarFijo struct {
	valores []int
}

func (a *azarFijo) Intn(n int) int {
	if len(a.valores) == 0 {
		return 0
	}
	v := a.valores[0]
	a.valores = a.valores[1:]
	if v < 0 || v >= n {
		panic("valor fuera de rango en azarFijo")
	}
	return v
}

func (a *azarFijo) dados(pares ...[2]int) {
	for _, d := range pares {
		a.valores = append(a.valores, d[0]-1, d[1]-1)
	}
}
