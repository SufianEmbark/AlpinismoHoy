package alpinismo

import "fmt"

type MantoNieve struct {
	porcentajeCubierto float64
	espesor            float64
	tipo               TipoNieve
}

type CoberturaNieveFueraDeRangoError struct {
	Cobertura float64
}

func (cobertura *CoberturaNieveFueraDeRangoError) Error() string {
	return fmt.Sprintf("la cobertura de nieve es %v %% y tiene que estar entre 0 y 100", cobertura.Cobertura)
}

type EspesorNegativoError struct {
	Espesor float64
}

func (espesor *EspesorNegativoError) Error() string {
	return fmt.Sprintf("el espesor del manto es %v cm y no puede ser negativo", espesor.Espesor)
}
