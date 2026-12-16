package main
import "fmt"
const NMAX int = 100 
type coder struct {
	name string
	score int
}
type coders [NMAX]coder

func insertSorted(A *coders, idx int, newCoder coder) {
	i := idx - 1
	for i >= 0 && A[i].score < newCoder.score {
		A[i+1] = A[i]
		i--
	}
	A[i+1] = newCoder
}
func printLeaderboard(A coders, filled, N int) {
	fmt.Printf("TOP %d CODERS\n", N)
	for i := 0; i < N; i++ {
		if i < filled {
			fmt.Printf("%d. %s (score %d)\n", i+1, A[i].name, A[i].score)
		} else {
			fmt.Printf("%d. - (score 0)\n", i+1)
		}
	}
}
func main() {
	var data coders
	var N int
	var coderBaru coder

	fmt.Scan(&N)
	for i := 0; i < N; i++ {
		fmt.Scan(&coderBaru.name, &coderBaru.score)
		insertSorted(&data, i, coderBaru)
		fmt.Printf("Leaderboard setelah input ke-%d", i+1)
		printLeaderboard(data, i+1, N)
	}
}