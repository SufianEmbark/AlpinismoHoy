package alpinismo

type Boletin struct {
	cumbres                   map[string]Cumbre
	estaciones                map[string]Estacion
	datosMedidosPorEstacion   map[string]map[Hora]DatosMedidos
	datosPrevistosPorEstacion map[string]map[Hora]DatosPrevistos
	mantoPorCumbre            map[string]map[Dia]Manto
}
