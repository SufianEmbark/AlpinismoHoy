package alpinismo

type Boletin struct {
	cumbresPorNombre          map[string]Cumbre
	estacionesPorCodigo       map[string]Estacion
	datosMedidosPorEstacion   map[string]map[Hora]DatosMedidos
	datosPrevistosPorEstacion map[string]map[Hora]DatosPrevistos
	mantoPorCumbre            map[string]map[Dia]Manto
}
