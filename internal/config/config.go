package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// OrigenesLocales son las páginas servidas desde este PC, en cualquier puerto.
var OrigenesLocales = []string{"localhost", "localhost:*", "127.0.0.1", "127.0.0.1:*"}

// Config sale del entorno; sin variables queda el juego en local.
type Config struct {
	Direccion      string
	Origenes       []string
	ExigirOrigen   bool
	ProxyConfiable bool
	// Solo en desarrollo: semilla fija de dados y mazos, y archivo donde se anota cada evento.
	Semilla         *uint64
	RegistroEventos string
}

var errConfig = errors.New("configuración inválida")

// Cargar recibe cómo leer cada variable (os.Getenv en el servidor) y falla si un valor no sirve.
func Cargar(leer func(string) string) (Config, error) {
	c := Config{Direccion: "127.0.0.1:8080", Origenes: OrigenesLocales}
	if d := strings.TrimSpace(leer("DIRECCION")); d != "" {
		c.Direccion = d
	}
	if _, _, err := net.SplitHostPort(c.Direccion); err != nil {
		return c, fmt.Errorf("%w: DIRECCION %q: %v", errConfig, c.Direccion, err)
	}
	if o := strings.TrimSpace(leer("ORIGENES")); o != "" {
		hosts, err := origenes(o)
		if err != nil {
			return c, err
		}
		c.Origenes, c.ExigirOrigen = hosts, true
	}
	switch p := strings.TrimSpace(leer("PROXY_CONFIABLE")); p {
	case "", "false":
	case "true":
		c.ProxyConfiable = true
	default:
		return c, fmt.Errorf("%w: PROXY_CONFIABLE debe ser true o false, no %q", errConfig, p)
	}
	return c, desarrollo(&c, leer)
}

// desarrollo lee SEMILLA_DESARROLLO y REGISTRO_EVENTOS y los rechaza si el servidor escucha fuera de este PC.
func desarrollo(c *Config, leer func(string) string) error {
	semilla := strings.TrimSpace(leer("SEMILLA_DESARROLLO"))
	c.RegistroEventos = strings.TrimSpace(leer("REGISTRO_EVENTOS"))
	if semilla == "" && c.RegistroEventos == "" {
		return nil
	}
	host, _, _ := net.SplitHostPort(c.Direccion)
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fmt.Errorf("%w: SEMILLA_DESARROLLO y REGISTRO_EVENTOS solo valen con DIRECCION en 127.0.0.1", errConfig)
	}
	if semilla != "" {
		n, err := strconv.ParseUint(semilla, 10, 64)
		if err != nil {
			return fmt.Errorf("%w: SEMILLA_DESARROLLO %q no es un número", errConfig, semilla)
		}
		c.Semilla = &n
	}
	return nil
}

// origenes acepta "https://juego.dominio" o "juego.dominio" y deja solo el host, que es lo que compara el WebSocket.
func origenes(lista string) ([]string, error) {
	var hosts []string
	for _, o := range strings.Split(lista, ",") {
		o = strings.TrimSpace(o)
		if o == "" {
			continue
		}
		host := o
		if strings.Contains(o, "://") {
			u, err := url.Parse(o)
			if err != nil || u.Host == "" || (u.Path != "" && u.Path != "/") {
				return nil, fmt.Errorf("%w: origen %q", errConfig, o)
			}
			host = u.Host
		}
		if strings.ContainsAny(host, "/ ") {
			return nil, fmt.Errorf("%w: origen %q", errConfig, o)
		}
		hosts = append(hosts, strings.ToLower(host))
	}
	if len(hosts) == 0 {
		return nil, fmt.Errorf("%w: ORIGENES sin ningún origen", errConfig)
	}
	return hosts, nil
}
