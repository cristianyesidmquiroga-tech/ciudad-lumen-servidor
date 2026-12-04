package api

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/config"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/sala"
)

type azarSemilla struct{ r *rand.Rand }

func (a azarSemilla) Intn(n int) int { return a.r.IntN(n) }

var accesoPrueba = Acceso{Origenes: config.OrigenesLocales, ConexionesPorIP: 12}

func servidor(t *testing.T, tiempos Tiempos) (*httptest.Server, *sala.Registro) {
	t.Helper()
	return servidorCon(t, tiempos, accesoPrueba, 0)
}

func servidorCon(t *testing.T, tiempos Tiempos, a Acceso, maxSalas int) (*httptest.Server, *sala.Registro) {
	t.Helper()
	az := azarSemilla{rand.New(rand.NewPCG(11, 2026))}
	reg := sala.NuevoRegistro(sala.Opciones{TiempoSubasta: time.Hour, Azar: az, AzarMaquina: az, Tablero: reglas.TableroLumen(), MaxSalas: maxSalas})
	srv := httptest.NewServer(Router(reg, tiempos, a))
	t.Cleanup(srv.Close)
	return srv, reg
}

// recibido es un mensaje del servidor con los datos sin leer todavía.
type recibido struct {
	T string          `json:"t"`
	N int             `json:"n"`
	D json.RawMessage `json:"d"`
}

type cliente struct {
	t  *testing.T
	ws *websocket.Conn
	n  int
}

func conectar(t *testing.T, srv *httptest.Server, origen string) (*cliente, error) {
	t.Helper()
	op := &websocket.DialOptions{HTTPHeader: http.Header{}}
	if origen != "" {
		op.HTTPHeader.Set("Origin", origen)
	}
	ws, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", op)
	if err != nil {
		return nil, err
	}
	t.Cleanup(func() { _ = ws.CloseNow() })
	return &cliente{t: t, ws: ws}, nil
}

func conectado(t *testing.T, srv *httptest.Server) *cliente {
	t.Helper()
	c, err := conectar(t, srv, "")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// saludado ya mandó hola.
func saludado(t *testing.T, srv *httptest.Server) *cliente {
	c := conectado(t, srv)
	c.mandar("hola", map[string]int{"version": VersionProtocolo})
	return c
}

func (c *cliente) mandar(tipo string, d any) int {
	c.t.Helper()
	c.n++
	datos, _ := json.Marshal(map[string]any{"t": tipo, "n": c.n, "d": d})
	c.crudo(datos)
	return c.n
}

func (c *cliente) crudo(datos []byte) {
	c.t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if err := c.ws.Write(ctx, websocket.MessageText, datos); err != nil {
		c.t.Fatal(err)
	}
}

func (c *cliente) leer() (recibido, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	_, datos, err := c.ws.Read(ctx)
	var r recibido
	if err == nil {
		err = json.Unmarshal(datos, &r)
	}
	return r, err
}

func (c *cliente) esperar(tipo string, cumple func(recibido) bool) recibido {
	c.t.Helper()
	for {
		r, err := c.leer()
		if err != nil {
			c.t.Fatalf("esperando %q: %v", tipo, err)
		}
		if r.T == tipo && (cumple == nil || cumple(r)) {
			return r
		}
	}
}

// error espera el error del pedido n y devuelve su código.
func (c *cliente) error(n int) string {
	c.t.Helper()
	r := c.esperar("error", func(r recibido) bool { return r.N == n })
	var e struct{ Codigo, Texto string }
	_ = json.Unmarshal(r.D, &e)
	if e.Texto == "" {
		c.t.Fatal("error sin texto para el jugador")
	}
	return e.Codigo
}

// cerrada espera a que el servidor corte la conexión.
func (c *cliente) cerrada() bool {
	for {
		if _, err := c.leer(); err != nil {
			return !strings.Contains(err.Error(), "deadline")
		}
	}
}

func decodificar[T any](t *testing.T, r recibido) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.D, &v); err != nil {
		t.Fatal(err)
	}
	return v
}
