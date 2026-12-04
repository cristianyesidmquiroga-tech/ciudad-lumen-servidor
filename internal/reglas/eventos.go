package reglas

type TipoEvento string

const (
	EventoDados           TipoEvento = "dados"
	EventoMovimiento      TipoEvento = "movimiento"
	EventoSalida          TipoEvento = "salida"
	EventoCompra          TipoEvento = "compra"
	EventoSinCompra       TipoEvento = "sin_compra"
	EventoSubasta         TipoEvento = "subasta"
	EventoPuja            TipoEvento = "puja"
	EventoSubastaGanada   TipoEvento = "subasta_ganada"
	EventoSubastaDesierta TipoEvento = "subasta_desierta"
	EventoArriendo        TipoEvento = "arriendo"
	EventoCarta           TipoEvento = "carta"
	EventoComisaria       TipoEvento = "comisaria"
	EventoLibre           TipoEvento = "libre"
	EventoConstruccion    TipoEvento = "construccion"
	EventoPago            TipoEvento = "pago"
	EventoCobro           TipoEvento = "cobro"
	EventoDeuda           TipoEvento = "deuda"
	EventoVenta           TipoEvento = "venta"
	EventoHipoteca        TipoEvento = "hipoteca"
	EventoDeshipoteca     TipoEvento = "deshipoteca"
	EventoQuiebra         TipoEvento = "quiebra"
	EventoFin             TipoEvento = "fin"
	EventoTurno           TipoEvento = "turno"
)

// Evento es lo que la vista reproduce en orden; el estado ya quedó aplicado.
type Evento struct {
	Tipo    TipoEvento `json:"tipo"`
	Jugador int        `json:"jugador"`
	Casilla int        `json:"casilla"`
	Monto   int        `json:"monto,omitempty"`
	Dados   [2]int     `json:"dados,omitzero"`
	Carta   int        `json:"carta,omitempty"`
}

func (p *Partida) evento(e Evento) {
	p.Eventos = append(p.Eventos, e)
}
