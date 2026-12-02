package main
import "fmt"
const NMAX int = 100
type Peserta struct {
	id, nama string
	nilai, durasi int
}
type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idxMax].nilai || (T[i].nilai == T[idxMax].nilai && T[i].durasi < T[idxMax].durasi) {
			idxMax = i
		}
	}
	return idxMax
}
func idxTerendah(T TabPeserta, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idxMin].nilai || (T[i].nilai == T[idxMin].nilai && T[i].durasi > T[idxMin].durasi) {
			idxMin = i
		}
	}
	return idxMin
}
func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rataRata := float64(total) / float64(n)
	jumlah := 0
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rataRata {
			jumlah++
		}
	}
	return jumlah
}
func main() {
	var n int
	var T TabPeserta

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	terbaik := idxTerbaik(T, n)
	terendah := idxTerendah(T, n)
	atasRata := diAtasRata(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Println(T[terbaik].id, T[terbaik].nama, T[terbaik].nilai, T[terbaik].durasi)
	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Println(T[terendah].id, T[terendah].nama, T[terendah].nilai, T[terendah].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:")
	fmt.Println(atasRata)
}