// desafio conversão em escalas termometricas

package main

import "fmt"

func KevinToCelsius(kelvin float64) float64 {
	return (kelvin - 273.15)
}

func main() {

	var kelvin float64

	fmt.Printf("Digite a temperatura em Kelvin: ")
	fmt.Scanln(&kelvin)

	celsius := KevinToCelsius(kelvin)

	fmt.Printf("A temperatura atual em kelvin é de: %.2f mas quando convertido em graus celsius é: %.2f °C", kelvin, celsius)

}
