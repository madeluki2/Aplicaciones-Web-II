package main
import "fmt"
func main() {
	var a int
	var b int
	var operador string

	fmt.Println("======= CALCULADORA CIENTIFICA v1.0 =======")
	fmt.Println("Ingrese el primer valor:")
	fmt.Scan(&a)
	fmt.Println("Ingrese el segundo valor:")
	fmt.Scan(&b)
	fmt.Println("Ingrese el operador: +, -, *, /, ^, !")
	fmt.Scan(&operador)

	for {
		if operador != "+" && operador != "-" && operador != "*" && operador != "/" && operador != "^" && operador != "!" {
			fmt.Println("Error: operación no reconocida")
			fmt.Println("Ingrese el operador:")
			fmt.Scan(&operador)
			continue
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
					fmt.Printf("Resultado: %.2f / %.2f = %.2f", float64(a), float64(b), float64(a) / float64(b))
				}
			case "^":
				result := 1
				for i := 0; i < b; i++ {
					result = result * a
				}
				fmt.Printf("Resultado: %d ^ %d = %d\n", a, b, result)
			case "!":
				result := 1
				for i := 1; i <= a; i++ {
					result= result * i
				}
				fmt.Printf("Resultado: %d! = %d\n", a, result)
			}
			break
		}
	}
}