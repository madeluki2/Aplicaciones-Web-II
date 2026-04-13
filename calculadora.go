package main
import "fmt"
func main() {
	var a int
	var b int
	var operador string

	fmt.Println("Ingrese el primer valor:")
	fmt.Scan(&a)
	fmt.Println("Ingrese el segundo valor:")
	fmt.Scan(&b)
	fmt.Println("Ingrese el operador:")
	fmt.Scan(&operador)

	if operador != "+" && operador != "-" && operador != "*" && operador != "/" {
		fmt.Println("Error: operación no reconocida")
		return
	}else{
		switch operador {
		case "+":
			fmt.Printf("Resultado: %d + %d = %d", a, b, a + b)
		case "-":
			fmt.Printf("Resultado: %d - %d = %d", a, b, a - b)
		case "*":
			fmt.Printf("Resultado: %d * %d = %d", a, b, a * b)
		case "/":
			if b == 0 {
				fmt.Printf("Error: no se puede dividir entre cero")
				return
			}else{
				fmt.Printf("Resultado: %f / %f = %f", float64(a), float64(b), float64(a) / float64(b))
			}
		}
	}
}