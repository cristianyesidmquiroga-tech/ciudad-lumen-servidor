package reglas

import (
	"errors"
	"strings"
	"testing"
)

func TestCargarTablero_Lumen(t *testing.T) {
	tab, err := CargarTablero(datosLumen)
	if err != nil {
		t.Fatal(err)
	}
	if tab.Nombre != "Ciudad Lumen" || tab.NumCasillas() != 36 || len(tab.Cartas) != 32 {
		t.Fatalf("%s: %d casillas y %d cartas", tab.Nombre, tab.NumCasillas(), len(tab.Cartas))
	}
	destinos := map[int]string{3: "Calle de las Frutas", 4: "Cumbre Lumen", 5: "Salida", 15: "Parque Central", 26: "Salida"}
	for id, nombre := range destinos {
		if got := tab.Casillas[tab.Carta(id).Destino].Nombre; got != nombre {
			t.Errorf("carta %d lleva a %q; quería %q", id, got, nombre)
		}
	}
}

func TestCargarTablero_Invalidos(t *testing.T) {
	calle := func(d *datosTablero) *datosCasilla { return &d.Casillas[3] }
	casos := []struct {
		nombre   string
		dañar    func(d *datosTablero)
		formato  string
		contiene string
	}{
		{"sin casillas", func(d *datosTablero) { d.Casillas = nil }, "", "cerrar en cuadrado"},
		{"no cierra en cuadrado", func(d *datosTablero) { d.Casillas = append(d.Casillas, datosCasilla{Nombre: "Extra", Tipo: "parque"}) }, "", "cerrar en cuadrado"},
		{"Salida fuera de la casilla 0", func(d *datosTablero) { d.Casillas[0], d.Casillas[2] = d.Casillas[2], d.Casillas[0] }, "", "Salida va una sola vez"},
		{"dos Salidas", func(d *datosTablero) { d.Casillas[2] = datosCasilla{Nombre: "Otra", Tipo: "salida"} }, "", "Salida va una sola vez"},
		{"sin Comisaría", func(d *datosTablero) { d.Casillas[5] = datosCasilla{Nombre: "Nada", Tipo: "parque"} }, "", "exactamente una Comisaría"},
		{"dos A la comisaría", func(d *datosTablero) { d.Casillas[10] = datosCasilla{Nombre: "Otra", Tipo: "a_la_comisaria"} }, "", "máximo una vez"},
		{"servicio sin reglas", func(d *datosTablero) { d.Casillas[2] = datosCasilla{Nombre: "Acueducto", Tipo: "servicio"} }, "", "desconocido"},
		{"casilla sin nombre", func(d *datosTablero) { d.Casillas[2].Nombre = "" }, "", "sin nombre"},
		{"barrio cero", func(d *datosTablero) { calle(d).Barrio = 0 }, "", "no existe"},
		{"barrio que no existe", func(d *datosTablero) { calle(d).Barrio = len(d.Barrios) + 1 }, "", "no existe"},
		{"calle sin precio", func(d *datosTablero) { calle(d).Precio = 0 }, "", "necesita precio"},
		{"calle sin casa", func(d *datosTablero) { calle(d).Casa = 0 }, "", "necesita precio"},
		{"cinco arriendos", func(d *datosTablero) { calle(d).Arriendos = calle(d).Arriendos[:5] }, "", "necesita precio"},
		{"arriendo que baja", func(d *datosTablero) { calle(d).Arriendos[2] = 1 }, "", "deben subir"},
		{"estación con barrio", func(d *datosTablero) { d.Casillas[2].Barrio = 1 }, "", "solo lleva precio"},
		{"sorpresa con precio", func(d *datosTablero) { d.Casillas[1].Precio = 100 }, "", "no lleva precio"},
		{"barrio sin calles", func(d *datosTablero) { d.Barrios = append(d.Barrios, "Vacío") }, "", "no tiene calles"},
		{"arriendos de estación de más", func(d *datosTablero) { d.ArriendoEstacion = append(d.ArriendoEstacion, 999) }, "", "arriendo_estacion"},
		{"banco sin casas", func(d *datosTablero) { d.CasasBanco = 0 }, "", "el banco"},
		{"banco sin edificios", func(d *datosTablero) { d.EdificiosBanco = 0 }, "", "el banco"},
		{"mazo desconocido", func(d *datosTablero) { d.Cartas[0].Mazo = "suerte" }, "", "mazo \"suerte\""},
		{"acción desconocida", func(d *datosTablero) { d.Cartas[0].Accion = "subasta" }, "", "acción"},
		{"carta sin texto", func(d *datosTablero) { d.Cartas[0].Texto = "" }, "", "sin texto"},
		{"destino que no existe", func(d *datosTablero) { d.Cartas[2].Destino = "Calle Falsa" }, "", "no existe la casilla"},
		{"destino repetido", func(d *datosTablero) { d.Casillas[2].Nombre = d.Cartas[2].Destino }, "", "varias casillas"},
		{"destino en carta que no mueve", func(d *datosTablero) { d.Cartas[0].Destino = "salida" }, "", "solo avanzar_a"},
		{"retrocede cero", func(d *datosTablero) { d.Cartas[4].Monto = 0 }, "", "retrocede entre"},
		{"retrocede una vuelta", func(d *datosTablero) { d.Cartas[4].Monto = len(d.Casillas) }, "", "retrocede entre"},
		{"monto negativo", func(d *datosTablero) { d.Cartas[0].Monto = -50 }, "", "negativos"},
		{"mazo solo con fianzas", func(d *datosTablero) { d.Cartas = soloFianzas(d.Cartas) }, "", "que no sean fianza"},
		{"siguiente estación sin estaciones", func(d *datosTablero) { quitarEstaciones(d) }, "", "no tiene estaciones"},
		{"campo desconocido", nil, `{"nombre": "x", "casillas_extra": 1}`, "unknown field"},
		{"contenido sobrante", nil, `{"nombre": "x"} {}`, "sobra"},
		{"no es JSON", nil, `tablero`, "JSON"},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			var err error
			if tc.dañar == nil {
				_, err = CargarTablero([]byte(tc.formato))
			} else {
				d := datosSinteticos(20)
				tc.dañar(&d)
				_, err = cargarDatos(t, d)
			}
			if !errors.Is(err, ErrTableroInvalido) || !strings.Contains(err.Error(), tc.contiene) {
				t.Fatalf("error = %v; quería ErrTableroInvalido con %q", err, tc.contiene)
			}
		})
	}
}

func soloFianzas(cartas []datosCarta) []datosCarta {
	var quedan []datosCarta
	for _, c := range cartas {
		if c.Mazo != "sorpresa" || c.Accion == "fianza" {
			quedan = append(quedan, c)
		}
	}
	return quedan
}

// quitarEstaciones cambia cada estación por un parque y deja la tabla de estaciones en cero.
func quitarEstaciones(d *datosTablero) {
	for i, c := range d.Casillas {
		if c.Tipo == "estacion" {
			d.Casillas[i] = datosCasilla{Nombre: c.Nombre, Tipo: "parque"}
		}
	}
	d.ArriendoEstacion = []int{0}
}
