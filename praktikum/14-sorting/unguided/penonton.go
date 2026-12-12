package main
import "fmt"
const NMAX int = 100
type Penonton struct {
	ID, nomorKursi int
	nama string
}
type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n - 1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].nomorKursi < T[idxMin].nomorKursi {
				idxMin  = j
			}
		}
		temp := T[i]
		T[i] = T[idxMin]
		T[idxMin] = temp
	}
}
func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1
	
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].nomorKursi == k {
			return tengah
		} else if T[tengah].nomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}
func main() {
	var data arrPenonton
	var n, q, kursiDicari int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].ID, &data[i].nama, &data[i].nomorKursi)
	}

	selectionSortKursi(&data, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", data[i].nomorKursi, data[i].nama, data[i].ID)
	}

	fmt.Scan(&q)
	fmt.Println("=== HASIL PENCARIAN ===")
	for i := 0; i < q; i++ {
		fmt.Scan(&kursiDicari)
		idxHasil := cariKursi(data, n, kursiDicari)
		if idxHasil != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", kursiDicari, data[idxHasil].nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", kursiDicari)
		}
	}
}