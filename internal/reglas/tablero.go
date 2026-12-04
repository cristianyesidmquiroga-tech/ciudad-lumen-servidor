package reglas

const NumCasillas = 36

const (
	CasillaSalida       = 0
	CasillaComisaria    = 9
	CasillaParque       = 18
	CasillaALaComisaria = 27
	NivelEdificio       = 5
	MaxCasasPorCalle    = 4
	CallesPorBarrio     = 3
	NumEstaciones       = 4
	CasasIniciales      = 36
	EdificiosIniciales  = 12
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

type Barrio int

const (
	SinBarrio Barrio = iota
	PuertoViejo
	BarrioJardin
	DistritoArte
	MercadoMayor
	CiudadUniversitaria
	LaRibera
	CentroFinanciero
	LasColinas
)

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

var ArriendoEstacion = [NumEstaciones + 1]int{0, 30, 60, 120, 240}

var Tablero = [NumCasillas]Casilla{
	{Nombre: "Salida", Tipo: TipoSalida},
	calle("Calle del Muelle", PuertoViejo, 100, 60, 8, 40, 120, 260, 330, 400),
	{Nombre: "Caja Vecinal", Tipo: TipoCajaVecinal},
	calle("Callejón de las Redes", PuertoViejo, 100, 60, 8, 40, 120, 260, 330, 400),
	calle("Calle Faro Chico", PuertoViejo, 120, 60, 10, 40, 125, 275, 345, 420),
	estacion("Estación Faro"),
	calle("Calle Guayacán", BarrioJardin, 150, 80, 12, 55, 165, 360, 450, 550),
	calle("Pasaje Orquídea", BarrioJardin, 150, 80, 12, 55, 165, 360, 450, 550),
	calle("Avenida Girasol", BarrioJardin, 170, 80, 14, 55, 170, 370, 465, 570),
	{Nombre: "Comisaría", Tipo: TipoComisaria},
	calle("Calle del Mural", DistritoArte, 200, 110, 16, 75, 225, 490, 615, 750),
	calle("Pasaje del Taller", DistritoArte, 200, 110, 16, 75, 225, 490, 615, 750),
	{Nombre: "Sorpresa", Tipo: TipoSorpresa},
	calle("Avenida Paleta", DistritoArte, 220, 110, 18, 75, 230, 500, 630, 770),
	estacion("Estación Museo"),
	calle("Calle de la Plaza", MercadoMayor, 250, 140, 20, 95, 285, 620, 780, 950),
	calle("Calle de las Frutas", MercadoMayor, 250, 140, 20, 95, 285, 620, 780, 950),
	calle("Avenida del Granero", MercadoMayor, 270, 140, 22, 95, 290, 630, 795, 970),
	{Nombre: "Parque Central", Tipo: TipoParque},
	calle("Calle del Campus", CiudadUniversitaria, 300, 160, 24, 110, 330, 715, 900, 1100),
	{Nombre: "Caja Vecinal", Tipo: TipoCajaVecinal},
	calle("Avenida Biblioteca", CiudadUniversitaria, 300, 160, 24, 110, 330, 715, 900, 1100),
	calle("Calle de los Laboratorios", CiudadUniversitaria, 320, 160, 26, 110, 335, 730, 920, 1120),
	estacion("Estación Puente"),
	calle("Malecón del Río", LaRibera, 350, 180, 28, 125, 375, 810, 1025, 1250),
	calle("Calle Puente Azul", LaRibera, 350, 180, 28, 125, 375, 810, 1025, 1250),
	calle("Paseo de los Sauces", LaRibera, 370, 180, 30, 125, 380, 825, 1040, 1270),
	{Nombre: "¡A la comisaría!", Tipo: TipoALaComisaria},
	calle("Avenida de las Torres", CentroFinanciero, 400, 210, 32, 145, 435, 940, 1190, 1450),
	calle("Calle de la Bolsa", CentroFinanciero, 400, 210, 32, 145, 435, 940, 1190, 1450),
	{Nombre: "Sorpresa", Tipo: TipoSorpresa},
	calle("Plaza Cristal", CentroFinanciero, 420, 210, 34, 145, 440, 955, 1205, 1470),
	estacion("Estación Torres"),
	calle("Mirador Alto", LasColinas, 450, 250, 36, 170, 510, 1105, 1395, 1700),
	calle("Camino del Bosque", LasColinas, 450, 250, 36, 170, 510, 1105, 1395, 1700),
	calle("Cumbre Lumen", LasColinas, 500, 250, 40, 175, 525, 1140, 1435, 1750),
}

func init() {
	for i := range Tablero {
		Tablero[i].Indice = i
	}
}

func Comprable(casilla int) bool {
	t := Tablero[casilla].Tipo
	return t == TipoCalle || t == TipoEstacion
}

func CallesDeBarrio(b Barrio) []int {
	var calles []int
	for _, c := range Tablero {
		if c.Tipo == TipoCalle && c.Barrio == b {
			calles = append(calles, c.Indice)
		}
	}
	return calles
}

func SiguienteEstacion(desde int) int {
	for paso := 1; paso <= NumCasillas; paso++ {
		i := (desde + paso) % NumCasillas
		if Tablero[i].Tipo == TipoEstacion {
			return i
		}
	}
	return desde
}

func calle(nombre string, b Barrio, precio, casa int, arriendos ...int) Casilla {
	c := Casilla{Nombre: nombre, Tipo: TipoCalle, Barrio: b, Precio: precio, Casa: casa, Hipoteca: precio / 2}
	copy(c.Arriendos[:], arriendos)
	return c
}

func estacion(nombre string) Casilla {
	return Casilla{Nombre: nombre, Tipo: TipoEstacion, Precio: 250, Hipoteca: 125}
}
