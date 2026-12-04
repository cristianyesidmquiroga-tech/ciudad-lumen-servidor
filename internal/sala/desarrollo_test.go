package sala

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// primeraTirada empieza una partida de dos con la semilla y devuelve los dados de la primera tirada y el registro.
func primeraTirada(t *testing.T, semilla uint64) ([2]int, string) {
	t.Helper()
	op := opcionesPrueba(1)
	op.Azar = AzarConSemilla(semilla)
	var registro bytes.Buffer
	op.Registro = &registro
	s, turno, _ := partidaDeDos(t, op)
	ok(t, s.Accion(turno.Cliente, 1, DatosAccion{Accion: "tirar"}))
	ev := turno.esperar(t, "eventos", nil).D.(map[string]any)["eventos"].([]eventoFoto)
	return ev[0].Dados, enSala(s, func() string { return registro.String() })
}

func TestDesarrollo_SemillaRepiteYRegistroAnota(t *testing.T) {
	a, registro := primeraTirada(t, 42)
	b, _ := primeraTirada(t, 42)
	if a != b {
		t.Fatalf("la misma semilla dio %v y %v", a, b)
	}
	lineas := strings.Split(strings.TrimSpace(registro), "\n")
	var primera struct {
		Sala   string
		Evento eventoFoto
	}
	if err := json.Unmarshal([]byte(lineas[0]), &primera); err != nil || primera.Sala == "" || primera.Evento.Tipo != "dados" {
		t.Fatalf("registro %q: %v", registro, err)
	}
}
