package alpinismo

type Boletin struct {
	datosMedidos   map[Cumbre]map[Hora]DatosMedidos
	datosPrevistos map[Cumbre]map[Hora]DatosPrevistos
	manto          map[Cumbre]map[Dia]Manto
}
