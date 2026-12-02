# <h1 align="center">Tugas Pendahuluan Modul 13 - Find Min Max</h1>
<p align="center">Zeda Briyan Dinillah - 109092600014</p>

### 1. digitPuluhan.go

```go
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

```

#### Output
![Screenshot Output Unguided](./tp/digitPuluhan/tp_digitPuluhan_output.png)


#### Deskripsi
Program untuk mencari bilangan dengan digit puluhan terbesar dan terkecil dari sekumpulan data yang dimasukkan. 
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
```

##### Output
![Screenshot Output Unguided](./tp/lomba/tp_lomba_output.png)


#### Deskripsi
Program untuk mencari peserta sebuah lomba koding dengan nilai tertinggi (jika ada nilai yang sama, maka peserta dengan durasi pengerjaan paling cepat yang akan terpilih), peserta dengan nilai terendah (jika ada nilai yang sama, peserta dengan durasi pengerjaan paling lama yang akan dipilih), dan jumlah peserta dengan nilai diatas rata-rata dari sekumpulan data. 

## Kesimpulan
Kesimpulan dari tugas pendahuluan ini yaitu penggunaan _searching_ untuk mencari nilai minimum dan nilai maksimum dari beberapa data.