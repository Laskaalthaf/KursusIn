package main

import (
	"fmt"
	"time"
)

// ==========================================
// 1. STRUKTUR DATA & KONSTANTA
// ==========================================
const MAX = 100

type Kursus struct {
	IDKursus    string
	NamaKursus  string
	BidangMinat string
	Harga       int
}

type TabKursus struct {
	Data [MAX]Kursus
	N    int
}

type Peserta struct {
	IDPendaftaran string
	Nama          string
	IDKursus      string
	BidangMinat   string // Disimpan untuk mempermudah pencarian (Sequential Search)
	TanggalDaftar string
}

type TabPeserta struct {
	Data [MAX]Peserta
	N    int
}

// ==========================================
// 2. SUBPROGRAM KATALOG KURSUS (MASTER DATA)
// ==========================================
func TambahKatalog(TK *TabKursus) {
	switch TK.N < MAX {
	case true:
		var k Kursus
		fmt.Print("Masukkan ID Kursus (contoh: K01): ")
		fmt.Scan(&k.IDKursus)
		fmt.Print("Masukkan Nama Kursus (tanpa spasi): ")
		fmt.Scan(&k.NamaKursus)
		fmt.Print("Masukkan Bidang Minat (tanpa spasi): ")
		fmt.Scan(&k.BidangMinat)
		fmt.Print("Masukkan Harga Kursus (angka saja): ")
		fmt.Scan(&k.Harga)

		TK.Data[TK.N] = k
		TK.N++
		fmt.Println("Katalog Kursus berhasil ditambahkan!")
	case false:
		fmt.Println("Kapasitas katalog penuh!")
	}
}

func TampilKatalog(TK TabKursus) {
	switch TK.N == 0 {
	case true:
		fmt.Println("Katalog kursus masih kosong.")
	case false:
		fmt.Println("\n=== DAFTAR KATALOG KURSUS ===")
		var i int = 0
		for i < TK.N {
			fmt.Printf("[%s] %s | Minat: %s | Harga: Rp%d\n", TK.Data[i].IDKursus, TK.Data[i].NamaKursus, TK.Data[i].BidangMinat, TK.Data[i].Harga)
			i++
		}
		fmt.Println("=============================")
	}
}

// ==========================================
// 3. SUBPROGRAM TRANSAKSI PESERTA (CRUD)
// ==========================================
func TambahPesertaValidasi(T *TabPeserta, TK TabKursus) {
	switch TK.N == 0 {
	case true:
		fmt.Println("Gagal! Katalog Kursus belum tersedia. Silakan tambah katalog dulu.")
	case false:
		switch T.N < MAX {
		case true:
			var inputIDKursus string
			TampilKatalog(TK)
			fmt.Print("Masukkan ID Kursus yang ingin diambil: ")
			fmt.Scan(&inputIDKursus)

			var i int = 0
			var valid bool = false
			var minatDitemukan string

			for i < TK.N && !valid {
				switch TK.Data[i].IDKursus == inputIDKursus {
				case true:
					valid = true
					minatDitemukan = TK.Data[i].BidangMinat
				}
				i++
			}

			switch valid {
			case true:
				var p Peserta
				p.IDKursus = inputIDKursus
				p.BidangMinat = minatDitemukan
				p.IDPendaftaran = fmt.Sprintf("REG-%03d", T.N+1)
				fmt.Println("-> ID Pendaftaran otomatis Anda:", p.IDPendaftaran)

				fmt.Print("Masukkan Nama (tanpa spasi): ")
				fmt.Scan(&p.Nama)
				p.TanggalDaftar = time.Now().Format("02/01/2006")
				fmt.Println("Tanggal Pendaftaran: ", p.TanggalDaftar)

				T.Data[T.N] = p
				T.N++
				fmt.Println("Data peserta berhasil didaftarkan!")
			case false:
				fmt.Println("Pendaftaran gagal. ID Kursus tidak ditemukan di Katalog!")
			}

		case false:
			fmt.Println("Kapasitas peserta penuh!")
		}
	}
}

func TampilPeserta(T TabPeserta) {
	switch T.N == 0 {
	case true:
		fmt.Println("Belum ada data peserta pendaftar.")
	case false:
		fmt.Println("\n=== DAFTAR PESERTA KURSUS ===")
		var i int = 0
		for i < T.N {
			fmt.Printf("[%s] %s | Ambil Kursus: %s | Minat: %s | Tgl: %s\n", T.Data[i].IDPendaftaran, T.Data[i].Nama, T.Data[i].IDKursus, T.Data[i].BidangMinat, T.Data[i].TanggalDaftar)
			i++
		}
		fmt.Println("=============================")
	}
}

func UbahPeserta(T *TabPeserta) {
	var target string
	fmt.Print("Masukkan Nama Peserta yang ingin diubah datanya: ")
	fmt.Scan(&target)

	InsertionSortNama(T, true) // Harus urut sebelum Binary Search
	idx := BinarySearchNama(*T, target)

	switch idx != -1 {
	case true:
		fmt.Print("Masukkan Nama Baru (tanpa spasi): ")
		fmt.Scan(&T.Data[idx].Nama)
		fmt.Println("Nama peserta berhasil diubah!")
	case false:
		fmt.Println("Peserta tidak ditemukan!")
	}
}

func HapusPeserta(T *TabPeserta) {
	var target string
	fmt.Print("Masukkan Nama Peserta yang ingin dihapus: ")
	fmt.Scan(&target)

	InsertionSortNama(T, true) // Harus urut sebelum Binary Search
	idx := BinarySearchNama(*T, target)

	switch idx != -1 {
	case true:
		var konfirmasi string
		fmt.Printf("Yakin menghapus data %s? (Y/N): ", T.Data[idx].Nama)
		fmt.Scan(&konfirmasi)

		switch konfirmasi {
		case "Y", "y":
			var i int = idx
			for i < T.N-1 {
				T.Data[i] = T.Data[i+1]
				i++
			}
			T.N--
			fmt.Println("Data berhasil dihapus secara permanen!")
		case "N", "n":
			fmt.Println("Penghapusan dibatalkan.")
		default:
			fmt.Println("Input tidak valid, pembatalan otomatis.")
		}
	case false:
		fmt.Println("Peserta tidak ditemukan!")
	}
}

// ==========================================
// 4. SUBPROGRAM SORTING (PENGURUTAN)
// ==========================================
func SelectionSortID(T *TabPeserta, asc bool) {
	var i, j, idx int
	var temp Peserta
	i = 0
	for i < T.N-1 {
		idx = i
		j = i + 1
		for j < T.N {
			if asc {
				if T.Data[j].IDPendaftaran < T.Data[idx].IDPendaftaran {
					idx = j
				}
			} else {
				if T.Data[j].IDPendaftaran > T.Data[idx].IDPendaftaran {
					idx = j
				}
			}
			j++
		}
		temp = T.Data[i]
		T.Data[i] = T.Data[idx]
		T.Data[idx] = temp
		i++
	}
}

func InsertionSortNama(T *TabPeserta, asc bool) {
	var i, j int
	var temp Peserta
	i = 1
	for i < T.N {
		temp = T.Data[i]
		j = i - 1
		stop := false
		for j >= 0 && !stop {
			if asc {
				if T.Data[j].Nama > temp.Nama {
					T.Data[j+1] = T.Data[j]
					j--
				} else {
					stop = true
				}
			} else {
				if T.Data[j].Nama < temp.Nama {
					T.Data[j+1] = T.Data[j]
					j--
				} else {
					stop = true
				}
			}
		}
		T.Data[j+1] = temp
		i++
	}
}

// ==========================================
// 5. SUBPROGRAM SEARCHING (PENCARIAN) 
// ==========================================
func SequentialSearchMinat(T TabPeserta, targetMinat string) {
	var i int = 0
	var found bool = false

	fmt.Println("\nHasil pencarian peserta untuk minat:", targetMinat)
	for i < T.N {
		if T.Data[i].BidangMinat == targetMinat {
			fmt.Printf("- [%s] %s (Kursus: %s)\n", T.Data[i].IDPendaftaran, T.Data[i].Nama, T.Data[i].IDKursus)
			found = true
		}
		i++
	}

	if !found {
		fmt.Println("Tidak ada peserta yang terdaftar pada bidang minat tersebut.")
	}
}

func BinarySearchNama(T TabPeserta, targetNama string) int {
	var left, right, mid int
	var foundIdx int = -1
	var stop bool = false

	left = 0
	right = T.N - 1

	for left <= right && !stop {
		mid = (left + right) / 2
		if T.Data[mid].Nama == targetNama {
			foundIdx = mid
			stop = true
		} else if T.Data[mid].Nama < targetNama {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return foundIdx
}

// ==========================================
// 6. SUBPROGRAM STATISTIK KOMPREHENSIF
// ==========================================
func TampilStatistikKelas(TK TabKursus, T TabPeserta) {
	switch TK.N == 0 {
	case true:
		fmt.Println("Katalog kosong, tidak ada statistik yang bisa dihitung.")
	case false:
		fmt.Println("\n=== STATISTIK PESERTA PER KELAS ===")
		var i int = 0
		for i < TK.N {
			var jumlahPeserta int = 0
			var j int = 0
			for j < T.N {
				switch T.Data[j].IDKursus == TK.Data[i].IDKursus {
				case true:
					jumlahPeserta++
				}
				j++
			}
			fmt.Printf("- %s (%s) | Harga: Rp%d\n", TK.Data[i].NamaKursus, TK.Data[i].IDKursus, TK.Data[i].Harga)
			fmt.Printf("  -> Total Terdaftar: %d Peserta\n", jumlahPeserta)
			i++
		}
	}
}

// ==========================================
// 7. FUNGSI UTAMA (MAIN)
// ==========================================
func main() {
	var TK TabKursus
	TK.N = 0
	var T TabPeserta
	T.N = 0

	var pilihan int
	var stop bool = false

	for !stop {
		fmt.Println("\n🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦")
		fmt.Println("               SISTEM PENDAFTARAN KURSUSIN (TERPADU)      ")
		fmt.Println("🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦🟦")
		fmt.Println("\n--- MENU ADMIN ---")
		fmt.Println("1. Tambah Katalog Kursus Baru")
		fmt.Println("2. Lihat Seluruh Katalog Kursus")
		fmt.Println("\n--- MENU PENDAFTARAN & PESERTA ---")
		fmt.Println("3. Daftarkan Peserta Baru")
		fmt.Println("4. Tampilkan Seluruh Data Peserta")
		fmt.Println("5. Ubah Data Nama Peserta")
		fmt.Println("6. Hapus Data Peserta (Perlu Konfirmasi)")
		fmt.Println("\n--- MENU ANALISIS (SORTING & SEARCHING) ---")
		fmt.Println("7. Urutkan Peserta Berdasarkan ID Pendaftaran (Ascending)")
		fmt.Println("8. Urutkan Peserta Berdasarkan ID Pendaftaran (Descending)")
		fmt.Println("9. Urutkan Peserta Secara Alfabetis Nama (Ascending)")
		fmt.Println("10. Urutkan Peserta Secara Alfabetis Nama (Descending)")
		fmt.Println("11. Cari Peserta Berdasarkan Bidang Minat")
		fmt.Println("12. Tampilkan Statistik Jumlah Peserta per Kursus")
		fmt.Println("\n0. Keluar Aplikasi")
		fmt.Print("Pilihan Menu: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			TambahKatalog(&TK)
		case 2:
			TampilKatalog(TK)
		case 3:
			TambahPesertaValidasi(&T, TK)
		case 4:
			TampilPeserta(T)
		case 5:
			UbahPeserta(&T)
		case 6:
			HapusPeserta(&T)
		case 7:
			SelectionSortID(&T, true)
			fmt.Println("Berhasil! Data telah diurutkan berdasarkan ID Pendaftaran (Ascending/A-Z).")
			TampilPeserta(T)
		case 8:
			SelectionSortID(&T, false)
			fmt.Println("Berhasil! Data telah diurutkan berdasarkan ID Pendaftaran (Descending/Z-A).")
			TampilPeserta(T)
		case 9:
			InsertionSortNama(&T, true)
			fmt.Println("Berhasil! Data telah diurutkan berdasarkan Nama (Ascending/A-Z).")
			TampilPeserta(T)
		case 10:
			InsertionSortNama(&T, false)
			fmt.Println("Berhasil! Data telah diurutkan berdasarkan Nama (Descending/Z-A).")
			TampilPeserta(T)
		case 11:
			var minat string
			fmt.Print("Masukkan Bidang Minat yang ingin dicari (tanpa spasi): ")
			fmt.Scan(&minat)
			SequentialSearchMinat(T, minat)
		case 12:
			TampilStatistikKelas(TK, T)
		case 0:
			stop = true
			fmt.Println("Menutup aplikasi... Terima kasih!")
		default:
			fmt.Println("Input tidak valid. Silakan pilih menu yang tersedia.")
		}
	}
}

//"os"
//"os/exec"
//func clear() {
//	cmd := exec.Command("cmd", "/c", "cls")
//	cmd.Stdout = os.Stdout
//	cmd.Run()
	
//	if systemMessage != "" {
//		fmt.Println(systemMessage)
//		systemMessage = ""
//	}
//}