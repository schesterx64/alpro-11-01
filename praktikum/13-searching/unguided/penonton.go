package main
import "fmt"
const NMAX int = 100
type penonton struct {
	ID, nomorKursi int
	nama string
}
type arrPenonton [NMAX]penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].nomorKursi % 2 != 0 && (idx == -1 || T[i].nomorKursi < T[idx].nomorKursi) {
			idx = i
		}
	}
	return idx
}
func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].nomorKursi % 2 == 0 && (idx == -1 || T[i].nomorKursi > T[idx].nomorKursi) {
			idx = i
		}
	}
	return idx
}
func cetakPenonton(p penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.nama, p.nomorKursi)
}
func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].nama, &T[i].nomorKursi)
	}
	idxGanjil := idxGanjilMin(T, n)
	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if idxGanjil != -1 {
		cetakPenonton(T[idxGanjil])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	idxGenap := idxGenapMax(T, n)
	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if idxGenap != -1 {
		cetakPenonton(T[idxGenap])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}