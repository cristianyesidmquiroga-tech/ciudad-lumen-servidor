package reglas

import "testing"

func eventoDe(t *testing.T, p *Partida, tipo TipoEvento) Evento {
	t.Helper()
	for _, e := range p.Eventos {
		if e.Tipo == tipo {
			return e
		}
	}
	t.Fatalf("no hubo evento %s en %v", tipo, tipos(p.Eventos))
	return Evento{}
}

func TestEventos_ArriendoYPagoDicenAQuien(t *testing.T) {
	p, az := partidaConPersona(t)
	calle := callesLumen(puertoViejo)[0]
	dar(p, 0, calle)
	p.Turno = 1
	p.Jugadores[1].Posicion = calle - 3
	az.dados([2]int{1, 2})
	if err := p.Tirar(1); err != nil {
		t.Fatal(err)
	}
	if e := eventoDe(t, p, EventoArriendo); e.A != 0 || !e.Tipo.LlevaA() {
		t.Fatalf("arriendo %+v", e)
	}
	if e := eventoDe(t, p, EventoPago); e.A != 0 {
		t.Fatalf("pago %+v", e)
	}
}

func TestEventos_DeudaYQuiebraDicenAQuien(t *testing.T) {
	p, _ := partidaConPersona(t)
	p.Jugadores[1].Efectivo = 0
	p.saldar(Deuda{Deudor: 1, Acreedor: Banco, Monto: 500})
	if e := eventoDe(t, p, EventoDeuda); e.A != Banco {
		t.Fatalf("deuda %+v", e)
	}
	p.Eventos = nil
	if err := p.Quebrar(1); err != nil {
		t.Fatal(err)
	}
	if e := eventoDe(t, p, EventoQuiebra); e.A != Banco {
		t.Fatalf("quiebra %+v", e)
	}
	if e := eventoDe(t, p, EventoFin); e.Jugador != 0 || EventoFin.LlevaA() {
		t.Fatalf("fin %+v", e)
	}
}

func TestTerminarPorPatrimonio(t *testing.T) {
	p, _ := partidaConPersona(t)
	dar(p, 0, callesLumen(lasColinas)...)
	p.Subasta = &Subasta{Casilla: 1, Postor: Banco}
	if err := p.TerminarPorPatrimonio(); err != nil {
		t.Fatal(err)
	}
	e := eventoDe(t, p, EventoFin)
	if p.Fase != FaseTerminada || p.Subasta != nil || e.Jugador != 0 || e.Monto != p.Patrimonio(0) {
		t.Fatalf("fin %+v fase %d", e, p.Fase)
	}
	esperarError(t, p.TerminarPorPatrimonio(), ErrPartidaTerminada)
}

func TestTipoCasilla_Clave(t *testing.T) {
	for clave, tipo := range tiposCasilla {
		if tipo.Clave() != clave {
			t.Fatalf("%d da %q; quería %q", tipo, tipo.Clave(), clave)
		}
	}
	if TipoCasilla(99).Clave() != "" {
		t.Fatal("un tipo desconocido tiene clave")
	}
}
