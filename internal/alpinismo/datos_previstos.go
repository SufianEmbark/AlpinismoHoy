package alpinismo

import "fmt"

type DatosPrevistos struct {
	temperatura               float64
	humedadRelativa           float64
	probabilidadPrecipitacion float64
	cotaNieve                 float64
	velocidadViento           float64
}

type VientoNegativoError struct {
	Viento float64
}

func (viento *VientoNegativoError) Error() string {
	return fmt.Sprintf("la velocidad del viento es %v km/h y no puede ser negativa", viento.Viento)
}
