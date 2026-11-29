package alpinismo

type Cumbre struct {
	nombre         string
	altitud        float64
	estacion       Estacion
	datosMedidos   map[Hora]DatosMedidos
	datosPrevistos map[Hora]DatosPrevistos
	manto          map[Dia]Manto
}
