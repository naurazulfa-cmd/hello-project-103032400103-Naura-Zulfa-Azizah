package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Pembayaran struct { // Aplikasi Peminjaman 
	Bulan      int
	Tanggal    string
	JumlahBayar float64
}

type Peminjam struct {
	Nama              string
	JumlahPinjam      float64
	Tenor             int
	Bunga             float64
	CicilanPerBulan   float64
	PembayaranBulanan []bool
	HistoriPembayaran []Pembayaran
}

var daftarPeminjam []Peminjam

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("=== Selamat Datang di Sistem Monitoring Pinjaman ===")

	for {
		fmt.Println("\n=== Dashboard Menu ===")
		fmt.Println("1. Ajukan Pinjaman Baru")
		fmt.Println("2. Bayar Cicilan Bulanan")
		fmt.Println("3. Monitoring Data Peminjam (Admin)")
		fmt.Println("4. Cek Status Pinjaman (Nasabah)")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih menu: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {
		case "1":
			ajukanPinjaman(reader)
		case "2":
			bayarCicilanBulanan(reader)
		case "3":
			tampilkanDataAdmin(reader)
		case "4":
			cekDataSendiri(reader)
		case "0":
			fmt.Println("Terima kasih telah menggunakan layanan kami!")
			return
		default:
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
		}
	}
}

func ajukanPinjaman(reader *bufio.Reader) {
	var nama string
	nameRegex := regexp.MustCompile(`^[A-Za-z ]+$`)
	for {
		fmt.Print("Nama Peminjam (huruf saja, ketik EXIT untuk batal): ")
		input, _ := reader.ReadString('\n')
		nama = strings.TrimSpace(input)
		if strings.EqualFold(nama, "EXIT") {
			return
		}
		if nama != "" && nameRegex.MatchString(nama) {
			break
		}
		fmt.Println("Nama hanya boleh berisi huruf dan tidak boleh kosong.")
	}

	var jumlah float64
	for {
		fmt.Print("Jumlah Pinjaman (gunakan titik untuk ribuan, contoh 1.000.000): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ReplaceAll(input, ".", ""))
		if strings.EqualFold(input, "EXIT") {
			return
		}
		var err error
		jumlah, err = strconv.ParseFloat(input, 64)
		if err == nil && jumlah > 0 {
			break
		}
		fmt.Println("Input jumlah tidak valid. Masukkan angka positif.")
	}

	var tenor int
	for {
		fmt.Print("Tenor (maksimal 12 bulan, ketik EXIT untuk batal): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if strings.EqualFold(input, "EXIT") {
			return
		}
		var err error
		tenor, err = strconv.Atoi(input)
		if err == nil && tenor > 0 && tenor <= 12 {
			break
		}
		fmt.Println("Input tenor tidak valid. Masukkan angka bulat positif maksimal 12.")
	}

	bunga := 0.05
	cicilanPerBulan := hitungCicilan(jumlah, tenor, bunga)
	pembayaran := make([]bool, tenor)

	p := Peminjam{
		Nama:              nama,
		JumlahPinjam:      jumlah + (jumlah * bunga),
		Tenor:             tenor,
		Bunga:             bunga,
		CicilanPerBulan:   cicilanPerBulan,
		PembayaranBulanan: pembayaran,
		HistoriPembayaran: []Pembayaran{},
	}

	daftarPeminjam = append(daftarPeminjam, p)
	fmt.Println("Pengajuan pinjaman berhasil!")
}

func bayarCicilanBulanan(reader *bufio.Reader) {
	fmt.Print("Masukkan nama peminjam (ketik EXIT untuk batal): ")
	nama, _ := reader.ReadString('\n')
	nama = strings.TrimSpace(nama)
	if strings.EqualFold(nama, "EXIT") {
		return
	}

	found := false
	for i, p := range daftarPeminjam {
		if strings.EqualFold(p.Nama, nama) {
			found = true
			fmt.Printf("Jumlah cicilan per bulan: Rp%.0f\n", p.CicilanPerBulan)

			fmt.Println("Status pembayaran:")
			for idx, paid := range p.PembayaranBulanan {
				status := "Belum"
				if paid {
					status = "Lunas"
				}
				fmt.Printf("  Bulan %d: Rp%.0f [%s]\n", idx+1, p.CicilanPerBulan, status)
			}

			var bulan int
			for {
				fmt.Print("Bayar untuk bulan ke (ketik 0 untuk batal): ")
				bulanStr, _ := reader.ReadString('\n')
				bulanStr = strings.TrimSpace(bulanStr)
				if bulanStr == "0" {
					return
				}
				var err error
				bulan, err = strconv.Atoi(bulanStr)
				if err == nil && bulan >= 1 && bulan <= p.Tenor {
					break
				}
				fmt.Println("Input bulan tidak valid. Masukkan angka yang sesuai.")
			}

			if p.PembayaranBulanan[bulan-1] {
				fmt.Println("Bulan ini sudah dibayar.")
			} else {
				p.JumlahPinjam -= p.CicilanPerBulan
				p.PembayaranBulanan[bulan-1] = true
				histori := Pembayaran{
					Bulan: bulan,
					Tanggal: time.Now().Format("02-01-2006"),
					JumlahBayar: p.CicilanPerBulan,
				}
				p.HistoriPembayaran = append(p.HistoriPembayaran, histori)
				daftarPeminjam[i] = p
				fmt.Println("Pembayaran diterima!")
				fmt.Printf("Sisa pinjaman Anda: Rp%.0f\n", p.JumlahPinjam)
			}
			break
		}
	}
	if !found {
		fmt.Println("Peminjam tidak ditemukan.")
	}
}

func tampilkanDataAdmin(reader *bufio.Reader) {
	fmt.Print("Masukkan password admin: ")
	password, _ := reader.ReadString('\n')
	password = strings.TrimSpace(password)

	if password != "123" {
		fmt.Println("Password salah!")
		return
	}

	fmt.Println("\n=== Monitoring Seluruh Data Peminjam ===")
	if len(daftarPeminjam) == 0 {
		fmt.Println("Belum ada data.")
	}
	for _, p := range daftarPeminjam {
		status := "Belum Lunas"
		if semuaSudahLunas(p.PembayaranBulanan) {
			status = "Lunas"
		}
		sisaBulan := 0
		for _, paid := range p.PembayaranBulanan {
			if !paid {
				sisaBulan++
			}
		}
		fmt.Printf("Nama: %s | Sisa Pinjaman: Rp%.0f | Sisa Tenor: %d bulan | Status: %s\n",
			p.Nama, p.JumlahPinjam, sisaBulan, status)
		if len(p.HistoriPembayaran) > 0 {
			fmt.Println("  Riwayat Pembayaran:")
			for _, h := range p.HistoriPembayaran {
				fmt.Printf("    Bulan %d - %s - Rp%.0f\n", h.Bulan, h.Tanggal, h.JumlahBayar)
			}
		}
	}
}

func cekDataSendiri(reader *bufio.Reader) {
	fmt.Print("Masukkan nama Anda: ")
	nama, _ := reader.ReadString('\n')
	nama = strings.TrimSpace(nama)

	found := false
	for _, p := range daftarPeminjam {
		if strings.EqualFold(p.Nama, nama) {
			found = true
			status := "Belum Lunas"
			if semuaSudahLunas(p.PembayaranBulanan) {
				status = "Lunas"
			}
			sisaBulan := 0
			for _, paid := range p.PembayaranBulanan {
				if !paid {
					sisaBulan++
				}
			}
			fmt.Println("\n=== Status Pinjaman Anda ===")
			fmt.Printf("Nama: %s\nSisa Pinjaman: Rp%.0f\nSisa Tenor: %d bulan\nStatus: %s\n",
				p.Nama, p.JumlahPinjam, sisaBulan, status)
			if len(p.HistoriPembayaran) > 0 {
				fmt.Println("  Riwayat Pembayaran:")
				for _, h := range p.HistoriPembayaran {
					fmt.Printf("    Bulan %d - %s - Rp%.0f\n", h.Bulan, h.Tanggal, h.JumlahBayar)
				}
			}
			return
		}
	}
	if !found {
		fmt.Println("Data tidak ditemukan.")
	}
}

func hitungCicilan(jumlah float64, tenor int, bunga float64) float64 {
	totalBunga := jumlah * bunga
	totalBayar := jumlah + totalBunga
	return totalBayar / float64(tenor)
}

func semuaSudahLunas(pembayaran []bool) bool {
	for _, paid := range pembayaran {
		if !paid {
			return false
		}
	}
	return true
}
