package main

import (
	"fmt"
	"strings"
)

// Struktur data untuk Menu (Spesifikasi b)
type Menu struct {
	ID        int
	Nama      string
	Kategori  string
	Harga     float64
	Komposisi string
	Tersedia  bool
}

const NMAX = 1000

type ArrMenu [NMAX]Menu

// Spesifikasi a: Tambah Menu
func tambahMenu(tab *ArrMenu, n *int, m Menu) {
	if *n < NMAX {
		tab[*n] = m
		*n++
		fmt.Println("Menu menambah menu:", m.Nama)
	} else {
		fmt.Println("Kapasiti menu telah penuh!")
	}
}

// Spesifikasi a: Ubah Menu
func ubahMenu(tab *ArrMenu, n int, id int, hargaBaru float64, statusBaru bool) {
	idx := -1
	for i := 0; i < n; i++ {
		if tab[i].ID == id {
			idx = i
			break
		}
	}
	if idx != -1 {
		tab[idx].Harga = hargaBaru
		tab[idx].Tersedia = statusBaru
		fmt.Println("Data menu menu diubah.")
	} else {
		fmt.Println("Menu dengan ID tersebut tidak dijumpai.")
	}
}

// Spesifikasi a: Hapus Menu
func hapusMenu(tab *ArrMenu, n *int, id int) {
	idx := -1
	for i := 0; i < *n; i++ {
		if tab[i].ID == id {
			idx = i
			break
		}
	}
	if idx != -1 {
		for i := idx; i < *n-1; i++ {
			tab[i] = tab[i+1]
		}
		*n--
		fmt.Println("Data menu menu dihapus.")
	} else {
		fmt.Println("Menu dengan ID tersebut tidak dijumpai.")
	}
}

// Spesifikasi e: Statistik Cafe
func tampilStatistik(tab ArrMenu, n int) {
	if n == 0 {
		fmt.Println("Tiada data menu untuk dianalisis.")
		return
	}

	totalHarga := 0.0
	kategoriCount := make(map[string]int)

	for i := 0; i < n; i++ {
		totalHarga += tab[i].Harga
		kategoriCount[strings.ToLower(tab[i].Kategori)]++
	}

	rataRata := totalHarga / float64(n)

	fmt.Println("\n--- Statistik Cafe ---")
	fmt.Printf("rata Harga Menu: Rp %.2f\n", rataRata)
	fmt.Println("Jumlah Menu mengikuti Kategori:")
	for k, v := range kategoriCount {
		fmt.Printf("- %s : %d menu\n", k, v)
	}
}

func papanSatuMenu(m Menu) {
	status := "Tidak Tersedia"
	if m.Tersedia {
		status = "Tersedia"
	}
	fmt.Printf("[%d] %s (%s) - Rp %.0f | Komposisi: %s | Status: %s\n",
		m.ID, m.Nama, m.Kategori, m.Harga, m.Komposisi, status)
}

func papanSemuaMenu(tab ArrMenu, n int) {
	fmt.Println("\n--- Senarai Semua Menu ---")
	if n == 0 {
		fmt.Println("Katalog kosong.")
		return
	}
	for i := 0; i < n; i++ {
		papanSatuMenu(tab[i])
	}
}
