package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const NMAX = 1000

type Menu struct {
	ID        int
	Nama      string
	Kategori  string
	Harga     float64
	Komposisi string
	Tersedia  bool
}

type DaftarMenu struct {
	Data [NMAX]Menu
	Jum  int
}

func main() {
	var katalog DaftarMenu
	var pilihan int

	for {
		fmt.Println("\n======================================")
		fmt.Println("  APLIKASI KATALOG MENU DIGITAL CAFE")
		fmt.Println("======================================")
		fmt.Println("1. Tambah Data Menu")
		fmt.Println("2. Ubah Data Menu")
		fmt.Println("3. Hapus Data Menu")
		fmt.Println("4. Cari Kategori (Sequential Search)")
		fmt.Println("5. Cari Kategori (Binary Search)")
		fmt.Println("6. Urutkan Harga (Selection Sort)")
		fmt.Println("7. Urutkan Harga (Insertion Sort)")
		fmt.Println("8. Lihat Statistik Cafe")
		fmt.Println("0. Keluar")
		fmt.Println("======================================")
		fmt.Print("Pilih aksi (0-8): ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahMenu(&katalog)
		case 2:
			ubahMenu(&katalog)
		case 3:
			hapusMenu(&katalog)
		case 4:
			cariSequential(katalog)
		case 5:
			cariBinary(&katalog)
		case 6:
			selectionSort(&katalog)
		case 7:
			insertionSort(&katalog)
		case 8:
			tampilStatistik(katalog)
		case 0:
			fmt.Println("Terima kasih telah menggunakan aplikasi Cafe-Menu!")
			return
		default:
			fmt.Println(">> Pilihan tidak valid, silakan coba lagi.")
		}
	}
}


func tambahMenu(k *DaftarMenu) {
	if k.Jum >= NMAX {
		fmt.Println(">> Kapasitas menu sudah penuh!")
		return
	}

	var m Menu
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("\nMasukkan ID Menu (Angka): ")
	fmt.Scan(&m.ID)
	reader.ReadString('\n')
	fmt.Print("Masukkan Nama Menu: ")
	nama, _ := reader.ReadString('\n')
	m.Nama = strings.TrimSpace(nama)

	fmt.Print("Masukkan Kategori (coffee/non-coffee): ")
	kategori, _ := reader.ReadString('\n')
	m.Kategori = strings.TrimSpace(kategori)

	fmt.Print("Masukkan Komposisi Bahan: ")
	komposisi, _ := reader.ReadString('\n')
	m.Komposisi = strings.TrimSpace(komposisi)

	fmt.Print("Masukkan Harga: ")
	fmt.Scan(&m.Harga)

	m.Tersedia = true

	k.Data[k.Jum] = m
	k.Jum++
	fmt.Println(">> Menu berhasil ditambahkan!")
}

func ubahMenu(k *DaftarMenu) {
	var idCari int
	fmt.Print("\nMasukkan ID Menu yang ingin diubah: ")
	fmt.Scan(&idCari)

	idx := -1
	for i := 0; i < k.Jum; i++ {
		if k.Data[i].ID == idCari {
			idx = i
			break
		}
	}

	if idx == -1 {
		fmt.Println(">> Menu dengan ID tersebut tidak ditemukan.")
		return
	}

	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')

	fmt.Print("Masukkan Nama Menu Baru: ")
	nama, _ := reader.ReadString('\n')
	k.Data[idx].Nama = strings.TrimSpace(nama)

	fmt.Print("Masukkan Kategori Baru (coffee/non-coffee): ")
	kategori, _ := reader.ReadString('\n')
	k.Data[idx].Kategori = strings.TrimSpace(kategori)

	fmt.Print("Masukkan Harga Baru: ")
	fmt.Scan(&k.Data[idx].Harga)

	fmt.Println(">> Data menu berhasil diubah!")
}

func hapusMenu(k *DaftarMenu) {
	var idCari int
	fmt.Print("\nMasukkan ID Menu yang ingin dihapus: ")
	fmt.Scan(&idCari)

	idx := -1
	for i := 0; i < k.Jum; i++ {
		if k.Data[i].ID == idCari {
			idx = i
			break
		}
	}

	if idx == -1 {
		fmt.Println(">> Menu dengan ID tersebut tidak ditemukan.")
		return
	}

	for i := idx; i < k.Jum-1; i++ {
		k.Data[i] = k.Data[i+1]
	}
	k.Jum--
	fmt.Println(">> Data menu berhasil dihapus!")
}


func cariSequential(k DaftarMenu) {
	var target string
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')

	fmt.Print("\nMasukkan kategori yang dicari (coffee/non-coffee): ")
	input, _ := reader.ReadString('\n')
	target = strings.TrimSpace(input)

	ditemukan := false
	fmt.Printf("\n--- Hasil Pencarian Sequential: '%s' ---\n", target)
	for i := 0; i < k.Jum; i++ {
		if k.Data[i].Kategori == target {
			tampilSatuMenu(k.Data[i])
			ditemukan = true
		}
	}
	if !ditemukan {
		fmt.Println("Tidak ada menu dalam kategori tersebut.")
	}
}

func cariBinary(k *DaftarMenu) {
	for i := 1; i < k.Jum; i++ {
		temp := k.Data[i]
		j := i - 1
		for j >= 0 && k.Data[j].Kategori > temp.Kategori {
			k.Data[j+1] = k.Data[j]
			j--
		}
		k.Data[j+1] = temp
	}

	var target string
	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
	fmt.Print("\nMasukkan kategori yang dicari (coffee/non-coffee): ")
	input, _ := reader.ReadString('\n')
	target = strings.TrimSpace(input)

	left := 0
	right := k.Jum - 1
	idxPertama := -1

	for left <= right {
		mid := (left + right) / 2
		if k.Data[mid].Kategori >= target {
			if k.Data[mid].Kategori == target {
				idxPertama = mid
			}
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	fmt.Printf("\n--- Hasil Pencarian Binary: '%s' ---\n", target)
	if idxPertama != -1 {
		for i := idxPertama; i < k.Jum && k.Data[i].Kategori == target; i++ {
			tampilSatuMenu(k.Data[i])
		}
	} else {
		fmt.Println("Tidak ada menu dalam kategori tersebut.")
	}
}


func selectionSort(k *DaftarMenu) {
	for i := 0; i < k.Jum-1; i++ {
		minIdx := i
		for j := i + 1; j < k.Jum; j++ {
			if k.Data[j].Harga < k.Data[minIdx].Harga {
				minIdx = j
			}
		}
		temp := k.Data[i]
		k.Data[i] = k.Data[minIdx]
		k.Data[minIdx] = temp
	}
	fmt.Println(">> Data berhasil diurutkan dengan Selection Sort (Termurah-Termahal)!")
	tampilSemuaMenu(*k)
}

func insertionSort(k *DaftarMenu) {
	for i := 1; i < k.Jum; i++ {
		temp := k.Data[i]
		j := i - 1
		for j >= 0 && k.Data[j].Harga > temp.Harga {
			k.Data[j+1] = k.Data[j]
			j--
		}
		k.Data[j+1] = temp
	}
	fmt.Println(">> Data berhasil diurutkan dengan Insertion Sort (Termurah-Termahal)!")
	tampilSemuaMenu(*k)
}


func tampilStatistik(k DaftarMenu) {
	if k.Jum == 0 {
		fmt.Println(">> Belum ada data menu.")
		return
	}

	var totalCoffee, totalNonCoffee int
	var totalHarga float64

	for i := 0; i < k.Jum; i++ {
		totalHarga += k.Data[i].Harga
		if k.Data[i].Kategori == "coffee" {
			totalCoffee++
		} else if k.Data[i].Kategori == "non-coffee" {
			totalNonCoffee++
		}
	}

	rataRata := totalHarga / float64(k.Jum)

	fmt.Println("\n=== STATISTIK CAFE ===")
	fmt.Printf("Total Menu 'coffee'     : %d\n", totalCoffee)
	fmt.Printf("Total Menu 'non-coffee' : %d\n", totalNonCoffee)
	fmt.Printf("Rata-rata Harga Menu    : Rp %.2f\n", rataRata)
}

func tampilSatuMenu(m Menu) {
	status := "Tersedia"
	if !m.Tersedia {
		status = "Habis"
	}
	fmt.Printf("ID: %d | %s (%s) - Rp%.2f | Komposisi: %s | Status: %s\n", 
		m.ID, m.Nama, m.Kategori, m.Harga, m.Komposisi, status)
}

func tampilSemuaMenu(k DaftarMenu) {
	fmt.Println("\n--- DAFTAR MENU SAAT INI ---")
	if k.Jum == 0 {
		fmt.Println("Katalog masih kosong.")
	}
	for i := 0; i < k.Jum; i++ {
		tampilSatuMenu(k.Data[i])
	}
}