package reglas

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

var ErrTableroInvalido = errors.New("tablero inválido")

type datosTablero struct {
	Nombre           string         `json:"nombre"`
	Barrios          []string       `json:"barrios"`
	ArriendoEstacion []int          `json:"arriendo_estacion"`
	CasasBanco       int            `json:"casas_banco"`
	EdificiosBanco   int            `json:"edificios_banco"`
	Casillas         []datosCasilla `json:"casillas"`
	Cartas           []datosCarta   `json:"cartas"`
}

type datosCasilla struct {
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Barrio    int    `json:"barrio,omitempty"`
	Precio    int    `json:"precio,omitempty"`
	Casa      int    `json:"casa,omitempty"`
	Arriendos []int  `json:"arriendos,omitempty"`
}

type datosCarta struct {
	Mazo    string `json:"mazo"`
	Accion  string `json:"accion"`
	Texto   string `json:"texto"`
	Monto   int    `json:"monto,omitempty"`
	Extra   int    `json:"extra,omitempty"`
	Destino string `json:"destino,omitempty"`
}

var tiposCasilla = map[string]TipoCasilla{
	"salida": TipoSalida, "calle": TipoCalle, "estacion": TipoEstacion,
	"caja_vecinal": TipoCajaVecinal, "sorpresa": TipoSorpresa, "comisaria": TipoComisaria,
	"parque": TipoParque, "a_la_comisaria": TipoALaComisaria,
}

// Clave es el nombre del tipo en el JSON del tablero ("calle", "estacion"...).
func (t TipoCasilla) Clave() string {
	for clave, tipo := range tiposCasilla {
		if tipo == t {
			return clave
		}
	}
	return ""
}

var tiposMazo = map[string]TipoMazo{"sorpresa": MazoSorpresa, "caja_vecinal": MazoCajaVecinal}

var acciones = map[string]Accion{
	"cobrar": AccionCobrar, "pagar": AccionPagar, "avanzar_a": AccionAvanzarA,
	"siguiente_estacion": AccionSiguienteEstacion, "retroceder": AccionRetroceder,
	"comisaria": AccionComisaria, "pagar_a_cada_uno": AccionPagarACadaUno,
	"cobrar_de_cada_uno": AccionCobrarDeCadaUno, "reparaciones": AccionReparaciones,
	"fianza": AccionFianza, "subsidio": AccionSubsidio, "impuesto_lujo": AccionImpuestoLujo,
	"vaca": AccionVaca,
}

// CargarTablero lee el JSON del tablero y rechaza todo lo que el motor no sabe jugar.
func CargarTablero(datos []byte) (*Tablero, error) {
	var d datosTablero
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return nil, invalido("JSON: %v", err)
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return nil, invalido("sobra contenido después del tablero")
	}
	t := &Tablero{
		Nombre:           d.Nombre,
		Barrios:          d.Barrios,
		ArriendoEstacion: d.ArriendoEstacion,
		CasasBanco:       d.CasasBanco,
		EdificiosBanco:   d.EdificiosBanco,
		calles:           make([][]int, len(d.Barrios)),
	}
	if err := t.cargarCasillas(d.Casillas); err != nil {
		return nil, err
	}
	if err := t.cargarCartas(d.Cartas); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Tablero) cargarCasillas(casillas []datosCasilla) error {
	if len(casillas) < 8 || len(casillas)%4 != 0 {
		return invalido("las casillas deben cerrar en cuadrado: al menos 8 y múltiplo de 4, no %d", len(casillas))
	}
	if t.CasasBanco <= 0 || t.EdificiosBanco <= 0 {
		return invalido("el banco necesita casas y edificios")
	}
	conteo := map[TipoCasilla]int{}
	for i, dc := range casillas {
		c, err := t.casilla(i, dc)
		if err != nil {
			return err
		}
		conteo[c.Tipo]++
		if c.Tipo == TipoComisaria {
			t.Comisaria = i
		}
		t.Casillas = append(t.Casillas, c)
	}
	switch {
	case t.Casillas[0].Tipo != TipoSalida || conteo[TipoSalida] != 1:
		return invalido("Salida va una sola vez y en la casilla 0")
	case conteo[TipoComisaria] != 1:
		return invalido("necesita exactamente una Comisaría")
	case conteo[TipoALaComisaria] > 1:
		return invalido("¡A la comisaría! va máximo una vez")
	case len(t.ArriendoEstacion) != conteo[TipoEstacion]+1:
		return invalido("arriendo_estacion necesita %d valores", conteo[TipoEstacion]+1)
	}
	for b, calles := range t.calles {
		if len(calles) == 0 {
			return invalido("el barrio %q no tiene calles", t.Barrios[b])
		}
	}
	return nil
}

func (t *Tablero) casilla(i int, dc datosCasilla) (Casilla, error) {
	tipo, ok := tiposCasilla[dc.Tipo]
	if !ok {
		return Casilla{}, invalido("casilla %d: tipo %q desconocido", i, dc.Tipo)
	}
	if dc.Nombre == "" {
		return Casilla{}, invalido("casilla %d sin nombre", i)
	}
	c := Casilla{Indice: i, Nombre: dc.Nombre, Tipo: tipo, Precio: dc.Precio, Hipoteca: dc.Precio / 2}
	switch tipo {
	case TipoCalle:
		if dc.Barrio < 1 || dc.Barrio > len(t.Barrios) {
			return c, invalido("%s: barrio %d no existe", dc.Nombre, dc.Barrio)
		}
		if dc.Precio <= 0 || dc.Casa <= 0 || len(dc.Arriendos) != NivelEdificio+1 {
			return c, invalido("%s: necesita precio, casa y %d arriendos", dc.Nombre, NivelEdificio+1)
		}
		for n := range dc.Arriendos {
			if dc.Arriendos[n] <= 0 || n > 0 && dc.Arriendos[n] <= dc.Arriendos[n-1] {
				return c, invalido("%s: los arriendos deben subir con cada nivel", dc.Nombre)
			}
		}
		c.Barrio, c.Casa = Barrio(dc.Barrio), dc.Casa
		copy(c.Arriendos[:], dc.Arriendos)
		t.calles[dc.Barrio-1] = append(t.calles[dc.Barrio-1], i)
	case TipoEstacion:
		if dc.Precio <= 0 || dc.Barrio != 0 || dc.Casa != 0 || dc.Arriendos != nil {
			return c, invalido("%s: una estación solo lleva precio", dc.Nombre)
		}
	default:
		if dc.Precio != 0 || dc.Barrio != 0 || dc.Casa != 0 || dc.Arriendos != nil {
			return c, invalido("%s: esa casilla no lleva precio ni barrio", dc.Nombre)
		}
	}
	return c, nil
}

func (t *Tablero) cargarCartas(cartas []datosCarta) error {
	jugables := map[TipoMazo]int{}
	for i, dc := range cartas {
		c, err := t.carta(i+1, dc)
		if err != nil {
			return err
		}
		if c.Accion != AccionFianza {
			jugables[c.Mazo]++
		}
		t.Cartas = append(t.Cartas, c)
	}
	if jugables[MazoSorpresa] == 0 && t.tiene(TipoSorpresa) {
		return invalido("el mazo sorpresa necesita cartas que no sean fianza")
	}
	if jugables[MazoCajaVecinal] == 0 && t.tiene(TipoCajaVecinal) {
		return invalido("el mazo caja_vecinal necesita cartas que no sean fianza")
	}
	return nil
}

func (t *Tablero) carta(id int, dc datosCarta) (Carta, error) {
	mazo, ok := tiposMazo[dc.Mazo]
	if !ok {
		return Carta{}, invalido("carta %d: mazo %q desconocido", id, dc.Mazo)
	}
	accion, ok := acciones[dc.Accion]
	if !ok {
		return Carta{}, invalido("carta %d: acción %q desconocida", id, dc.Accion)
	}
	if dc.Texto == "" {
		return Carta{}, invalido("carta %d sin texto", id)
	}
	c := Carta{ID: id, Mazo: mazo, Accion: accion, Texto: dc.Texto, Monto: dc.Monto, Extra: dc.Extra}
	switch accion {
	case AccionAvanzarA:
		destino, err := t.casillaPorNombre(dc.Destino)
		if err != nil {
			return c, invalido("carta %d: %v", id, err)
		}
		c.Destino = destino
	case AccionSiguienteEstacion:
		if !t.tiene(TipoEstacion) {
			return c, invalido("carta %d: el tablero no tiene estaciones", id)
		}
	case AccionRetroceder:
		if dc.Monto < 1 || dc.Monto >= t.NumCasillas() {
			return c, invalido("carta %d: retrocede entre 1 y %d casillas", id, t.NumCasillas()-1)
		}
	}
	if accion != AccionAvanzarA && dc.Destino != "" {
		return c, invalido("carta %d: solo avanzar_a lleva destino", id)
	}
	if c.Monto < 0 || c.Extra < 0 {
		return c, invalido("carta %d: montos negativos", id)
	}
	return c, nil
}

func (t *Tablero) casillaPorNombre(nombre string) (int, error) {
	encontrada := -1
	for _, c := range t.Casillas {
		if c.Nombre != nombre {
			continue
		}
		if encontrada >= 0 {
			return 0, fmt.Errorf("hay varias casillas %q", nombre)
		}
		encontrada = c.Indice
	}
	if encontrada < 0 {
		return 0, fmt.Errorf("no existe la casilla %q", nombre)
	}
	return encontrada, nil
}

func (t *Tablero) tiene(tipo TipoCasilla) bool {
	for _, c := range t.Casillas {
		if c.Tipo == tipo {
			return true
		}
	}
	return false
}

func invalido(formato string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrTableroInvalido, fmt.Sprintf(formato, args...))
}
