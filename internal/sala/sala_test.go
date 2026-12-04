package sala

import (
	"strings"
	"testing"
	"time"
)

func TestSala_CrearDaBienvenidaYSala(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	b := ana.esperar(t, "bienvenida", nil).D.(map[string]any)
	if b["puesto"] != 0 || b["codigo"] != s.Codigo || len(s.Codigo) != largoCodigo {
		t.Fatalf("bienvenida %v", b)
	}
	v := ana.ultimaSala(t)
	if v.Anfitrion != 0 || v.Yo != 0 || len(v.Puestos) != 1 || v.Puestos[0].Nombre != "Ana" || len(v.Ventajas) != 0 {
		t.Fatalf("sala %+v", v)
	}
	if r.Abiertas() != 1 {
		t.Fatal("la sala no quedó registrada")
	}
}

func TestSala_Unirse(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	leo := nuevaPersona()
	_, err := r.Unirse("zzzzzz", "Leo", leo.Cliente)
	esError(t, err, ErrSalaNoExiste)
	_, err = r.Unirse(s.Codigo, "ana", leo.Cliente)
	esError(t, err, ErrNombre)
	for _, malo := range []string{"", "L", "Máquina 1 (Fácil)", "Leo\u202e", "Leo\x00", "Leo :)", "www.leo.co", "Hp", "p3rr4", "Hijueputa123", "un nombre de más de dieciséis"} {
		_, err = r.Unirse(s.Codigo, malo, leo.Cliente)
		esError(t, err, ErrNombre)
	}
	if _, err = r.Unirse(" "+strings.ToLower(s.Codigo)+" ", "Leo", leo.Cliente); err != nil {
		t.Fatal(err)
	}
	if v := leo.ultimaSala(t); v.Yo != 1 || v.Anfitrion != 0 || len(v.Puestos) != 2 {
		t.Fatalf("sala de Leo %+v", v)
	}
	ana.vaciar()
}

func TestSala_ElegirPersonajeColorFicha(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	leo := nuevaPersona()
	_, err := r.Unirse(s.Codigo, "Leo", leo.Cliente)
	ok(t, err)
	ok(t, s.Elegir(ana.Cliente, "gato", "#30A46C", "torre"))
	esError(t, s.Elegir(leo.Cliente, "gato", "", ""), ErrPersonaje)
	esError(t, s.Elegir(leo.Cliente, "", "#30a46c", ""), ErrColor)
	esError(t, s.Elegir(leo.Cliente, "", "", "torre"), ErrFicha)
	ok(t, s.Elegir(ana.Cliente, "", "", "chiva"))
	ok(t, s.Elegir(leo.Cliente, "perro", "#e5484d", "torre"))
	for _, malo := range [][3]string{{"Gato", "", ""}, {"dragon", "", ""}, {"", "rojo", ""}, {"", "#000000", ""}, {"", "", "farol"}} {
		esError(t, s.Elegir(ana.Cliente, malo[0], malo[1], malo[2]), ErrFormato)
	}
	v := enSala(s, func() SalaVista { return s.vista(0) })
	if pu := v.Puestos[0]; pu.Personaje != "gato" || pu.Color != "#30a46c" || pu.Ficha != "chiva" || v.Habilidades {
		t.Fatalf("puesto %+v", pu)
	}
}

func TestSala_NombresComoElFormulario(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, _ := crearSala(t, r, "  Ana   María ")
	v := enSala(s, func() SalaVista { return s.vista(0) })
	if v.Puestos[0].Nombre != "Ana María" {
		t.Fatalf("nombre %q", v.Puestos[0].Nombre)
	}
	for _, repetido := range []string{"ana maria", "AnA MaRíA", "4na Maria"} {
		_, err := r.Unirse(s.Codigo, repetido, nuevaPersona().Cliente)
		esError(t, err, ErrNombre)
	}
	_, err := r.Unirse(s.Codigo, "Jose_2", nuevaPersona().Cliente)
	ok(t, err)
}

func TestSala_MaquinasTomanLoQueQuedaLibre(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	ok(t, s.AgregarMaquina(ana.Cliente, "facil"))
	ok(t, s.AgregarMaquina(ana.Cliente, "normal"))
	v := enSala(s, func() SalaVista { s.nombrarMaquinas(); return s.vista(0) })
	m1, m2 := v.Puestos[1], v.Puestos[2]
	if m1.Personaje != "gato" || m1.Ficha != "torre" || m1.Color != Colores[0] || m2.Personaje != "perro" || m2.Ficha != "chiva" {
		t.Fatalf("máquinas %+v %+v", m1, m2)
	}
	ok(t, s.Elegir(ana.Cliente, "gato", Colores[0], "chiva"))
	v = enSala(s, func() SalaVista { return s.vista(0) })
	m1, m2 = v.Puestos[1], v.Puestos[2]
	if m1.Personaje == "gato" || m1.Color == Colores[0] || m2.Ficha == "chiva" || m1.Personaje == m2.Personaje || m1.Ficha == m2.Ficha {
		t.Fatalf("las máquinas no cedieron: %+v %+v", m1, m2)
	}
}

func TestSala_MaquinasSoloElAnfitrion(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	leo := nuevaPersona()
	_, err := r.Unirse(s.Codigo, "Leo", leo.Cliente)
	ok(t, err)
	esError(t, s.AgregarMaquina(leo.Cliente, "facil"), ErrNoAnfitrion)
	esError(t, s.AgregarMaquina(ana.Cliente, "imposible"), ErrFormato)
	ok(t, s.AgregarMaquina(ana.Cliente, "facil"))
	ok(t, s.AgregarMaquina(ana.Cliente, "dificil"))
	esError(t, s.QuitarMaquina(ana.Cliente, 1), ErrPuesto)
	esError(t, s.QuitarMaquina(ana.Cliente, 9), ErrPuesto)
	esError(t, s.QuitarMaquina(leo.Cliente, 2), ErrNoAnfitrion)
	v := enSala(s, func() SalaVista { s.nombrarMaquinas(); return s.vista(0) })
	if v.Puestos[3].Nombre != "Máquina 2 (Difícil)" || v.Puestos[3].Nivel != "dificil" || len(v.Ventajas) < 2 {
		t.Fatalf("sala %+v", v)
	}
	ok(t, s.QuitarMaquina(ana.Cliente, 2))
	v = enSala(s, func() SalaVista { s.nombrarMaquinas(); return s.vista(0) })
	if len(v.Puestos) != 3 || v.Puestos[2].Nombre != "Máquina 1 (Difícil)" {
		t.Fatalf("después de quitar %+v", v.Puestos)
	}
}

func TestSala_LlenaConSeis(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	for range 5 {
		ok(t, s.AgregarMaquina(ana.Cliente, "normal"))
	}
	esError(t, s.AgregarMaquina(ana.Cliente, "normal"), ErrSalaLlena)
	_, err := r.Unirse(s.Codigo, "Leo", nuevaPersona().Cliente)
	esError(t, err, ErrSalaLlena)
}

func TestSala_EmpezarYaNoDejaEntrar(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	esError(t, s.Empezar(ana.Cliente), ErrPocosJugadores)
	leo := nuevaPersona()
	_, err := r.Unirse(s.Codigo, "Leo", leo.Cliente)
	ok(t, err)
	esError(t, s.Empezar(leo.Cliente), ErrNoAnfitrion)
	ok(t, s.Empezar(ana.Cliente))
	f := ana.esperar(t, "foto", nil).D.(Foto)
	if len(f.Jugadores) != 2 || f.Fase != "tirar" || f.Jugadores[f.Yo].Nombre != "Ana" || f.Jugadores[f.Yo].Puesto != 0 {
		t.Fatalf("foto %+v", f)
	}
	_, err = r.Unirse(s.Codigo, "Caro", nuevaPersona().Cliente)
	esError(t, err, ErrYaEmpezo)
	esError(t, s.AgregarMaquina(ana.Cliente, "facil"), ErrYaEmpezo)
	esError(t, s.Elegir(ana.Cliente, "perro", "", ""), ErrYaEmpezo)
}

func TestSala_AnfitrionPasaYLaSalaSeCierra(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	ok(t, s.AgregarMaquina(ana.Cliente, "facil"))
	leo := nuevaPersona()
	_, err := r.Unirse(s.Codigo, "Leo", leo.Cliente)
	ok(t, err)
	leo.vaciar()
	s.Salir(ana.Cliente)
	if v := leo.ultimaSala(t); v.Anfitrion != 1 || v.Yo != 1 || len(v.Puestos) != 2 {
		t.Fatalf("sala %+v", v)
	}
	ok(t, s.AgregarMaquina(leo.Cliente, "normal"))
	s.Salir(leo.Cliente)
	if r.Abiertas() != 0 {
		t.Fatal("la sala sin personas sigue abierta")
	}
	esError(t, s.AgregarMaquina(leo.Cliente, "normal"), ErrSalaNoExiste)
}

func TestSala_CodigosDistintosYDelAlfabeto(t *testing.T) {
	vistos := map[string]bool{}
	for range 200 {
		c := nuevoCodigo()
		for _, l := range c {
			if !strings.ContainsRune(letrasCodigo, l) {
				t.Fatalf("letra %q fuera del alfabeto", l)
			}
		}
		vistos[c] = true
	}
	if len(vistos) < 199 {
		t.Fatal("códigos repetidos")
	}
}

func TestSala_PanicoCierraSoloEsaSala(t *testing.T) {
	r := NuevoRegistro(opcionesPrueba(1))
	s, ana := crearSala(t, r, "Ana")
	otra, _ := crearSala(t, r, "Leo")
	esError(t, s.hacer(func() error { panic("prueba") }), ErrSalaNoExiste)
	if r.Abiertas() != 1 {
		t.Fatal("el pánico no cerró la sala o cerró otras")
	}
	esError(t, s.AgregarMaquina(ana.Cliente, "facil"), ErrSalaNoExiste)
	ok(t, otra.hacer(func() error { return nil }))
}

func TestSala_InactivaSeCierra(t *testing.T) {
	op := opcionesPrueba(1)
	op.Inactividad = 40 * time.Millisecond
	r := NuevoRegistro(op)
	_, ana := crearSala(t, r, "Ana")
	m := ana.esperar(t, "error", nil)
	if m.D.(map[string]string)["codigo"] != "sala_cerrada" {
		t.Fatalf("mensaje %+v", m)
	}
	for range 100 {
		if r.Abiertas() == 0 && ana.cortada.Load() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("la sala inactiva sigue abierta")
}
