package config

import (
	"slices"
	"testing"
)

func entorno(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestCargar_PorDefectoEsLocal(t *testing.T) {
	c, err := Cargar(entorno(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Direccion != "127.0.0.1:8080" || !slices.Equal(c.Origenes, OrigenesLocales) || c.ProxyConfiable || c.ExigirOrigen {
		t.Fatalf("%+v", c)
	}
}

func TestCargar_Produccion(t *testing.T) {
	c, err := Cargar(entorno(map[string]string{
		"DIRECCION":       "0.0.0.0:8080",
		"ORIGENES":        "https://Juego.Dominio.co, otro.dominio.co:8443 ,",
		"PROXY_CONFIABLE": "true",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Direccion != "0.0.0.0:8080" || !slices.Equal(c.Origenes, []string{"juego.dominio.co", "otro.dominio.co:8443"}) || !c.ProxyConfiable || !c.ExigirOrigen {
		t.Fatalf("%+v", c)
	}
}

func TestCargar_DesarrolloSoloEnEstePC(t *testing.T) {
	c, err := Cargar(entorno(map[string]string{"SEMILLA_DESARROLLO": "42", "REGISTRO_EVENTOS": "eventos.jsonl"}))
	if err != nil || c.Semilla == nil || *c.Semilla != 42 || c.RegistroEventos != "eventos.jsonl" {
		t.Fatalf("%+v %v", c, err)
	}
	for _, vars := range []map[string]string{
		{"DIRECCION": "0.0.0.0:8080", "SEMILLA_DESARROLLO": "42"},
		{"DIRECCION": "0.0.0.0:8080", "REGISTRO_EVENTOS": "e.jsonl"},
		{"SEMILLA_DESARROLLO": "cuarenta"},
	} {
		if _, err := Cargar(entorno(vars)); err == nil {
			t.Fatalf("aceptó %v", vars)
		}
	}
}

func TestCargar_ValoresQueNoSirven(t *testing.T) {
	for _, vars := range []map[string]string{
		{"DIRECCION": "8080"},
		{"ORIGENES": ","},
		{"ORIGENES": "https://juego.co/ruta"},
		{"ORIGENES": "https://"},
		{"ORIGENES": "juego.co/x"},
		{"PROXY_CONFIABLE": "si"},
	} {
		if _, err := Cargar(entorno(vars)); err == nil {
			t.Fatalf("aceptó %v", vars)
		}
	}
}
