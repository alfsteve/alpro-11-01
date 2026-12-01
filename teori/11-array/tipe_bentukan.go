package main
import "fmt"

type bilangan int
type desimal float64

func main() {
	var a bilangan = 10
	var b desimal = 3.14

	fmt.Println("Bilangan:", a)
	fmt.Println("Desimal:", b)
}