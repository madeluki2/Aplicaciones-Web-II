package main
import "fmt"
func main() {
	a := 17
	b := 4

	fmt.Println("=======CALCULADORA CIENTIFICA v1.0=======")
	fmt.Println("a + b = ", a + b)
	fmt.Println("a - b = ", a - b)
	fmt.Println("a * b = ", a * b)
	fmt.Printf("a / b = %.2f", float64(a) / float64(b))
}