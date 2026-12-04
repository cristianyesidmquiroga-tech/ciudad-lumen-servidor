package sala

// Mensaje es el sobre del protocolo (docs/protocolo.md): tipo, número del pedido y datos.
type Mensaje struct {
	T string `json:"t"`
	N int    `json:"n,omitempty"`
	D any    `json:"d"`
}

// Error lleva el código del protocolo y el texto que ve el jugador.
type Error struct {
	Codigo string
	Texto  string
}

func (e *Error) Error() string { return e.Codigo + ": " + e.Texto }

var (
	ErrFormato        = &Error{"formato", "El mensaje no tiene el formato esperado."}
	ErrSalaNoExiste   = &Error{"sala_no_existe", "No hay ninguna sala abierta con ese código."}
	ErrSalaLlena      = &Error{"sala_llena", "La sala ya tiene 6 jugadores."}
	ErrYaEmpezo       = &Error{"ya_empezo", "La partida ya empezó."}
	ErrNombre         = &Error{"nombre_rechazado", "Usa de 2 a 16 letras, números, espacios, punto o guion, sin groserías ni enlaces, y que nadie más en la sala tenga."}
	ErrPersonaje      = &Error{"personaje_ocupado", "Otro jugador ya eligió ese personaje."}
	ErrColor          = &Error{"color_ocupado", "Otro jugador ya eligió ese color."}
	ErrFicha          = &Error{"ficha_ocupada", "Otro jugador ya eligió esa ficha."}
	ErrNoAnfitrion    = &Error{"no_eres_anfitrion", "Solo quien creó la sala puede hacer eso."}
	ErrPuesto         = &Error{"puesto_invalido", "Ese puesto no es una máquina."}
	ErrPocosJugadores = &Error{"pocos_jugadores", "Hacen falta al menos 2 jugadores para empezar."}
	ErrNoEmpezo       = &Error{"accion_invalida", "La partida todavía no empieza."}
	ErrNoEsTuTurno    = &Error{"no_es_tu_turno", "Todavía no es tu turno."}
	ErrSinFondos      = &Error{"sin_fondos", "No te alcanza el efectivo."}
	ErrRetirado       = &Error{"retirado", "Ya te retiraste de esta subasta."}
	ErrServidorLleno  = &Error{"servidor_lleno", "Hay demasiadas salas abiertas; prueba en un rato."}
	ErrInactiva       = &Error{"sala_cerrada", "La sala se cerró porque nadie jugó en 30 minutos."}
)

// Cliente es una conexión de una persona; la sala le escribe sin bloquearse.
type Cliente struct {
	Salida chan Mensaje
	cerrar func()
}

// NuevoCliente recibe cómo cortar la conexión si el cliente no alcanza a leer lo que se le manda.
func NuevoCliente(cerrar func()) *Cliente {
	return &Cliente{Salida: make(chan Mensaje, 256), cerrar: cerrar}
}

func (c *Cliente) Enviar(m Mensaje) {
	select {
	case c.Salida <- m:
	default:
		c.cerrar()
	}
}
