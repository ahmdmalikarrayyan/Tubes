package main

import (
	"fmt"
	"strings"
)

// Spesifikasi c: Carian Sequential berdasarkan Kategori
func cariSequential(tab ArrMenu, n int, kategori string) {
	fmt.Printf("\n--- Hasil Carian Sequential (%s) ---\n", kategori)
	dijumpai := false
	for i := 0; i < n; i++ {
		if strings.EqualFold(tab[i].Kategori, kategori) {
			papanSatuMenu(tab[i])
			dijumpai = true
		}
	}
	if !dijumpai {
		fmt.Println("Tiada menu dijumpai untuk kategori ini.")
	}
}

// Fungsi bantuan: Mengurutkan berdasarkan kategori untuk Binary Search
func urutKategori(tab *ArrMenu, n int) {
	for i := 1; i < n; i++ {
		key := tab[i]
		j := i - 1
		for j >= 0 && strings.ToLower(tab[j].Kategori) > strings.ToLower(key.Kategori) {
			tab[j+1] = tab[j]
			j = j - 1
		}
		tab[j+1] = key
	}
}

// Spesifikasi c: Carian Binary berdasarkan Kategori
func cariBinary(tab ArrMenu, n int, kategori string) {
	urutKategori(&tab, n)

	kiri := 0
	kanan := n - 1
	idxDijumpai := -1

	for kiri <= kanan && idxDijumpai == -1 {
		tengah := (kiri + kanan) / 2
		katTengah := strings.ToLower(tab[tengah].Kategori)
		katCari := strings.ToLower(kategori)

		if katTengah == katCari {
			idxDijumpai = tengah
		} else if katTengah < katCari {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	fmt.Printf("\n--- Hasil Carian Binary (%s) ---", kategori)
	if idxDijumpai != -1 {
		awal := idxDijumpai
		akhir := idxDijumpai
		for awal > 0 && strings.EqualFold(tab[awal-1].Kategori, kategori) {
			awal--
		}
		for akhir < n-1 && strings.EqualFold(tab[akhir+1].Kategori, kategori) {
			akhir++
		}
		for i := awal; i <= akhir; i++ {
			papanSatuMenu(tab[i])
		}
	} else {
		fmt.Println("Tiada menu dijumpai untuk kategori ini.")
	}
}

// Spesifikasi d: Mengurutkan Selection berdasarkan Harga
func urutSelection(tab *ArrMenu, n int, urutAscending bool) {
	for i := 0; i < n-1; i++ {
		targetIdx := i
		for j := i + 1; j < n; j++ {
			if urutAscending {
				if tab[j].Harga < tab[targetIdx].Harga {
					targetIdx = j
				}
			} else {
				if tab[j].Harga > tab[targetIdx].Harga {
					targetIdx = j
				}
			}
		}
		tab[i], tab[targetIdx] = tab[targetIdx], tab[i]
	}
	if urutAscending {
		fmt.Println("\nMenu menu diurutkan dari Harga Termurah ke Termahal (Selection Sort).")
	} else {
		fmt.Println("\nMenu menu diurutkan dari Harga Termahal ke Termurah (Selection Sort).")
	}
}

// Spesifikasi d: Mengurutkan Insertion berdasarkan Harga
func urutInsertion(tab *ArrMenu, n int, urutAscending bool) {
	for i := 1; i < n; i++ {
		key := tab[i]
		j := i - 1
		if urutAscending {
			for j >= 0 && tab[j].Harga > key.Harga {
				tab[j+1] = tab[j]
				j = j - 1
			}
		} else {
			for j >= 0 && tab[j].Harga < key.Harga {
				tab[j+1] = tab[j]
				j = j - 1
			}
		}
		tab[j+1] = key
	}
	if urutAscending {
		fmt.Println("\nMenu menu diurutkan dari Harga Termurah ke Termahal (Insertion Sort).")
	} else {
		fmt.Println("\nMenu menu diurutkan dari Harga Termahal ke Termurah (Insertion Sort).")
	}
}
