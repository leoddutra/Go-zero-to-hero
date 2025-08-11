package main

import "fmt"

func soma(a, b int) int {
	return a + b
}

func celsiusToFar(c float64) float64 {
	return (c * 9 / 5) + 32
}

func ehPar(p int) bool {
	return p%2 == 0
}

func maiorIdade(id int) bool {
	return id >= 18
}

func maiorDeTres(a, b, c int) int {
	if a >= b && a >= c {
		return a
	} else if b >= a && b >= c {
		return b
	} else {
		return c
	}
}

func main() {

	var n1, n2, n3 int

	fmt.Print("Digite o numero1 :")
	fmt.Scan(&n1)

	fmt.Print("Digite o numero2 :")
	fmt.Scan(&n2)

	fmt.Print("Digite o numero3 :")
	fmt.Scan(&n3)

	fmt.Println("O maior número dos trés é: ", maiorDeTres(n1, n2, n3))

	//TREINO DOS GIGANTE
	//	var idade int

	//	fmt.Print("Digite sua idade: ")
	//	fmt.Scan(&idade)

	//	if maiorIdade(idade) {
	//		fmt.Printf("%d é maior idade. \n", idade)
	//	} else {
	//		fmt.Printf("%d é menor idade. \n", idade)
	//	}

	//TREINO DOS GIGANTE
	//	var numero int

	//	fmt.Print("Digite um numero :")
	//	fmt.Scan(&numero)

	//	if ehPar(numero) {
	//		fmt.Printf("%d é par. \n", numero)
	//	} else {
	//		fmt.Printf("%d é impar. \n", numero)
	//	}

	//TREINO DOS GIGANTE
	//	var a, b int

	//	fmt.Print("Digite dois números, a e b a seguir: ")
	//	fmt.Scanf("%d %d", &a, &b)

	//	resultado := soma(a, b)
	//	fmt.Println("A soma de a + b =", resultado)

	//TREINO DOS GIGANTE
	//	var c float64

	//	fmt.Print("Digite a temp em Celsius :")
	//	fmt.Scan(&c)

	//	resultado := celsiusToFar(c)
	//	fmt.Printf("A temperatura convertida de Celsius para Far é de: %.2f F ", resultado)

}
