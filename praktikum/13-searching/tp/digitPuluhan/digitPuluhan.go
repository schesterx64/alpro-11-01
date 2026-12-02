package main
import "fmt"
type arrInt [100]int

func puluhan(x int)int {
	return (x / 10) % 10
}
func idxPuluhanMax(A arrInt, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		pSkr := puluhan(A[i])
		pMax := puluhan(A[idxMax])

		if pSkr > pMax || (pSkr == pMax && A[i] > A[idxMax]) {
			idxMax = i
		}
	}
	return idxMax
}
func idxPuluhanMin(A arrInt, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		pSkr := puluhan(A[i])
		pMin := puluhan(A[idxMin])

		if pSkr < pMin || (pSkr == pMin && A[i] < A[idxMin]) {
			idxMin = i
		}
	}
	return idxMin
}
func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	maxIdx := idxPuluhanMax(A, n)
	minIdx := idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:",(A[maxIdx]))
	fmt.Println("Digit puluhan terkecil:", (A[minIdx]))
}
