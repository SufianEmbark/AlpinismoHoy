package alpinismo

import "fmt"

type Manto struct {
	porcentaje float64
	espesor    float64
}

type CoberturaNieveFueraDeRangoError struct {
	Cobertura float64
}

func (cobertura *CoberturaNieveFueraDeRangoError) Error() string {
	return fmt.Sprintf("la cobertura de nieve es %v %% y tiene que estar entre 0 y 100", cobertura.Cobertura)
}
