package reglas

import (
	"slices"
	"testing"
)

func TestCopia_NoTocaLaPartida(t *testing.T) {
	p, az := partidaConPersona(t)
	calle := callesLumen(puertoViejo)[0]
	dar(p, 0, calle)
	p.Jugadores[0].Fianzas = []TipoMazo{MazoSorpresa}
	p.Deudas = []Deuda{{Deudor: 1, Acreedor: 0, Monto: 10}}
	p.Subasta = &Subasta{Casilla: calle, Postor: Banco}
	mazo := slices.Clone(p.Sorpresa.Cartas)

	c := p.Copia(az)
	c.Jugadores[0].Efectivo = 1
	c.Jugadores[0].Fianzas[0] = MazoCajaVecinal
	c.Propiedades[calle].Nivel = 3
	c.Deudas[0].Monto = 99
	c.Subasta.Oferta = 500
	c.Sorpresa.Cartas[0] = -1
	c.evento(Evento{Tipo: EventoFin})

	switch {
	case p.Jugadores[0].Efectivo == 1, p.Jugadores[0].Fianzas[0] != MazoSorpresa:
		t.Fatal("la copia cambió al jugador")
	case p.Propiedades[calle].Nivel != 0, p.Deudas[0].Monto != 10, p.Subasta.Oferta != 0:
		t.Fatal("la copia cambió la mesa")
	case !slices.Equal(p.Sorpresa.Cartas, mazo), len(p.Eventos) != 0:
		t.Fatal("la copia cambió el mazo o los eventos")
	}
}

func TestSubidasPuja_NoSeCambianDesdeAfuera(t *testing.T) {
	s := SubidasPuja()
	s[0] = 1
	if SubidasPuja()[0] != 10 {
		t.Fatal("se cambiaron las subidas del reglamento")
	}
}
