package alpinismo

import "fmt"

type DatosMedidos struct {
	temperatura     float64
	precipitacion   float64
	humedadRelativa float64
}

type PrecipitacionNegativaError struct {
	Precipitacion float64
}

func (e *PrecipitacionNegativaError) Error() string {
	return fmt.Sprintf("la precipitación es %v y no puede ser negativa", e.Precipitacion)
}
