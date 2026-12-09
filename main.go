package main

import "fmt"

func main() {
	// 1. DATA PRODUK
	var nama1 string = "Air Mineral"
	var harga1 int = 5000
	var stok1 int = 20

	var nama2 string = "Roti"
	var harga2 int = 8000
	var stok2 int = 15

	var nama3 string = "Mi Instan"
	var harga3 int = 3500
	var stok3 int = 30

	// 2. DATA LAPORAN PENJUALAN
	var totalTransaksi int = 0
	var totalPendapatan int = 0
	var totalBarangTerjual int = 0

	// 3. MENU UTAMA
	var menu int
	var keluar bool = false

	for keluar == false {
		fmt.Println("\n========================================")
		fmt.Println("              MINIPOS SYSTEM")
		fmt.Println("           MINI MARKET CASHIER")
		fmt.Println("========================================")
		// fmt.Println("1. Daftar Produk")
		fmt.Println("2. Transaksi Baru")
		fmt.Println("3. Laporan Penjualan")
		fmt.Println("4. Keluar")
		fmt.Println("========================================")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&menu)

		// MENU 1: DAFTAR PRODUK
		if menu == 1 {
			// Variabel keranjang
			var jumlah1 int = 0
			var jumlah2 int = 0
			var jumlah3 int = 0
			var jumlah4 int = 0
			var jumlah5 int = 0

			var lanjutBelanja string = "y"
			var jumlahJenis int = 0

			fmt.Println("\n========================================")
			fmt.Println("              TRANSAKSI BARU")
			fmt.Println("========================================")

			// Perulangan input produk
			for lanjutBelanja == "y" {

				// Menampilkan produk
				fmt.Println("\nDAFTAR PRODUK")
				fmt.Println("P001 -", nama1, "| Rp", harga1, "| Stok:", stok1)
				fmt.Println("P002 -", nama2, "| Rp", harga2, "| Stok:", stok2)
				fmt.Println("P003 -", nama3, "| Rp", harga3, "| Stok:", stok3)

				// Input kode produk
				var kodeProduk string
				var jumlahBeli int

				fmt.Print("\nMasukkan kode produk: ")
				fmt.Scan(&kodeProduk)

				// Variabel produk yang dipilih
				var namaDipilih string = ""
				var hargaDipilih int = 0
				var stokDipilih int = 0
				var jumlahKeranjang int = 0
				var valid bool = false

				// Validasi kode produk
				if kodeProduk == "P001" {
					namaDipilih = nama1
					hargaDipilih = harga1
					stokDipilih = stok1
					jumlahKeranjang = jumlah1
					valid = true
				} else if kodeProduk == "P002" {
					namaDipilih = nama2
					hargaDipilih = harga2
					stokDipilih = stok2
					jumlahKeranjang = jumlah2
					valid = true
				} else if kodeProduk == "P003" {
					namaDipilih = nama3
					hargaDipilih = harga3
					stokDipilih = stok3
					jumlahKeranjang = jumlah3
					valid = true
				}

				// Jika kode produk valid
				if valid == true {
					fmt.Println("Produk:", namaDipilih)
					fmt.Println("Harga: Rp", hargaDipilih)
					fmt.Print("Masukkan jumlah beli: ")
					fmt.Scan(&jumlahBeli)

					// Validasi jumlah pembelian
					if jumlahBeli > 0 {
						// Memastikan stok mencukupi
						if jumlahBeli <= stokDipilih-jumlahKeranjang {
							// Memastikan maksimal 5 jenis produk
							if jumlahKeranjang == 0 && jumlahJenis >= 5 {
								fmt.Println("Keranjang sudah mencapai batas 5 jenis produk.")
							} else {
								// Menambahkan jumlah ke keranjang
								if kodeProduk == "P001" {
									jumlah1 = jumlah1 + jumlahBeli
								} else if kodeProduk == "P002" {
									jumlah2 = jumlah2 + jumlahBeli
								} else if kodeProduk == "P003" {
									jumlah3 = jumlah3 + jumlahBeli
								} else if kodeProduk == "P004" {
									jumlah4 = jumlah4 + jumlahBeli
								} else if kodeProduk == "P005" {
									jumlah5 = jumlah5 + jumlahBeli
								}
								if jumlahKeranjang == 0 {
									jumlahJenis = jumlahJenis + 1
								}
								fmt.Println("Produk berhasil ditambahkan ke keranjang.")
							}
						} else {
							fmt.Println("Stok tidak mencukupi!")
							fmt.Println("Stok tersedia:", stokDipilih-jumlahKeranjang)
						}
					} else {
						fmt.Println("Jumlah pembelian harus lebih dari 0.")
					}
				} else {
					fmt.Println("Kode produk tidak ditemukan!")
				}

				// Menanyakan penambahan produk
				fmt.Print("\nTambah produk lagi? (y/n): ")
				fmt.Scan(&lanjutBelanja)

				if lanjutBelanja != "y" && lanjutBelanja != "n" {
					fmt.Println("Pilihan tidak valid. Transaksi dihentikan.")
					lanjutBelanja = "n"
				}
			}

			// PERHITUNGAN TOTAL BELANJA
			var subtotal1 int = harga1 * jumlah1
			var subtotal2 int = harga2 * jumlah2
			var subtotal3 int = harga3 * jumlah3
			
			var totalBelanja int = subtotal1 + subtotal2 + subtotal3

			if totalBelanja == 0 {
				fmt.Println("\nTransaksi dibatalkan karena tidak ada barang yang dibeli.")
			} else {
				// PERHITUNGAN DISKON
				var diskon int = 0
				var persentaseDiskon int = 0

				if totalBelanja >= 100000 {
					persentaseDiskon = 10
				} else if totalBelanja >= 50000 {
					persentaseDiskon = 5
				}
				diskon = totalBelanja * persentaseDiskon / 100
				var totalBayar int = totalBelanja - diskon

				// PEMBAYARAN
				fmt.Println("\n========================================")
				fmt.Println("             RINGKASAN BELANJA")
				fmt.Println("========================================")

				if jumlah1 > 0 {
					fmt.Println(nama1, "|", jumlah1, "x Rp", harga1, "= Rp", subtotal1)
				}
				if jumlah2 > 0 {
					fmt.Println(nama2, "|", jumlah2, "x Rp", harga2, "= Rp", subtotal2)
				}
				if jumlah3 > 0 {
					fmt.Println(nama3, "|", jumlah3, "x Rp", harga3, "= Rp", subtotal3)
				}

				fmt.Println("----------------------------------------")
				fmt.Println("Total Belanja : Rp", totalBelanja)
				fmt.Println("Diskon        :", persentaseDiskon, "%")
				fmt.Println("Potongan      : Rp", diskon)
				fmt.Println("Total Bayar   : Rp", totalBayar)

				var uangDiterima int
				var pembayaranBerhasil bool = false

				// Perulangan pembayaran
				for pembayaranBerhasil == false {
					fmt.Print("\nMasukkan uang pembayaran: Rp ")
					fmt.Scan(&uangDiterima)

					if uangDiterima >= totalBayar {
						pembayaranBerhasil = true
					} else {
						fmt.Println("Uang pembayaran kurang!")
						fmt.Println("Kekurangan: Rp", totalBayar-uangDiterima)
						fmt.Println("Silakan masukkan pembayaran kembali.")
					}
				}

				var kembalian int = uangDiterima - totalBayar

				// UPDATE STOK DAN LAPORAN
				stok1 = stok1 - jumlah1
				stok2 = stok2 - jumlah2
				stok3 = stok3 - jumlah3
				
				totalTransaksi = totalTransaksi + 1
				totalPendapatan = totalPendapatan + totalBayar
				totalBarangTerjual = totalBarangTerjual + jumlah1 + jumlah2 + jumlah3 + jumlah4 + jumlah5

				// CETAK STRUK
				fmt.Println("\n========================================")
				fmt.Println("             MINIPOS RECEIPT")
				fmt.Println("========================================")
				fmt.Println("           TRANSAKSI BERHASIL")
				fmt.Println("----------------------------------------")

				if jumlah1 > 0 {
					fmt.Println(nama1, "|", jumlah1, "x Rp", harga1, "= Rp", subtotal1)
				}
				if jumlah2 > 0 {
					fmt.Println(nama2, "|", jumlah2, "x Rp", harga2, "= Rp", subtotal2)
				}
				if jumlah3 > 0 {
					fmt.Println(nama3, "|", jumlah3, "x Rp", harga3, "= Rp", subtotal3)
				}

				fmt.Println("----------------------------------------")
				fmt.Println("Total Belanja : Rp", totalBelanja)
				fmt.Println("Diskon        : Rp", diskon)
				fmt.Println("Total Bayar   : Rp", totalBayar)
				fmt.Println("Uang Diterima : Rp", uangDiterima)
				fmt.Println("Kembalian     : Rp", kembalian)
				fmt.Println("========================================")
				fmt.Println("       TERIMA KASIH TELAH BERBELANJA")
				fmt.Println("========================================")
			}
		// MENU 3: LAPORAN PENJUALAN
		} else if menu == 3 {
			fmt.Println("\n========================================")
			fmt.Println("           LAPORAN PENJUALAN")
			fmt.Println("========================================")
			fmt.Println("Total Transaksi    :", totalTransaksi)
			fmt.Println("Total Pendapatan   : Rp", totalPendapatan)
			fmt.Println("Total Barang Terjual:", totalBarangTerjual)
			fmt.Println("----------------------------------------")
			fmt.Println("Sisa Stok Produk:")
			fmt.Println(nama1, ":", stok1)
			fmt.Println(nama2, ":", stok2)
			fmt.Println(nama3, ":", stok3)
			fmt.Println("========================================")

		// MENU 4: KELUAR
		} else if menu == 4 {
			keluar = true
			fmt.Println("\nTerima kasih telah menggunakan MiniPOS!")
		} else {
			fmt.Println("\nPilihan menu tidak valid!")
		}
	}
}