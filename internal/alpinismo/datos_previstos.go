package alpinismo

import "fmt"

type DatosPrevistos struct {
	temperatura               float64
	humedadRelativa           float64
	probabilidadPrecipitacion float64
	cotaNieve                 float64
	velocidadViento           float64
}

type ProbabilidadPrecipitacionFueraDeRangoError struct {
	Probabilidad float64
}

func (probabilidad *ProbabilidadPrecipitacionFueraDeRangoError) Error() string {
	return fmt.Sprintf("la probabilidad de precipitación es %v %% y tiene que estar entre 0 y 100", probabilidad.Probabilidad)
}

type VientoNegativoError struct {
	Viento float64
}

func (viento *VientoNegativoError) Error() string {
	return fmt.Sprintf("la velocidad del viento es %v km/h y no puede ser negativa", viento.Viento)
}
