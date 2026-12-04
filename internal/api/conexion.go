package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/sala"
)

const (
	VersionProtocolo = 2
	// VersionMinima sigue aceptando la 1: la versión 2 solo agregó campos y la web en uso manda 1.
	VersionMinima    = 1
	limiteMensaje    = 4096
	plazoEscritura   = 5 * time.Second
	erroresPorMinuto = 10
)

// Tiempos son los plazos y el ritmo de cada conexión; las pruebas los cambian.
type Tiempos struct {
	Hola       time.Duration
	Latido     time.Duration
	PorSegundo float64
	Rafaga     float64
}

func TiemposLocales() Tiempos {
	return Tiempos{Hola: 5 * time.Second, Latido: 20 * time.Second, PorSegundo: 20, Rafaga: 40}
}

var (
	errSinHola       = &sala.Error{Codigo: "sin_hola", Texto: "Primero hay que saludar con la versión del juego."}
	errVersion       = &sala.Error{Codigo: "version_vieja", Texto: "Esta versión del juego ya no sirve; actualízala."}
	errYaTienesSala  = &sala.Error{Codigo: "ya_tienes_sala", Texto: "Ya estás en una sala."}
	errSinSala       = &sala.Error{Codigo: "sin_sala", Texto: "Primero crea una sala o únete a una."}
	errMuchosPedidos = &sala.Error{Codigo: "demasiados_pedidos", Texto: "Vas muy rápido; espera un momento."}
	errCerrar        = errors.New("cerrar la conexión")
)

// sobre es el mensaje del cliente: tipo, número del pedido y datos.
type sobre struct {
	T string          `json:"t"`
	N int             `json:"n"`
	D json.RawMessage `json:"d"`
}

type conexion struct {
	ws      *websocket.Conn
	cliente *sala.Cliente
	reg     *sala.Registro
	sala    *sala.Sala
	saludo  bool
	n       int
	cubeta  cubeta
	errores []time.Time
	tiempos Tiempos
}

func (m *manejador) ws(w http.ResponseWriter, r *http.Request) {
	if m.acceso.ExigirOrigen && r.Header.Get("Origin") == "" {
		http.Error(w, "Falta el origen de la página del juego.", http.StatusForbidden)
		return
	}
	ip := m.ipDe(r)
	if !m.entrar(ip) {
		http.Error(w, "Hay demasiadas conexiones abiertas desde tu red.", http.StatusTooManyRequests)
		return
	}
	defer m.salir(ip)
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: m.acceso.Origenes})
	if err != nil {
		return
	}
	ws.SetReadLimit(limiteMensaje)
	ctx, cancelar := context.WithCancel(context.Background())
	defer cancelar()
	c := &conexion{ws: ws, cliente: sala.NuevoCliente(cancelar), reg: m.reg, cubeta: nuevaCubeta(m.tiempos), tiempos: m.tiempos}
	go c.escribir(ctx, cancelar)
	c.leer(ctx)
	if c.sala != nil {
		c.sala.Salir(c.cliente)
	}
	_ = ws.CloseNow()
}

// leer atiende un mensaje a la vez; el primero debe ser `hola` en menos de 5 s.
func (c *conexion) leer(ctx context.Context) {
	ctxHola, cancelarHola := context.WithTimeout(ctx, c.tiempos.Hola)
	defer cancelarHola()
	for {
		lectura := ctx
		if !c.saludo {
			lectura = ctxHola
		}
		tipo, datos, err := c.ws.Read(lectura)
		if err != nil {
			return
		}
		var s sobre
		err = sala.ErrFormato
		if tipo == websocket.MessageText && json.Unmarshal(datos, &s) == nil {
			err = c.atenderConLimite(s)
		}
		if errors.Is(err, errCerrar) || (err != nil && !c.fallo(s.N, err)) {
			return
		}
	}
}

func (c *conexion) atenderConLimite(s sobre) error {
	if !c.cubeta.permitir(time.Now()) {
		return errMuchosPedidos
	}
	return c.atender(s)
}

// fallo responde el error con el número del pedido; devuelve falso cuando ya van demasiados en un minuto.
func (c *conexion) fallo(n int, err error) bool {
	var e *sala.Error
	if !errors.As(err, &e) {
		e = sala.ErrFormato
	}
	c.cliente.Enviar(sala.Mensaje{T: "error", N: n, D: map[string]string{"codigo": e.Codigo, "texto": e.Texto}})
	ahora := time.Now()
	recientes := c.errores[:0]
	for _, t := range c.errores {
		if ahora.Sub(t) < time.Minute {
			recientes = append(recientes, t)
		}
	}
	c.errores = append(recientes, ahora)
	return len(c.errores) < erroresPorMinuto
}

// escribir es el único que escribe en el socket: lo que manda la sala y el latido.
func (c *conexion) escribir(ctx context.Context, cancelar context.CancelFunc) {
	defer cancelar()
	latido := time.NewTicker(c.tiempos.Latido)
	defer latido.Stop()
	for {
		var m sala.Mensaje
		select {
		case <-ctx.Done():
			return
		case m = <-c.cliente.Salida:
		case <-latido.C:
			m = sala.Mensaje{T: "latido", D: struct{}{}}
		}
		datos, err := json.Marshal(m)
		if err != nil {
			return
		}
		ctxEscritura, cancelarEscritura := context.WithTimeout(ctx, plazoEscritura)
		err = c.ws.Write(ctxEscritura, websocket.MessageText, datos)
		cancelarEscritura()
		if err != nil {
			return
		}
	}
}

// cubeta deja PorSegundo mensajes por segundo con ráfagas de hasta Rafaga.
type cubeta struct {
	fichas     float64
	porSegundo float64
	rafaga     float64
	ultimo     time.Time
}

func nuevaCubeta(t Tiempos) cubeta {
	return cubeta{fichas: t.Rafaga, porSegundo: t.PorSegundo, rafaga: t.Rafaga, ultimo: time.Now()}
}

func (b *cubeta) permitir(ahora time.Time) bool {
	b.fichas = min(b.rafaga, b.fichas+ahora.Sub(b.ultimo).Seconds()*b.porSegundo)
	b.ultimo = ahora
	if b.fichas < 1 {
		return false
	}
	b.fichas--
	return true
}
