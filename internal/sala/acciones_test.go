package sala

import (
	"errors"
	"testing"

	"github.com/cristianyesidmquiroga-tech/ciudad-lumen-servidor/internal/reglas"
)

func TestTraducir_CadaErrorDelMotorTieneCodigo(t *testing.T) {
	vistos := map[string]bool{}
	for _, m := range erroresMotor {
		var e *Error
		if !errors.As(traducir(m.err), &e) || e.Codigo == "accion_invalida" || e.Texto == "" || vistos[e.Codigo] {
			t.Fatalf("%v sin código propio", m.err)
		}
		vistos[e.Codigo] = true
	}
	if traducir(nil) != nil {
		t.Fatal("nil se volvió error")
	}
	esError(t, traducir(errors.New("otro")), &Error{Codigo: "accion_invalida"})
	esError(t, traducir(reglas.ErrTableroInvalido), &Error{Codigo: "accion_invalida"})
}
