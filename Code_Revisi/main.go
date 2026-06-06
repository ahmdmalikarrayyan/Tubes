package main

import (
	"fmt"
)

func main() {

	var dataMenu ArrMenu
	var nMenu int = 0
	namaFileCSV := "menu_cafe.csv"

	muatDariCSV(&dataMenu, &nMenu, namaFileCSV)

	if nMenu == 0 {
		tambahMenu(&dataMenu, &nMenu, Menu{1, "Espresso", "coffee", 18000, "Biji Kopi, Air", true})
		tambahMenu(&dataMenu, &nMenu, Menu{2, "Matcha Latte", "non-coffee", 25000, "Matcha, Susu", true})
		tambahMenu(&dataMenu, &nMenu, Menu{3, "Americano", "coffee", 20000, "Espresso, Air", true})
		tambahMenu(&dataMenu, &nMenu, Menu{4, "Ayam Geprek", "makanan", 15000, "Ayam, Cili, Nasi", true})
		tambahMenu(&dataMenu, &nMenu, Menu{5, "Red Velvet", "non-coffee", 24000, "Serbuk Red Velvet, Susu", false})
		simpanKeCSV(dataMenu, nMenu, namaFileCSV)
	}

	var pilihan int
	for {
		fmt.Println("\n=================================")
		fmt.Println("   KATALOG MENU DIGITAL CAFE")
		fmt.Println("=================================")
		fmt.Println("1. Papan Semua Menu")
		fmt.Println("2. Tambah Menu Baru")
		fmt.Println("3. Ubah Menu")
		fmt.Println("4. Hapus Menu")
		fmt.Println("5. Cari Menu (Sequential - Kategori)")
		fmt.Println("6. Cari Menu (Binary - Kategori)")
		fmt.Println("7. Menu Harga Termurah & Termahal (Selection Sort)")
		fmt.Println("8. Menu Harga Termurah & Termahal (Insertion Sort)")
		fmt.Println("9. Papan Statistik")
		fmt.Println("10. Simpan Manual ke File CSV")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu (0-10): ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			papanSemuaMenu(dataMenu, nMenu)
		case 2:
			var m Menu
			fmt.Print("Masukkan ID: ")
			fmt.Scan(&m.ID)
			fmt.Print("Masukkan Nama (Satu perkataan): ")
			fmt.Scan(&m.Nama)
			fmt.Print("Masukkan Kategori (coffee/non-coffee/dll): ")
			fmt.Scan(&m.Kategori)
			fmt.Print("Masukkan Harga: ")
			fmt.Scan(&m.Harga)
			m.Komposisi = "-"
			m.Tersedia = true
			tambahMenu(&dataMenu, &nMenu, m)
			simpanKeCSV(dataMenu, nMenu, namaFileCSV)
		case 3:
			var id int
			var hrg float64
			var s int
			fmt.Print("Masukkan ID Menu yang ingin diubah: ")
			fmt.Scan(&id)
			fmt.Print("Harga Baru: ")
			fmt.Scan(&hrg)
			fmt.Print("Status Ketersediaan (1=Tersedia, 0=Tidak): ")
			fmt.Scan(&s)
			ubahMenu(&dataMenu, nMenu, id, hrg, s == 1)
			simpanKeCSV(dataMenu, nMenu, namaFileCSV)
		case 4:
			var id int
			fmt.Print("Masukkan ID Menu yang ingin dihapus: ")
			fmt.Scan(&id)
			hapusMenu(&dataMenu, &nMenu, id)
			simpanKeCSV(dataMenu, nMenu, namaFileCSV)
		case 5:
			var kat string
			fmt.Print("Masukkan Kategori yang dicari: ")
			fmt.Scan(&kat)
			cariSequential(dataMenu, nMenu, kat)
		case 6:
			var kat string
			fmt.Print("Masukkan Kategori yang dicari: ")
			fmt.Scan(&kat)
			cariBinary(dataMenu, nMenu, kat)
		case 7:
			var subPilihan int
			fmt.Println("\nPilih Arah Menu (Selection Sort):")
			fmt.Println("1. Harga Termurah -> Termahal")
			fmt.Println("2. Harga Termahal -> Termurah")
			fmt.Print("Masukkan pilihan (1-2): ")
			fmt.Scan(&subPilihan)

			if subPilihan == 1 {
				urutSelection(&dataMenu, nMenu, true)
			} else {
				urutSelection(&dataMenu, nMenu, false)
			}
			papanSemuaMenu(dataMenu, nMenu)
		case 8:
			var subPilihan int
			fmt.Println("\nPilih Arah Menu (Insertion Sort):")
			fmt.Println("1. Harga Termurah -> Termahal")
			fmt.Println("2. Harga Termahal -> Termurah")
			fmt.Print("Masukkan pilihan (1-2): ")
			fmt.Scan(&subPilihan)

			if subPilihan == 1 {
				urutInsertion(&dataMenu, nMenu, true)
			} else {
				urutInsertion(&dataMenu, nMenu, false)
			}
			papanSemuaMenu(dataMenu, nMenu)
		case 9:
			tampilStatistik(dataMenu, nMenu)
		case 10:
			simpanKeCSV(dataMenu, nMenu, namaFileCSV)
		case 0:
			simpanKeCSV(dataMenu, nMenu, namaFileCSV)
			fmt.Println("Terima kasih menggunakan sistem ini. Semua data tersimpan aman di", namaFileCSV)
			return
		default:
			fmt.Println("Pilihan tidak sah!")
		}
	}
}
