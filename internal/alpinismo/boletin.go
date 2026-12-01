package alpinismo

type Boletin struct {
	cumbresPorNombre          map[string]CumbreMontana
	estacionesPorCodigo       map[string]EstacionMeteorologica
	datosMedidosPorEstacion   map[string]map[Hora]DatosMedidos
	datosPrevistosPorEstacion map[string]map[Hora]DatosPrevistos
	mantoNievePorCumbre       map[string]map[Dia]MantoNieve
}
