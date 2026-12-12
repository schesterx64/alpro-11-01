# <h1 align="center">Laporan Praktikum Modul 14 - Searching dan Sorting</h1>
<p align="center">Zeda Briyan Dinillah - 109092600014</p>

## Dasar Teori

### A. _Searching_
_Searching_ adalah proses menemukan posisi/indeks atau untuk memeriksa keberadaan suatu nilai dalam sekumpulan data.
#### 1. _Sequential Search_
Adalah algoritma pencarian yang memeriksa elemen satu per satu secara berurutan dari indeks pertama (`0`), hingga indeks terakhir (`n-1`) sampai data ditemukan atau seluruh data selesai diperiksa. 
#### 2. _Binary Search_
Adalah algoritma pencarian yang bekerja dengan membagi rentang pencarian menjadi dua bagian secara berulang pada elemen `mid`. Jika nilai yang dicari lebih kecil dari `mid`, pencarian dilanjutkan ke bagian kiri, jika lebih besar, dilanjutkan ke bagian kanan. Pada algoritma ini, data harus sudah terurut terlebih dahulu.

### B. _Sorting_
_Sorting_ adalah proses menyusun ulang elemen-elemen pada sekumpulan data berdasarkan aturan urutan tertentu, yang pada umumnya berupa _ascending_ (naik), atau _descending_ (turun). 
#### 1. _Insertion Sort_
Adalah algoritma yang mengambil satu per satu elemen dari bagian yang belum urut, kemudian membandingkannya dengan elemen di sebelah kirinya, menggeser elemen yang lebih besar ke kanan, lalu menaruhnya di posisi yang tepat.
#### 2. _Selection Sort_
Adalah algoritma yang bekerja dengan membagi data menjadi dua bagian, yaitu bagian yang sudah terurut (kiri), dan belum terurut (kanan). Pada setiap langkahnya, program mencari nilai paling kecil (atau besar, tergantung aturan urutan) dari bagian yang belum terurut, lalu menukarnya dengan elemen paling depan di bagian tersebut.

## Guided

### 1. urutCari.go
```go
package main

import "fmt"

// Deklarasi konstanta dan tipe bentukan array statis sesuai spesifikasi soal
const MAX int = 9999

type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	// 1. Membaca banyaknya data (N) dan mengisi elemen array
	fmt.Scan(&n)
	inputData(&data, n)

	// 2. Mengurutkan array secara ascending menggunakan Insertion Sort
	insertionSortAsc(&data, n)

	// 3. Menampilkan hasil array yang sudah terurut
	printData(data, n)

	// 4. Membaca banyaknya pencarian (Q) dan melakukan Binary Search untuk tiap angka
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}

// Procedure untuk membaca n buah bilangan bulat ke dalam array A
// Parameter A menggunakan pointer (*arrInt) karena bersifat in/out
func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure untuk menampilkan isi array A[0..n-1]
// Parameter A tanpa pointer karena hanya dibaca (in)
func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

// Procedure untuk mengurutkan array A[0..n-1] secara menaik (ascending)
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	// Mulai dari indeks ke-1 karena elemen indeks ke-0 dianggap sudah terurut
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass
		// Geser elemen-elemen sebelumnya yang lebih besar dari temp ke kanan
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}
		// Tempatkan temp pada posisi yang tepat
		A[i] = temp
	}
}

// Function untuk mencari nilai x pada array A yang sudah terurut menaik
// Mengembalikan indeks ditemukan atau -1 jika tidak ada, serta menghitung jumlah langkah
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 // Inisialisasi jumlah langkah pencarian

	// Pencarian berlanjut selama batas kiri <= kanan dan data belum ditemukan
	for kiri <= kanan && ketemu == -1 {
		*langkah++ // Tambah 1 langkah setiap menghitung dan membandingkan nilai tengah
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah // Data ditemukan pada indeks tengah
		} else if A[tengah] < x {
			kiri = tengah + 1 // Cari di bagian kanan
		} else {
			kanan = tengah - 1 // Cari di bagian kiri
		}
	}
	return ketemu
}
```
#### Deskripsi
Membuat program untuk mengurutkan `N` bilangan bulat berbeda yang disimpan dalam _array_ secara _ascending_ (naik) menggunakan algoritma _insertion sort_, kemudian mencari sejumlah bilangan `Q` bilangan pada _array_ yang sudah terurut menggunakan _binary search_.

## Unguided

### 1. Penonton

```go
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
```

##### Output
![Screenshot Output Unguided](./unguided/unguided_penonton_output.png)

#### Deskripsi
Membuat program untuk mengurutkan data penonton berdasarkan nomor kursi secara _ascending_ (naik) menggunakan _selection sort_, kemudian menampilkan daftar penonton yang sudah terurut, kemudian menjawab `Q` pertanyaan nomor kursi menggunakan _binary search_ berdasarkan nomor kursi.


## Kesimpulan
1. _Searching_ adalah proses menemukan posisi/indeks atau untuk memeriksa keberadaan suatu nilai dalam sekumpulan data.
2. Ada dua algoritma pencarian dasar, yaitu _sequential search_, dan _binary search_.
3. _Sorting_ adalah proses menyusun ulang elemen-elemen pada sekumpulan data berdasarkan aturan urutan tertentu, yang pada umumnya berupa _ascending_ (naik), atau _descending_ (turun). 
4. Ada dua algoritma pengurutan dasar, yaitu _insertion sort_, dan _selection sort_.