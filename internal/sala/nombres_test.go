package sala

import "testing"

func TestNombres_Filtro(t *testing.T) {
	for _, malo := range []string{"perra", "P3RR4", "kkk", "Nigger", "faggot", "puuuuta", "hijue puta", "Kukuxklan", "verga", "La Verga", "Ana.com", "A", "Máquina 1 (Fácil)"} {
		if nombreValido(malo) {
			t.Errorf("aceptó %q", malo)
		}
	}
	for _, bueno := range []string{"Ana", "José Luis", "Perrito", "Ana_2", "Leo-K", "Pera", "Matías", "Vergara", "Ño", "Sofi_23"} {
		if !nombreValido(bueno) {
			t.Errorf("rechazó %q", bueno)
		}
	}
}
