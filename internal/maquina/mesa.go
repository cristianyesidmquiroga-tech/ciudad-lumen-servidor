package maquina

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

var ErrMesa = errors.New("una mesa con máquinas lleva de 1 a 5 personas con nombres distintos, al menos una máquina y 6 jugadores como máximo")

// CondicionesDificil son las desventajas que acepta cada persona al elegir máquinas difíciles.
var CondicionesDificil = reglas.Condiciones{EfectivoInicial: 1500, PagoSalida: 150, Impuesto: 10, Rescate: true}

// Ventajas es el texto que ve la persona al elegir el nivel, antes de empezar.
func (n Nivel) Ventajas() []string {
	switch n {
	case Facil:
		return []string{"Compra al azar y casi no construye."}
	case Normal:
		return []string{"Compra si le queda reserva, construye en barrios completos y puja hasta el precio de la calle."}
	}
	c := CondicionesDificil
	return []string{
		"Calcula dónde se cae más, guarda reserva, completa barrios y bloquea los tuyos.",
		fmt.Sprintf("Empiezas con %s; las máquinas con %s.", Lumenes(c.EfectivoInicial), Lumenes(reglas.EfectivoInicial)),
		fmt.Sprintf("Salida te paga %s en vez de %s, menos el predial.", Lumenes(c.PagoSalida), Lumenes(reglas.PagoSalida)),
		fmt.Sprintf("El banco se queda con el %d %% de lo que ganas en Salida y en arriendos.", c.Impuesto),
		"Las máquinas juegan juntas contra ti: no se suben la oferta entre ellas y construyen donde vas a caer.",
		"Rescate de suerte: después de dos tiradas seguidas de 5 o menos, otra tirada baja se repite una vez.",
	}
}

// Lumenes escribe un monto como en el juego: "L 1.500".
func Lumenes(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return "L " + s
}

// NombreMaquina es el nombre de la máquina i (desde 0) de una mesa.
func NombreMaquina(i int, n Nivel) string {
	return fmt.Sprintf("Máquina %d (%s)", i+1, n)
}

// Mesa arma los asientos de personas y máquinas; con alguna máquina difícil, las personas juegan con CondicionesDificil.
// Devuelve el nivel de cada máquina por nombre, porque el motor baraja el orden de los asientos.
func Mesa(personas []string, maquinas []Nivel) ([]reglas.Asiento, map[string]Nivel, error) {
	total := len(personas) + len(maquinas)
	if len(personas) < 1 || len(personas) > 5 || len(maquinas) < 1 || total > reglas.MaxJugadores {
		return nil, nil, ErrMesa
	}
	var condiciones reglas.Condiciones
	for _, n := range maquinas {
		if n == Dificil {
			condiciones = CondicionesDificil
		}
	}
	vistos := map[string]bool{}
	for _, nombre := range personas {
		if nombre == "" || vistos[nombre] {
			return nil, nil, ErrMesa
		}
		vistos[nombre] = true
	}
	var asientos []reglas.Asiento
	for _, nombre := range personas {
		asientos = append(asientos, reglas.Asiento{Nombre: nombre, Condiciones: condiciones})
	}
	niveles := map[string]Nivel{}
	for i, n := range maquinas {
		nombre := NombreMaquina(i, n)
		if vistos[nombre] {
			return nil, nil, ErrMesa
		}
		niveles[nombre] = n
		asientos = append(asientos, reglas.Asiento{Nombre: nombre, Maquina: true})
	}
	return asientos, niveles, nil
}
