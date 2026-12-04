package api

import (
	"encoding/json"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/sala"
)

type datosHola struct {
	Version int `json:"version"`
}

type datosEntrar struct {
	Codigo string `json:"codigo"`
	Nombre string `json:"nombre"`
}

type datosElegir struct {
	Personaje string `json:"personaje"`
	Color     string `json:"color"`
	Ficha     string `json:"ficha"`
}

type datosMaquina struct {
	Nivel  string `json:"nivel"`
	Puesto int    `json:"puesto"`
}

// atender reparte el mensaje según su tipo; la sala recibe siempre la conexión, nunca un puesto del mensaje.
func (c *conexion) atender(s sobre) error {
	c.n = s.N
	if s.T == "hola" {
		return c.hola(s.D)
	}
	if !c.saludo {
		return errSinHola
	}
	switch s.T {
	case "latido":
		return nil
	case "crear_sala", "unirse":
		return c.entrar(s.T, s.D)
	}
	if c.sala == nil {
		if _, conocido := deSala[s.T]; conocido {
			return errSinSala
		}
		return sala.ErrFormato
	}
	f, ok := deSala[s.T]
	if !ok {
		return sala.ErrFormato
	}
	return f(c, s.D)
}

var deSala = map[string]func(c *conexion, d json.RawMessage) error{
	"elegir": func(c *conexion, d json.RawMessage) error {
		var e datosElegir
		if err := leerDatos(d, &e); err != nil {
			return err
		}
		return c.sala.Elegir(c.cliente, e.Personaje, e.Color, e.Ficha)
	},
	"agregar_maquina": func(c *conexion, d json.RawMessage) error {
		var m datosMaquina
		if err := leerDatos(d, &m); err != nil {
			return err
		}
		return c.sala.AgregarMaquina(c.cliente, m.Nivel)
	},
	"quitar_maquina": func(c *conexion, d json.RawMessage) error {
		var m datosMaquina
		if err := leerDatos(d, &m); err != nil {
			return err
		}
		return c.sala.QuitarMaquina(c.cliente, m.Puesto)
	},
	"empezar": func(c *conexion, _ json.RawMessage) error { return c.sala.Empezar(c.cliente) },
	"accion": func(c *conexion, d json.RawMessage) error {
		var a sala.DatosAccion
		if err := leerDatos(d, &a); err != nil {
			return err
		}
		return c.sala.Accion(c.cliente, c.n, a)
	},
}

func (c *conexion) hola(d json.RawMessage) error {
	var h datosHola
	if err := leerDatos(d, &h); err != nil {
		return err
	}
	if h.Version < VersionMinima || h.Version > VersionProtocolo {
		return errVersion
	}
	c.saludo = true
	return nil
}

func (c *conexion) entrar(tipo string, d json.RawMessage) error {
	if c.sala != nil {
		return errYaTienesSala
	}
	var e datosEntrar
	if err := leerDatos(d, &e); err != nil {
		return err
	}
	var s *sala.Sala
	var err error
	if tipo == "crear_sala" {
		s, err = c.reg.Crear(e.Nombre, c.cliente)
	} else {
		s, err = c.reg.Unirse(e.Codigo, e.Nombre, c.cliente)
	}
	if err == nil {
		c.sala = s
	}
	return err
}

// leerDatos acepta `d` vacío como {} y rechaza tipos equivocados.
func leerDatos(d json.RawMessage, v any) error {
	if len(d) == 0 || string(d) == "null" {
		return nil
	}
	if json.Unmarshal(d, v) != nil {
		return sala.ErrFormato
	}
	return nil
}
