package main
import "fmt"

// Tipe bentukan
type bilangan int
type desimal float64

func main() {
	var x bilangan = 5
	var y desimal = 3.14

	fmt.Println(x)
	fmt.Println(y)
}

type book struct {
	Title string
	Author string
	Pages int
}