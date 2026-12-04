package sala

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Listas cerradas del diseño aprobado (JUEGO 2D/diseno/js/juego.js); el servidor no acepta otras.
var (
	Personajes = []string{"gato", "perro", "senor", "abuela", "paloma", "llama"}
	Fichas     = []string{"torre", "chiva", "bici", "taza", "paraguas", "llave"}
	Colores    = []string{"#e5484d", "#f76b15", "#ffc53d", "#30a46c", "#12a594", "#0090ff", "#3e63dd", "#8e4ec6", "#d6409f", "#8b5a2b"}
)

// Mismo filtro de nombres que inicio.html: el servidor es quien decide.
var (
	reNombre = regexp.MustCompile(`^[\p{L}\p{N} ._-]+$`)
	reEnlace = regexp.MustCompile(`(?i)(https?|www\.|\.com|\.co\b)`)
	espacios = regexp.MustCompile(`\s+`)
	fuertes  = []string{"hijueputa", "hijodeputa", "jueputa", "malparid", "gonorrea", "carechimba", "careverga", "comemierda", "mierda", "kukux", "kuklux",
		"pendej", "maricon", "nigger", "nigga", "faggot", "fuck", "kkk", "hitler", "violador", "pornogra"}
	palabras = []string{"puta", "puto", "putas", "putos", "verga", "vergas", "hp", "hpta", "hijue", "marica", "culo", "culon", "pene", "vagina", "chimba", "mamon",
		"perra", "zorra", "cabron", "idiota", "estupido", "imbecil", "sudaca", "negrata", "nazi", "shit", "bitch", "dick", "pussy", "cunt", "retard",
		"chink", "spic", "sexo", "sex", "porno", "porn", "terrorista", "coca", "perico", "bazuco", "narco", "sicario", "panocha", "teta", "tetas"}
	sinTilde = strings.NewReplacer("á", "a", "à", "a", "ä", "a", "â", "a", "é", "e", "è", "e", "ë", "e", "ê", "e", "í", "i", "ì", "i", "ï", "i", "î", "i",
		"ó", "o", "ò", "o", "ö", "o", "ô", "o", "ú", "u", "ù", "u", "ü", "u", "û", "u", "ñ", "n", "ç", "c")
	leet = strings.NewReplacer("0", "o", "1", "i", "3", "e", "4", "a", "5", "s", "7", "t", "8", "b", "@", "a", "$", "s", "!", "i", "|", "i")
)

// limpiarNombre junta los espacios y quita los de los bordes, como el formulario.
func limpiarNombre(nombre string) string {
	return strings.TrimSpace(espacios.ReplaceAllString(nombre, " "))
}

// nombreValido aplica largo, caracteres, enlaces y groserías; los nombres de máquina llevan paréntesis y no pasan.
// Las groserías se buscan con y sin letras repetidas juntadas, para que "perra" o "kkk" no se escapen.
func nombreValido(nombre string) bool {
	n := utf8.RuneCountInString(nombre)
	if n < 2 || n > 16 || !reNombre.MatchString(nombre) || reEnlace.MatchString(nombre) {
		return false
	}
	return limpio(normalizar(nombre, true)) && limpio(normalizar(nombre, false))
}

func limpio(base string) bool {
	compacto := soloLetras(base)
	for _, w := range fuertes {
		if strings.Contains(compacto, w) {
			return false
		}
	}
	for _, t := range strings.FieldsFunc(base, func(r rune) bool { return r < 'a' || r > 'z' }) {
		if slices.Contains(palabras, t) {
			return false
		}
	}
	return !slices.Contains(palabras, compacto)
}

// mismoNombre compara como el formulario: sin tildes, sin mayúsculas, sin números disfrazados y sin letras repetidas.
func mismoNombre(a, b string) bool {
	return soloLetras(normalizar(a, true)) == soloLetras(normalizar(b, true))
}

func normalizar(s string, juntar bool) string {
	s = leet.Replace(sinTilde.Replace(strings.ToLower(s)))
	var b strings.Builder
	var antes rune = -1
	for _, r := range s {
		if r != antes || !juntar {
			b.WriteRune(r)
		}
		antes = r
	}
	return b.String()
}

func soloLetras(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r
		}
		return -1
	}, s)
}
