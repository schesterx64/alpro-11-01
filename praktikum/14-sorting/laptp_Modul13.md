# <h1 align="center">Tugas Pendahuluan Modul 14 - Searching dan Sorting</h1>
<p align="center">Zeda Briyan Dinillah - 109092600014</p>

### 1. digitPuluhan.go

```go
package main
import "fmt"
type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}
func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		pTemp := puluhan(temp)
		j := i - 1

		for j >= 0 && (puluhan(A[j]) > pTemp || (puluhan(A[j]) == pTemp && A[j] > temp)) {
			A[j + 1] = A[j]
			j--
		}
		A[j + 1] = temp
	}
}
func cariPuluhan(A arrInt, n, d int) {
	fmt.Printf("Bilangan dengan digit puluhan %d:", d)
	ditemukan := false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			fmt.Printf(" %d", A[i])
			ditemukan = true
		}
	}
	if !ditemukan {
		fmt.Print(" tidak ada")
	}
	fmt.Println()
}
func main() {
	var A arrInt
	var n, d int
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Scan(&d)
	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()

	cariPuluhan(A, n, d)
}
```

#### Output
![Screenshot Output Unguided](./tp/digitPuluhan/tp_digitPuluhan_otput.png)


#### Deskripsi
Program untuk mengurutkan bilangan bulat positif menggunakan metode _Insertion Sort_ Modifikasi. Pengurutan dilakukan berdasarkan digit puluhan secara _ascending_. Jika terdapat dua bilangan dengan digit puluhan sama, maka bilangan akan diurutkan berdasarkan nilainya secara _ascending_. Kemudian program mencari semua bilangan yang memiliki digit puluhan `D` menggunakan _Sequential Search_.

### 2. lomba.go 

```go
package main
import "fmt"
const NMAX int = 100
type Peserta struct {
	id, nama string
	nilai, durasi int
}
type TabPeserta [NMAX]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n - 1; i++ {
		idxMax := i
		for j := i + 1; j < n; j++ {
			if T[j].nilai > T[idxMax].nilai || (T[j].nilai == T[idxMax].nilai && T[j].durasi < T[idxMax].durasi) {
				idxMax = j
			}
		}
		T[i], T[idxMax] = T[idxMax], T[i]
	}
}
func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}
func main() {
	var T TabPeserta
	var n int
	var targetID string
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	fmt.Scan(&targetID)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx := cariID(T, n, targetID)
	if idx != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx + 1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", targetID)
	}
}
```

##### Output
![Screenshot Output Unguided](./tp/lomba/tp_lomba_output.png)


#### Deskripsi
Program untuk mengurutkan data peserta menggunakan metode _Selection Sort_ berdasarkan nilai akhir secara _descending_. Jika nilai sama, maka akan diurutkan berdasarkan durasi pengerjaan lebih cepat (_ascending_). Lalu program mencari peringkat seorang peserta berdasarkan ID menggunakan _Sequential Search_.
## Kesimpulan
Kesimpulan dari tugas pendahuluan ini yaitu penerapan _searching_ dan _sorting_ pada sekumpuland data.