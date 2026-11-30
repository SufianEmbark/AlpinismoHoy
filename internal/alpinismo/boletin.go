package alpinismo

type Boletin struct {
	cumbres        map[string]Cumbre
	datosMedidos   map[string]map[Hora]DatosMedidos
	datosPrevistos map[string]map[Hora]DatosPrevistos
	manto          map[string]map[Dia]Manto
}
