package reglas

import (
	"slices"
	"testing"
)

func TestLumen_Casillas(t *testing.T) {
	lumen := TableroLumen()
	nombres := []string{
		"Salida", "Calle del Muelle", "Caja Vecinal", "Callejón de las Redes", "Calle Faro Chico",
		"Estación Faro", "Calle Guayacán", "Pasaje Orquídea", "Avenida Girasol", "Comisaría",
		"Calle del Mural", "Pasaje del Taller", "Sorpresa", "Avenida Paleta", "Estación Museo",
		"Calle de la Plaza", "Calle de las Frutas", "Avenida del Granero", "Parque Central",
		"Calle del Campus", "Caja Vecinal", "Avenida Biblioteca", "Calle de los Laboratorios",
		"Estación Puente", "Malecón del Río", "Calle Puente Azul", "Paseo de los Sauces",
		"¡A la comisaría!", "Avenida de las Torres", "Calle de la Bolsa", "Sorpresa", "Plaza Cristal",
		"Estación Torres", "Mirador Alto", "Camino del Bosque", "Cumbre Lumen",
	}
	if len(nombres) != lumen.NumCasillas() {
		t.Fatalf("la prueba lista %d casillas", len(nombres))
	}
	for i, n := range nombres {
		if c := lumen.Casillas[i]; c.Nombre != n || c.Indice != i {
			t.Errorf("casilla %d = %q (índice %d); quería %q", i, c.Nombre, c.Indice, n)
		}
	}
}

func TestLumen_Conteos(t *testing.T) {
	lumen := TableroLumen()
	conteo := map[TipoCasilla]int{}
	for _, c := range lumen.Casillas {
		conteo[c.Tipo]++
	}
	esperado := map[TipoCasilla]int{
		TipoSalida: 1, TipoCalle: 24, TipoEstacion: 4, TipoCajaVecinal: 2,
		TipoSorpresa: 2, TipoComisaria: 1, TipoParque: 1, TipoALaComisaria: 1,
	}
	for tipo, n := range esperado {
		if conteo[tipo] != n {
			t.Errorf("tipo %d: %d casillas; quería %d", tipo, conteo[tipo], n)
		}
	}
	if len(lumen.Barrios) != 8 {
		t.Errorf("hay %d barrios", len(lumen.Barrios))
	}
	for b := puertoViejo; b <= lasColinas; b++ {
		if n := len(callesLumen(b)); n != 3 {
			t.Errorf("barrio %d tiene %d calles", b, n)
		}
	}
}

func TestLumen_Esquinas(t *testing.T) {
	lumen := TableroLumen()
	casos := map[int]TipoCasilla{0: TipoSalida, 9: TipoComisaria, 18: TipoParque, 27: TipoALaComisaria}
	for i, tipo := range casos {
		if lumen.Casillas[i].Tipo != tipo {
			t.Errorf("casilla %d es tipo %d; quería %d", i, lumen.Casillas[i].Tipo, tipo)
		}
	}
	if lumen.Comisaria != 9 || lumen.CasasBanco != 36 || lumen.EdificiosBanco != 12 {
		t.Fatalf("comisaría %d banco %d casas y %d edificios", lumen.Comisaria, lumen.CasasBanco, lumen.EdificiosBanco)
	}
}

func TestLumen_ValorTotalDeCallesYEstaciones(t *testing.T) {
	total := 0
	for _, c := range TableroLumen().Casillas {
		total += c.Precio
	}
	if total != 7790 {
		t.Fatalf("total = %d; el reglamento dice L 7.790", total)
	}
}

// La curva del reglamento: con edificio se cobra lo que vale la calle construida.
func TestLumen_CurvaDeArriendos(t *testing.T) {
	for _, c := range TableroLumen().Casillas {
		if c.Tipo != TipoCalle {
			continue
		}
		if c.Arriendos[NivelEdificio] != c.Precio+5*c.Casa {
			t.Errorf("%s: edificio %d; quería precio + 5 casas = %d", c.Nombre, c.Arriendos[NivelEdificio], c.Precio+5*c.Casa)
		}
		if c.Hipoteca*2 != c.Precio {
			t.Errorf("%s: hipoteca %d no es la mitad de %d", c.Nombre, c.Hipoteca, c.Precio)
		}
		for n := 1; n <= NivelEdificio; n++ {
			if c.Arriendos[n] <= c.Arriendos[n-1] {
				t.Errorf("%s: el arriendo no sube del nivel %d al %d", c.Nombre, n-1, n)
			}
		}
	}
}

func TestLumen_FilasDeLaTabla(t *testing.T) {
	casos := []struct {
		casilla   int
		precio    int
		arriendos [6]int
		casa      int
		hipoteca  int
	}{
		{1, 100, [6]int{8, 40, 120, 260, 330, 400}, 60, 50},
		{4, 120, [6]int{10, 40, 125, 275, 345, 420}, 60, 60},
		{8, 170, [6]int{14, 55, 170, 370, 465, 570}, 80, 85},
		{13, 220, [6]int{18, 75, 230, 500, 630, 770}, 110, 110},
		{17, 270, [6]int{22, 95, 290, 630, 795, 970}, 140, 135},
		{22, 320, [6]int{26, 110, 335, 730, 920, 1120}, 160, 160},
		{26, 370, [6]int{30, 125, 380, 825, 1040, 1270}, 180, 185},
		{31, 420, [6]int{34, 145, 440, 955, 1205, 1470}, 210, 210},
		{35, 500, [6]int{40, 175, 525, 1140, 1435, 1750}, 250, 250},
	}
	for _, tc := range casos {
		c := TableroLumen().Casillas[tc.casilla]
		t.Run(c.Nombre, func(t *testing.T) {
			if c.Precio != tc.precio || c.Arriendos != tc.arriendos || c.Casa != tc.casa || c.Hipoteca != tc.hipoteca {
				t.Fatalf("fila = %d %v %d %d; quería %d %v %d %d",
					c.Precio, c.Arriendos, c.Casa, c.Hipoteca, tc.precio, tc.arriendos, tc.casa, tc.hipoteca)
			}
		})
	}
}

func TestLumen_Estaciones(t *testing.T) {
	lumen := TableroLumen()
	for _, i := range []int{5, 14, 23, 32} {
		c := lumen.Casillas[i]
		if c.Tipo != TipoEstacion || c.Precio != 250 || c.Hipoteca != 125 {
			t.Errorf("%s: tipo %d precio %d hipoteca %d", c.Nombre, c.Tipo, c.Precio, c.Hipoteca)
		}
	}
	if !slices.Equal(lumen.ArriendoEstacion, []int{0, 30, 60, 120, 240}) {
		t.Fatalf("arriendos de estación = %v", lumen.ArriendoEstacion)
	}
}

func TestLumen_SiguienteEstacion(t *testing.T) {
	casos := map[int]int{0: 5, 5: 14, 12: 14, 30: 32, 32: 5, 35: 5}
	for desde, quiere := range casos {
		if got := TableroLumen().SiguienteEstacion(desde); got != quiere {
			t.Errorf("SiguienteEstacion(%d) = %d; quería %d", desde, got, quiere)
		}
	}
}

func TestLumen_Comprable(t *testing.T) {
	casos := map[int]bool{0: false, 1: true, 2: false, 5: true, 9: false, 12: false, 18: false, 27: false, 35: true}
	for i, quiere := range casos {
		if TableroLumen().Comprable(i) != quiere {
			t.Errorf("Comprable(%d) = %v", i, !quiere)
		}
	}
}
