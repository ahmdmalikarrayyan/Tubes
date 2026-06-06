package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

// Fungsi: Menyimpan data dari Array ke File CSV
func simpanKeCSV(tab ArrMenu, n int, namaFile string) {
	file, err := os.Create(namaFile)
	if err != nil {
		fmt.Println("Gagal membuat file CSV:", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Menulis Header CSV
	header := []string{"ID", "Nama", "Kategori", "Harga", "Komposisi", "Tersedia"}
	writer.Write(header)

	// Menulis data menu baris demi baris
	for i := 0; i < n; i++ {
		row := []string{
			strconv.Itoa(tab[i].ID),
			tab[i].Nama,
			tab[i].Kategori,
			strconv.FormatFloat(tab[i].Harga, 'f', 0, 64),
			tab[i].Komposisi,
			strconv.FormatBool(tab[i].Tersedia),
		}
		writer.Write(row)
	}
	fmt.Println("Data menu disimpan ke file:", namaFile)
}

// Fungsi: Memuat data dari File CSV ke Array
func muatDariCSV(tab *ArrMenu, n *int, namaFile string) {
	file, err := os.Open(namaFile)
	if err != nil {
		fmt.Println("Membuka aplikasi pertama kali (File CSV belum ada/akan dibuat otomatis nanti).")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Gagal membaca file CSV:", err)
		return
	}

	*n = 0
	for i := 1; i < len(records); i++ {
		if *n >= NMAX {
			break
		}

		id, _ := strconv.Atoi(records[i][0])
		harga, _ := strconv.ParseFloat(records[i][3], 64)
		tergantung, _ := strconv.ParseBool(records[i][5])

		tab[*n] = Menu{
			ID:        id,
			Nama:      records[i][1],
			Kategori:  records[i][2],
			Harga:     harga,
			Komposisi: records[i][4],
			Tersedia:  tergantung,
		}
		*n++
	}
	fmt.Printf("Menu memuat %d data menu dari %s\n", *n, namaFile)
}
