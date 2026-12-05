# <h1 align="center">Laporan Praktikum Modul 13 - Find Min Max</h1>
<p align="center">Zeda Briyan Dinillah - 109092600014</p>

## Dasar Teori

### A. Pencarian Nilai Ekstrem
Pencarian nilai ekstrem adalah teknik algoritma untuk menemukan nilai tertinggi atau nilai terendah dari sekumpulan data.

### B. Dua Pendekatan Utama dalam Pencarian Nilai Ekstrem
Ada dua cara untuk menyimpan nilai ekstrem selama proses pencarian berlangsung, yaitu:
#### 1. Menyimpan Nilai (_Value_)
Pada cara ini, variabel penyimpan diinisialisasi dengan elemen pertama (`T[0]`), untuk kemudian diperbarui jika ditemukan nilai yang lebih besar atau lebih kecil. Biasanya digunakan untuk data sederhana, seperti `int`, `float64`.
#### 2. Menyimpan Indeks (_Index_)
Pada cara ini, variabel `idx` digunakan untuk menyimpan posisi elemen ekstrem (`idx := 0`), untuk kemudian dibandingkan melalui `T[i] < T[idx]` atau `T[i] > T[idx]`. Biasa digunakan pada data `struct`.


## Guided

### 1. minMax.go
```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```
#### Deskripsi
Membuat program untuk mencari nilai terkecil dan nilai terbesar dari sejumlah $N$ bilangan bulat yang disimpan didalam _array_, mencari nilai terkecil kedua dan nilai terbesar kedua, jika nilai tidak ada, program akan menampilkan "tidak ada".

## Unguided

### 1. Penonton

```go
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
```

##### Output
![Screenshot Output Unguided](./unguided/unguided_penonton_output.png)

#### Deskripsi
Membuat program untuk mengatur penonton yang masuk ke auditorium pada sebuah konser. Agar tidak terjadi tabrakan, panitia memanggil satu penonton dari masing-masing sisi untuk masuk pertama kali, yaitu: 
- Penonton kursi ganjil dengan nomor kursi terkecil;
- Penonton kursi genap dengan nomor kursi terbesar. 

Disinilah pencarian nilai ekstrem (_Find Min Max_) digunakan, yaitu untuk menentukan penonton kursi ganjil dengan nomor kursi terkecil, dan penonton kursi genap dengan nomor kursi terbesar.


## Kesimpulan
1. Pencarian nilai ekstrem adalah teknik algoritma untuk menemukan nilai tertinggi atau nilai terendah dari sekumpulan data
2. Dua pendekatan utamanya yaitu dengan menyimpan nilai (_value_), dan dengan menyimpan indeks (_index_)