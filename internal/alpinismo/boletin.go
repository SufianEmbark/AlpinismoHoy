package alpinismo

type Boletin struct {
	cumbresPorNombre          map[string]Cumbre
	estacionesPorCodigo       map[string]Estacion
	datosMedidosPorEstacion   map[string]map[Hora]DatosMedidos
	datosPrevistosPorEstacion map[string]map[Hora]DatosPrevistos
	mantoNievePorCumbre       map[string]map[Dia]MantoNieve
}
