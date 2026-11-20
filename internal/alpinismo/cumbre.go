package alpinismo

import "fmt"

type Cumbre struct {
	altitud                float64
	estacion               Estacion
	datosMedidos           map[Hora]DatosMedidos
	datosPrevistos         map[Hora]DatosPrevistos
	coberturaNieveSatelite map[Dia]float64
}

type CoberturaNieveFueraDeRangoError struct {
	Cobertura float64
}

func (e *CoberturaNieveFueraDeRangoError) Error() string {
	return fmt.Sprintf("la cobertura de nieve es %v %% y tiene que estar entre 0 y 100", e.Cobertura)
}
