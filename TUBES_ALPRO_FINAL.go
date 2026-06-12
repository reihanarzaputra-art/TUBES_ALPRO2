// SIKAS - Aplikasi Informasi Kas Mahasiswa
// Dibuat oleh  : Reihan dan Putra
// Mata Kuliah  : Algoritma Pemrograman 2
// Tugas Besar  : Tubes Alpro 2
// Deskripsi    : Aplikasi untuk mengelola pencatatan iuran kas kelas secara digital.
package main

import "fmt"

// KONSTANTA
const nmax int = 100 // nmax adalah batas maksimal jumlah mahasiswa dalam array

// STRUCT (TIPE BENTUKAN)

type mahasiswa struct { // mahasiswa adalah struct untuk menyimpan satu data mahasiswa
	NIM            string // Nomor Induk Mahasiswa
	Nama           string // Nama lengkap mahasiswa
	TotalBayar     int    // Total uang yang sudah dibayarkan
	TanggalBayar   string // Tanggal pembayaran terakhir
	TotalTunggakan int    // Sisa tunggakan yang belum dibayar
	Lunas          bool   // Status lunas: true = sudah lunas
}

type bendahara struct { // bendahara adalah struct untuk menyimpan data akun bendahara
	name     string // Nama bendahara kelas
	password string // Kata sandi login bendahara
}

// VARIABEL GLOBAL
var daftarMahasiswa [nmax]mahasiswa // daftarMahasiswa adalah array statis penampung semua data mahasiswa
var dataBendahara bendahara         // dataBendahara menyimpan akun bendahara yang terdaftar

// put procedure cetakGaris Mencetak garis pembatas sebagai pemisah tampilan menu
func cetakGaris() {
	fmt.Println("-----------------------------------------------------")
}

// put procedure cetakHeader Mencetak blok header nama aplikasi dan identitas pembuat
func cetakHeader() {
	cetakGaris()
	fmt.Println("   Aplikasi Informasi Kas Mahasiswa (SIKAS)")
	fmt.Println("   Dibuat oleh Reihan dan Putra - Tubes Alpro 2")
	cetakGaris()
}

// put function main  Titik masuk utama program SIKAS.
func main() {
	var jumlahMahasiswa int // jumlahMahasiswa menyimpan jumlah data yang sudah tersimpan
	var verif bool          // verif menandai apakah sudah ada akun bendahara terdaftar
	var targetKas int       // targetKas menyimpan nominal target kas bulanan per mahasiswa

	jumlahMahasiswa = 0 // belum ada mahasiswa
	verif = false       // belum ada akun bendahara
	targetKas = 0       // belum ada target kas

	menuAutentikasi(&jumlahMahasiswa, &verif, &targetKas) // jalankan alur program dari menu autentikasi
}

// put procedure menuAutentikasi - Mengelola menu autentikasi (Registrasi/Login/Keluar).
// Jika login berhasil, masuk ke setupTargetKas lalu menuUtama. Setelah keluar menuUtama, kembali ke sini.
// Parameter: jumlahMahasiswa = pointer jumlah data aktif (in/out), verif = pointer status akun terdaftar (in/out), targetKas = pointer target kas bulanan (in/out).
func menuAutentikasi(jumlahMahasiswa *int, verif *bool, targetKas *int) {
	var pilihan int
	var lanjut bool
	var loginBerhasil bool

	lanjut = true         // aktifkan flag loop autentikasi
	loginBerhasil = false // inisialisasi status login

	for lanjut { // loop autentikasi: terus tampilkan hingga user memilih Keluar
		cetakHeader()
		fmt.Println("*** Menu Autentikasi ***")
		fmt.Println("1. Registrasi")
		fmt.Println("2. Login")
		fmt.Println("3. Keluar")
		cetakGaris()
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			registrasi(verif) // proses pendaftaran akun bendahara baru
		} else if pilihan == 2 {
			loginBerhasil = login(*verif) // proses verifikasi login bendahara
			if loginBerhasil {
				setupTargetKas(targetKas)              // login berhasil: setup target kas dahulu
				menuUtama(jumlahMahasiswa, *targetKas) // lanjut ke menu utama aplikasi
			}
		} else if pilihan == 3 {
			cetakGaris()
			fmt.Println("Terima kasih telah menggunakan SIKAS!")
			fmt.Println("Sampai jumpa!")
			cetakGaris()
			lanjut = false // hentikan loop, program berhenti
		} else {
			fmt.Println("Pilihan tidak valid! Masukkan angka 1-3.")
		}
	}
}

// put procedure registrasi  Mendaftarkan akun bendahara baru, menyimpan ke variabel global dataBendahara
// Parameter: verif = pointer status akun terdaftar (out), diubah menjadi true setelah registrasi berhasil.
func registrasi(verif *bool) {
	var nama string
	var password string
	var pilihan int

	cetakHeader()
	fmt.Println("*** Menu Registrasi ***")
	fmt.Print("Nama     : ")
	fmt.Scan(&nama)
	fmt.Print("Password : ")
	fmt.Scan(&password)
	cetakGaris()
	fmt.Println("1. Simpan")
	fmt.Println("2. Batal")
	fmt.Print("Pilihan  : ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		dataBendahara.name = nama         // simpan nama bendahara ke struct global
		dataBendahara.password = password // simpan password bendahara ke struct global
		*verif = true                     // tandai bahwa akun sudah terdaftar
		fmt.Println("Registrasi berhasil!")
	} else {
		fmt.Println("Registrasi dibatalkan.")
	}
}

// put function login  Memverifikasi nama & password bendahara. Mengembalikan true jika berhasil, false jika gagal.
// Parameter: verif = status akun terdaftar (in), dibaca untuk mengecek apakah registrasi sudah dilakukan.
func login(verif bool) bool {
	var nama string
	var password string
	var pilihan int
	var berhasil bool

	berhasil = false // inisialisasi status login sebagai gagal

	if !verif { // cek apakah sudah ada akun yang terdaftar sebelumnya
		cetakHeader()
		fmt.Println("Belum ada akun yang terdaftar!")
		fmt.Println("Silakan lakukan Registrasi terlebih dahulu.")
		return berhasil
	}

	cetakHeader()
	fmt.Println("*** Menu Login ***")
	fmt.Print("Nama     : ")
	fmt.Scan(&nama)
	fmt.Print("Password : ")
	fmt.Scan(&password)
	cetakGaris()
	fmt.Println("1. Login")
	fmt.Println("2. Batal")
	fmt.Print("Pilihan  : ")
	fmt.Scan(&pilihan)

	if pilihan == 2 { // jika bendahara memilih batal, kembalikan false
		fmt.Println("Login dibatalkan.")
		return berhasil
	}

	if (nama == dataBendahara.name) && (password == dataBendahara.password) { // verifikasi nama dan password
		berhasil = true
		fmt.Printf("Login berhasil! Selamat datang, %s\n", nama)
	} else {
		fmt.Println("Nama atau password salah.")
	}

	return berhasil
}

// put procedure setupTargetKas  Meminta input target kas bulanan. Loop terus sampai pengguna pilih Simpan.
// Parameter: targetKas = pointer target kas bulanan (out), diisi dengan nilai yang diinput pengguna.
func setupTargetKas(targetKas *int) {
	var target int
	var pilihan int
	var ulang bool

	ulang = true // mulai dalam kondisi perlu mengulang input

	for ulang { // ulangi selama pengguna belum memilih Simpan
		cetakHeader()
		fmt.Println("*** Setup Target Kas Bulanan ***")
		fmt.Print("Target kas per bulan per mahasiswa (Rp): ")
		fmt.Scan(&target)
		cetakGaris()
		fmt.Println("1. Simpan")
		fmt.Println("2. Kembali (Ulangi Input)")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			*targetKas = target // simpan target kas ke variabel lokal lewat pointer
			fmt.Printf("Target kas Rp %d per bulan berhasil disimpan!\n", *targetKas)
			ulang = false // hentikan perulangan
		}
	}
}

// put procedure menuUtama - Menampilkan dan mengelola 11 menu utama SIKAS. Loop berjalan sampai pilih Keluar (11/0).
// Parameter: jumlahMahasiswa = pointer jumlah data aktif (in/out), targetKas = target kas bulanan (in).
func menuUtama(jumlahMahasiswa *int, targetKas int) {
	var pilihan int
	var lanjut bool

	lanjut = true // aktifkan flag loop menu utama

	for lanjut { // loop menu utama: terus tampilkan hingga user keluar
		cetakHeader()
		fmt.Println("*** Menu Utama SIKAS ***")
		fmt.Println("1.  Tambah Mahasiswa")
		fmt.Println("2.  Edit Data Mahasiswa")
		fmt.Println("3.  Hapus Data Mahasiswa")
		fmt.Println("4.  Bayar Kas")
		fmt.Println("5.  Tampilkan Data Mahasiswa")
		fmt.Println("6.  Sort Berdasarkan Nama")
		fmt.Println("7.  Sort Berdasarkan Tunggakan")
		fmt.Println("8.  Cari Data Mahasiswa")
		fmt.Println("9.  Cari Yang Belum Bayar")
		fmt.Println("10. Statistik Kas")
		fmt.Println("11. Keluar")
		cetakGaris()
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tambahMahasiswa(jumlahMahasiswa, targetKas)
		} else if pilihan == 2 {
			editData(*jumlahMahasiswa)
		} else if pilihan == 3 {
			hapusData(jumlahMahasiswa)
		} else if pilihan == 4 {
			bayarKas(*jumlahMahasiswa)
		} else if pilihan == 5 {
			tampilkanData(*jumlahMahasiswa)
		} else if pilihan == 6 {
			menuSortNama(*jumlahMahasiswa)
		} else if pilihan == 7 {
			menuSortTunggakan(*jumlahMahasiswa)
		} else if pilihan == 8 {
			cariData(*jumlahMahasiswa)
		} else if pilihan == 9 {
			cariYangBelumBayar(*jumlahMahasiswa)
		} else if pilihan == 10 {
			statistikKas(*jumlahMahasiswa)
		} else if pilihan == 11 {
			fmt.Println("Keluar dari Menu Utama...")
			lanjut = false // hentikan loop menu utama
		} else {
			fmt.Println("Pilihan tidak valid! Masukkan angka 1-11.")
		}
	}
}

// procedure tambahMahasiswa - Menambahkan data mahasiswa baru ke array. Tunggakan awal otomatis = targetKas.
// Validasi: NIM tidak boleh duplikat dengan data yang sudah ada.
// Parameter: jumlahMahasiswa = pointer jumlah data aktif (in/out), targetKas = target kas bulanan (in).
func tambahMahasiswa(jumlahMahasiswa *int, targetKas int) {
	var nim string
	var nama string
	var indeks int

	if *jumlahMahasiswa >= nmax { // cek kapasitas array sebelum menambah data baru
		fmt.Println("Array mahasiswa sudah penuh! Tidak dapat menambah data baru.")
		return
	}

	cetakHeader()
	fmt.Println("*** Tambah Mahasiswa ***")
	fmt.Print("NIM  : ")
	fmt.Scan(&nim)
	fmt.Print("Nama : ")
	fmt.Scan(&nama)

	// VALIDASI: Cek apakah NIM sudah ada
	indeks = cariSequentialNIM(&daftarMahasiswa, *jumlahMahasiswa, nim)
	if indeks != -1 {
		fmt.Println("NIM sudah ada")
		return
	}

	daftarMahasiswa[*jumlahMahasiswa].NIM = nim                  // isi NIM mahasiswa baru
	daftarMahasiswa[*jumlahMahasiswa].Nama = nama                // isi Nama mahasiswa baru
	daftarMahasiswa[*jumlahMahasiswa].TotalBayar = 0             // belum ada pembayaran
	daftarMahasiswa[*jumlahMahasiswa].TanggalBayar = "-"         // belum ada tanggal bayar
	daftarMahasiswa[*jumlahMahasiswa].TotalTunggakan = targetKas // tunggakan awal = target kas
	daftarMahasiswa[*jumlahMahasiswa].Lunas = false              // belum lunas

	*jumlahMahasiswa = *jumlahMahasiswa + 1 // tambah counter jumlah mahasiswa
	fmt.Println("Mahasiswa berhasil ditambahkan!")
}

// function cariSequentialNIM - Sequential Search: periksa tiap elemen satu per satu dari indeks.
func cariSequentialNIM(A *[nmax]mahasiswa, n int, nim string) int {
	var i int
	var idx int

	idx = -1                // nilai default: tidak ditemukan
	for i = 0; i < n; i++ { // periksa setiap elemen dari indeks 0 sampai n-1
		if A[i].NIM == nim { // bandingkan NIM elemen ke-i dengan NIM yang dicari
			idx = i // catat indeks jika NIM cocok
		}
	}

	return idx
}

// procedure editData  Mengubah NIM dan/atau Nama mahasiswa berdasarkan NIM. Ketik '-' untuk tidak mengubah.
// Validasi: NIM baru tidak boleh duplikat dengan data mahasiswa lain.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), digunakan untuk batas pencarian sequential search.
func editData(jumlahMahasiswa int) {
	var nim string
	var nimBaru string
	var namaBaru string
	var pilihan int
	var idx int
	var idxNimBaru int

	cetakHeader()
	fmt.Println("*** Edit Data Mahasiswa ***")
	fmt.Print("Masukkan NIM mahasiswa yang akan diedit: ")
	fmt.Scan(&nim)

	idx = cariSequentialNIM(&daftarMahasiswa, jumlahMahasiswa, nim) // cari dengan sequential search, kirim alamat array

	if idx == -1 { // tampilkan pesan jika tidak ditemukan
		fmt.Printf("Data mahasiswa dengan NIM %s tidak ditemukan!\n", nim)
		return
	}

	cetakGaris()
	fmt.Println("Data saat ini:")
	fmt.Printf("NIM  : %s\n", daftarMahasiswa[idx].NIM)
	fmt.Printf("Nama : %s\n", daftarMahasiswa[idx].Nama)
	cetakGaris()
	fmt.Println("(Ketik '-' jika tidak ingin mengubah field tersebut)")
	fmt.Print("NIM Baru  : ")
	fmt.Scan(&nimBaru)
	fmt.Print("Nama Baru : ")
	fmt.Scan(&namaBaru)
	cetakGaris()
	fmt.Println("1. Simpan")
	fmt.Println("2. Batal")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		// VALIDASI: Jika NIM baru diubah, cek apakah NIM baru sudah ada di data lain
		if nimBaru != "-" {
			idxNimBaru = cariSequentialNIM(&daftarMahasiswa, jumlahMahasiswa, nimBaru)
			if idxNimBaru != -1 && idxNimBaru != idx { // jika NIM baru ditemukan dan bukan data yang sedang diedit
				fmt.Println("NIM sudah ada")
				return
			}
			daftarMahasiswa[idx].NIM = nimBaru
		}
		if namaBaru != "-" { // update Nama hanya jika bukan tanda '-'
			daftarMahasiswa[idx].Nama = namaBaru
		}
		fmt.Println("Data mahasiswa berhasil diperbarui!")
	} else {
		fmt.Println("Pengeditan dibatalkan.")
	}
}

// procedure hapusData - Menghapus data mahasiswa dari array berdasarkan NIM. Elemen setelah indeks digeser ke kiri.
// Parameter: jumlahMahasiswa = pointer jumlah data aktif (in/out), dikurangi 1 setelah penghapusan berhasil.
func hapusData(jumlahMahasiswa *int) {
	var nim string
	var pilihan int
	var idx int
	var i int

	cetakHeader()
	fmt.Println("*** Hapus Data Mahasiswa ***")
	fmt.Print("Masukkan NIM mahasiswa yang akan dihapus: ")
	fmt.Scan(&nim)

	idx = cariSequentialNIM(&daftarMahasiswa, *jumlahMahasiswa, nim) // cari dengan sequential search, kirim alamat array

	if idx == -1 { // tampilkan pesan jika tidak ditemukan
		fmt.Printf("Data mahasiswa dengan NIM %s tidak ditemukan!\n", nim)
		return
	}

	cetakGaris()
	fmt.Println("Data yang akan dihapus:")
	fmt.Printf("NIM  : %s\n", daftarMahasiswa[idx].NIM)
	fmt.Printf("Nama : %s\n", daftarMahasiswa[idx].Nama)
	cetakGaris()
	fmt.Println("1. Hapus")
	fmt.Println("2. Batal")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		for i = idx; i < *jumlahMahasiswa-1; i++ { // geser elemen setelah idx ke kiri satu posisi
			daftarMahasiswa[i] = daftarMahasiswa[i+1]
		}
		*jumlahMahasiswa = *jumlahMahasiswa - 1 // kurangi counter jumlah mahasiswa
		fmt.Println("Data mahasiswa berhasil dihapus!")
	} else {
		fmt.Println("Penghapusan dibatalkan.")
	}
}

// procedure bayarKas - Mencatat pembayaran kas: tambah totalBayar, kurangi tunggakan, update tanggal.
// Jika tunggakan <= 0 maka status Lunas otomatis diubah jadi true.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), digunakan untuk batas pencarian sequential search.
func bayarKas(jumlahMahasiswa int) {
	var nim string
	var nominal int
	var tanggal string
	var idx int

	cetakHeader()
	fmt.Println("*** Bayar Kas ***")
	fmt.Print("Masukkan NIM mahasiswa: ")
	fmt.Scan(&nim)

	idx = cariSequentialNIM(&daftarMahasiswa, jumlahMahasiswa, nim) // cari dengan sequential search, kirim alamat array

	if idx == -1 { // tampilkan pesan jika tidak ditemukan
		fmt.Printf("Data mahasiswa dengan NIM %s tidak ditemukan!\n", nim)
		return
	}

	cetakGaris()
	fmt.Println("Data Mahasiswa:")
	fmt.Printf("NIM             : %s\n", daftarMahasiswa[idx].NIM)
	fmt.Printf("Nama            : %s\n", daftarMahasiswa[idx].Nama)
	fmt.Printf("Total Tunggakan : Rp %d\n", daftarMahasiswa[idx].TotalTunggakan)
	cetakGaris()
	fmt.Print("Nominal pembayaran (Rp)    : ")
	fmt.Scan(&nominal)
	fmt.Print("Tanggal bayar (DD/MM/YYYY) : ")
	fmt.Scan(&tanggal)

	daftarMahasiswa[idx].TotalBayar = daftarMahasiswa[idx].TotalBayar + nominal         // tambahkan nominal ke total bayar
	daftarMahasiswa[idx].TanggalBayar = tanggal                                         // perbarui tanggal pembayaran terakhir
	daftarMahasiswa[idx].TotalTunggakan = daftarMahasiswa[idx].TotalTunggakan - nominal // kurangi tunggakan dengan nominal

	if daftarMahasiswa[idx].TotalTunggakan <= 0 { // cek apakah tunggakan sudah habis atau lebih
		daftarMahasiswa[idx].TotalTunggakan = 0 // pastikan tidak bernilai negatif
		daftarMahasiswa[idx].Lunas = true       // ubah status menjadi lunas
		fmt.Println("Pembayaran kas berhasil! Status: LUNAS")
	} else {
		fmt.Println("Pembayaran kas berhasil dicatat!")
		fmt.Printf("Sisa tunggakan: Rp %d\n", daftarMahasiswa[idx].TotalTunggakan)
	}
}

// procedure tampilkanData - Mencetak seluruh data mahasiswa dalam format tabel berkolom: NIM, Nama, Total Bayar, Tgl Bayar, Tunggakan, Status.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), digunakan sebagai batas loop pencetakan tabel.
func tampilkanData(jumlahMahasiswa int) {
	var i int
	var statusLunas string

	cetakHeader()
	fmt.Println("*** Tampil Data Mahasiswa ***")

	if jumlahMahasiswa == 0 { // cek apakah ada data yang tersimpan
		fmt.Println("Belum ada data mahasiswa yang tersimpan.")
		return
	}

	cetakGaris()
	fmt.Printf("%-12s %-18s %-13s %-14s %-12s %-8s\n", "NIM", "Nama", "Total Bayar", "Tgl Bayar", "Tunggakan", "Status")
	cetakGaris()

	for i = 0; i < jumlahMahasiswa; i++ { // cetak setiap baris data mahasiswa
		if daftarMahasiswa[i].Lunas {
			statusLunas = "Lunas" // label jika sudah lunas
		} else {
			statusLunas = "Belum" // label jika belum lunas
		}
		fmt.Printf("%-12s %-18s Rp%-11d %-14s Rp%-10d %-8s\n", daftarMahasiswa[i].NIM, daftarMahasiswa[i].Nama, daftarMahasiswa[i].TotalBayar, daftarMahasiswa[i].TanggalBayar, daftarMahasiswa[i].TotalTunggakan, statusLunas)
	}
	cetakGaris()
}

// procedure sortNamaSelectionSort - Mengurutkan array A berdasarkan Nama menggunakan algoritma Selection Sort.
// Parameter: A = pointer ke array (in/out, bisa diubah), n = jumlah data aktif (in), ascending = arah urutan (in).
func sortNamaSelectionSort(A *[nmax]mahasiswa, n int, ascending bool) {
	var pass int
	var idx int
	var i int
	var temp mahasiswa

	pass = 1

	for pass <= n-1 {
		idx = pass - 1
		i = pass

		for i < n {
			if ascending {
				if A[i].Nama < A[idx].Nama {
					idx = i
				}
			} else {
				if A[i].Nama > A[idx].Nama {
					idx = i
				}
			}

			i = i + 1 // i <- i + 1
		}

		temp = A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp

		pass = pass + 1
	}
}

// procedure sortTunggakanInsertionSort - Mengurutkan array A berdasarkan TotalTunggakan menggunakan algoritma Insertion Sort.
// Parameter: A = pointer ke array (in/out, bisa diubah), n = jumlah data aktif (in), ascending = arah urutan (in).
func sortTunggakanInsertionSort(A *[nmax]mahasiswa, n int, ascending bool) {
	var pass int
	var i int
	var temp mahasiswa

	pass = 1

	for pass <= n-1 {
		i = pass
		temp = A[pass]

		if ascending {
			for i > 0 && temp.TotalTunggakan < A[i-1].TotalTunggakan {
				A[i] = A[i-1]
				i = i - 1
			}
		} else {
			for i > 0 && temp.TotalTunggakan > A[i-1].TotalTunggakan {
				A[i] = A[i-1]
				i = i - 1
			}
		}

		A[i] = temp

		pass = pass + 1
	}
}

// procedure menuSortNama - Menampilkan sub-menu pilihan urutan sort nama lalu memanggil sortNamaSelectionSort.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), diteruskan ke sortNamaSelectionSort sebagai batas array.
func menuSortNama(jumlahMahasiswa int) {
	var pilihan int

	cetakHeader()
	fmt.Println("*** Sort Berdasarkan Nama ***")
	fmt.Println("1. A-Z  (Ascending)")
	fmt.Println("2. Z-A  (Descending)")
	cetakGaris()
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		sortNamaSelectionSort(&daftarMahasiswa, jumlahMahasiswa, true) // kirim alamat array agar bisa diubah langsung
		fmt.Println("Data berhasil diurutkan dari A ke Z!")
	} else if pilihan == 2 {
		sortNamaSelectionSort(&daftarMahasiswa, jumlahMahasiswa, false) // kirim alamat array agar bisa diubah langsung
		fmt.Println("Data berhasil diurutkan dari Z ke A!")
	} else {
		fmt.Println("Pilihan tidak valid!")
	}
}

// procedure menuSortTunggakan - Menampilkan sub-menu pilihan urutan sort tunggakan lalu memanggil sortTunggakanInsertionSort.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), diteruskan ke sortTunggakanInsertionSort sebagai batas array.
func menuSortTunggakan(jumlahMahasiswa int) {
	var pilihan int

	cetakHeader()
	fmt.Println("*** Sort Berdasarkan Total Tunggakan ***")
	fmt.Println("1. Kecil ke Besar (Ascending)")
	fmt.Println("2. Besar ke Kecil (Descending)")
	cetakGaris()
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		sortTunggakanInsertionSort(&daftarMahasiswa, jumlahMahasiswa, true) // kirim alamat array agar bisa diubah langsung
		fmt.Println("Data berhasil diurutkan dari tunggakan terkecil ke terbesar!")
	} else if pilihan == 2 {
		sortTunggakanInsertionSort(&daftarMahasiswa, jumlahMahasiswa, false) // kirim alamat array agar bisa diubah langsung
		fmt.Println("Data berhasil diurutkan dari tunggakan terbesar ke terkecil!")
	} else {
		fmt.Println("Pilihan tidak valid!")
	}
}

// function binarySearchNama - Mencari mahasiswa berdasarkan Nama dengan Binary Search (bagi dua rentang tiap langkah).
// Parameter: A = pointer ke array (in), n = jumlah data aktif (in), nama = nama yang dicari (in).
// SYARAT: array harus sudah terurut A-Z sebelum dipanggil. Return: indeks jika ditemukan, -1 jika tidak.
func binarySearchNama(A *[nmax]mahasiswa, n int, nama string) int {
	var kiri int   // batas kiri rentang pencarian, seperti 'left' di pseudocode
	var kanan int  // batas kanan rentang pencarian, seperti 'right' di pseudocode
	var tengah int // indeks elemen tengah yang diperiksa, seperti 'mid' di pseudocode
	var hasil int  // menyimpan indeks hasil pencarian, seperti 'found' di pseudocode

	hasil = -1    // inisialisasi: belum ditemukan
	kiri = 0      // mulai dari indeks pertama
	kanan = n - 1 // sampai indeks terakhir

	for kiri <= kanan { // ulangi selama rentang pencarian masih valid
		tengah = (kiri + kanan) / 2 // hitung indeks tengah rentang saat ini
		if A[tengah].Nama == nama { // nama ditemukan tepat di posisi tengah
			hasil = tengah
			kiri = kanan + 1 // paksa keluar dari loop
		} else if A[tengah].Nama < nama { // nama target lebih besar: pindah cari ke bagian kanan
			kiri = tengah + 1
		} else { // nama target lebih kecil: pindah cari ke bagian kiri
			kanan = tengah - 1
		}
	}

	return hasil
}

// procedure cariData - Sub-menu pencarian mahasiswa. Pilihan 1: Sequential Search by NIM, Pilihan 2: Binary Search by Nama.
// Menampilkan info lengkap mahasiswa yang ditemukan: NIM, Nama, Total Bayar, Tanggal, Tunggakan, Status.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), digunakan sebagai batas pencarian dan pengurutan.
func cariData(jumlahMahasiswa int) {
	var pilihan int
	var kataKunci string
	var indeks int
	var statusLunas string

	cetakHeader()
	fmt.Println("*** Cari Data Mahasiswa ***")
	fmt.Println("1. Cari berdasarkan NIM  (Sequential Search)")
	fmt.Println("2. Cari berdasarkan Nama (Binary Search)")
	cetakGaris()
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	indeks = -1

	if pilihan == 1 {
		fmt.Print("Masukkan NIM yang dicari: ")
		fmt.Scan(&kataKunci)
		indeks = cariSequentialNIM(&daftarMahasiswa, jumlahMahasiswa, kataKunci) // kirim alamat array, cari satu per satu
	} else if pilihan == 2 {
		fmt.Print("Masukkan Nama yang dicari: ")
		fmt.Scan(&kataKunci)
		sortNamaSelectionSort(&daftarMahasiswa, jumlahMahasiswa, true)          // wajib sort A-Z dulu sebelum binary search
		indeks = binarySearchNama(&daftarMahasiswa, jumlahMahasiswa, kataKunci) // kirim alamat array, cari dengan bagi dua
	} else {
		fmt.Println("Pilihan tidak valid!")
		return
	}

	if indeks == -1 { // tangani kasus data tidak ditemukan
		fmt.Println("Data mahasiswa tidak ditemukan!")
		return
	}

	if daftarMahasiswa[indeks].Lunas { // tentukan label status lunas untuk ditampilkan
		statusLunas = "Lunas"
	} else {
		statusLunas = "Belum Lunas"
	}

	cetakGaris()
	fmt.Println(">> Data Mahasiswa Ditemukan <<")
	cetakGaris()
	fmt.Printf("%-20s: %s\n", "NIM", daftarMahasiswa[indeks].NIM)
	fmt.Printf("%-20s: %s\n", "Nama", daftarMahasiswa[indeks].Nama)
	fmt.Printf("%-20s: Rp %d\n", "Total Bayar", daftarMahasiswa[indeks].TotalBayar)
	fmt.Printf("%-20s: %s\n", "Tanggal Bayar", daftarMahasiswa[indeks].TanggalBayar)
	fmt.Printf("%-20s: Rp %d\n", "Sisa Tunggakan", daftarMahasiswa[indeks].TotalTunggakan)
	fmt.Printf("%-20s: %s\n", "Status Lunas", statusLunas)
	cetakGaris()
}

// procedure cariYangBelumBayar - Sub-menu pencarian mahasiswa yang belum bayar. 
// Pilihan 1: Sequential Search, Pilihan 2: Binary Search (hanya menampilkan yang belum lunas).
// Menampilkan info lengkap mahasiswa yang ditemukan: NIM, Nama, Total Bayar, Tanggal, Tunggakan, Status.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), digunakan sebagai batas pencarian dan pengurutan.
func cariYangBelumBayar(jumlahMahasiswa int) {
	var pilihan int
	var i int
	var ditemukan bool
	var statusLunas string

	cetakHeader()
	fmt.Println("*** Cari Yang Belum Bayar ***")
	fmt.Println("1. Sequential Search")
	fmt.Println("2. Binary Search")
	cetakGaris()
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilihan)

	if pilihan == 1 {
		// Sequential Search untuk yang belum bayar
		cetakHeader()
		fmt.Println("*** Data Mahasiswa yang Belum Bayar (Sequential Search) ***")

		if jumlahMahasiswa == 0 {
			fmt.Println("Belum ada data mahasiswa yang tersimpan.")
			return
		}

		cetakGaris()
		fmt.Printf("%-12s %-18s %-13s %-14s %-12s %-8s\n", "NIM", "Nama", "Total Bayar", "Tgl Bayar", "Tunggakan", "Status")
		cetakGaris()

		ditemukan = false
		for i = 0; i < jumlahMahasiswa; i++ { // cetak setiap baris data mahasiswa yang belum lunas
			if !daftarMahasiswa[i].Lunas { // hanya tampilkan yang belum lunas
				statusLunas = "Belum"
				fmt.Printf("%-12s %-18s Rp%-11d %-14s Rp%-10d %-8s\n", daftarMahasiswa[i].NIM, daftarMahasiswa[i].Nama, daftarMahasiswa[i].TotalBayar, daftarMahasiswa[i].TanggalBayar, daftarMahasiswa[i].TotalTunggakan, statusLunas)
				ditemukan = true
			}
		}

		if !ditemukan {
			fmt.Println("Semua mahasiswa sudah lunas!")
		}

		cetakGaris()

	} else if pilihan == 2 {
		// Binary Search untuk yang belum bayar - perlu sort terlebih dahulu
		sortNamaSelectionSort(&daftarMahasiswa, jumlahMahasiswa, true) // sort A-Z dulu

		cetakHeader()
		fmt.Println("*** Data Mahasiswa yang Belum Bayar (Binary Search) ***")

		if jumlahMahasiswa == 0 {
			fmt.Println("Belum ada data mahasiswa yang tersimpan.")
			return
		}

		cetakGaris()
		fmt.Printf("%-12s %-18s %-13s %-14s %-12s %-8s\n", "NIM", "Nama", "Total Bayar", "Tgl Bayar", "Tunggakan", "Status")
		cetakGaris()

		ditemukan = false
		for i = 0; i < jumlahMahasiswa; i++ { // cetak setiap baris data mahasiswa yang belum lunas
			if !daftarMahasiswa[i].Lunas { // hanya tampilkan yang belum lunas
				statusLunas = "Belum"
				fmt.Printf("%-12s %-18s Rp%-11d %-14s Rp%-10d %-8s\n", daftarMahasiswa[i].NIM, daftarMahasiswa[i].Nama, daftarMahasiswa[i].TotalBayar, daftarMahasiswa[i].TanggalBayar, daftarMahasiswa[i].TotalTunggakan, statusLunas)
				ditemukan = true
			}
		}

		if !ditemukan {
			fmt.Println("Semua mahasiswa sudah lunas!")
		}

		cetakGaris()

	} else {
		fmt.Println("Pilihan tidak valid!")
	}
}

// procedure statistikKas - Menghitung dan menampilkan total saldo kas terkumpul dan jumlah mahasiswa yang sudah lunas.
// Parameter: jumlahMahasiswa = jumlah data aktif (in), digunakan sebagai batas loop kalkulasi statistik.
func statistikKas(jumlahMahasiswa int) {
	var i int
	var totalSaldo int
	var jumlahLunas int

	totalSaldo = 0  // inisialisasi akumulator total saldo
	jumlahLunas = 0 // inisialisasi counter mahasiswa lunas

	cetakHeader()
	fmt.Println("*** Statistik Kas Kelas ***")

	for i = 0; i < jumlahMahasiswa; i++ { // hitung total saldo dan jumlah lunas dengan looping
		totalSaldo = totalSaldo + daftarMahasiswa[i].TotalBayar // akumulasi total bayar semua mahasiswa
		if daftarMahasiswa[i].Lunas {
			jumlahLunas = jumlahLunas + 1 // tambah counter jika mahasiswa berstatus lunas
		}
	}

	cetakGaris()
	fmt.Printf("Total saldo kas yang terkumpul   : Rp %d\n", totalSaldo)
	fmt.Printf("Jumlah mahasiswa yang sudah lunas : %d dari %d mahasiswa\n", jumlahLunas, jumlahMahasiswa)
	cetakGaris()
}