package alpinismo

import "fmt"

type DatosPrevistos struct {
	temperatura               float64
	humedadRelativa           float64
	probabilidadPrecipitacion float64
	cotaNieve                 float64
	viento                    float64
}

type ProbabilidadPrecipitacionFueraDeRangoError struct {
	Probabilidad float64
}

func (probabilidad *ProbabilidadPrecipitacionFueraDeRangoError) Error() string {
	return fmt.Sprintf("la probabilidad de precipitación es %v %% y tiene que estar entre 0 y 100", probabilidad.Probabilidad)
}
