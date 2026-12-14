package main

import "fmt"

func main() {
	var nama1 string = "Air Mineral"
	var harga1 int = 5000
	var stok1 int = 20

	var nama2 string = "Roti"
	var harga2 int = 8000
	var stok2 int = 15

	var nama3 string = "Mi Instan"
	var harga3 int = 3500
	var stok3 int = 30

	var totalTransaksi int = 0
	var totalPendapatan int = 0
	var totalBarangTerjual int = 0

	var menu int
	var keluar bool = false

	for keluar == false {
		fmt.Println("\n========================================")
		fmt.Println("              MINIPOS SYSTEM")
		fmt.Println("         MINI MARKET POINT OF SALE")
		fmt.Println("========================================")
		fmt.Println("[1] Daftar Produk")
		fmt.Println("[2] Transaksi Baru")
		fmt.Println("[3] Laporan Penjualan")
		fmt.Println("[4] Keluar")
		fmt.Println("========================================")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&menu)

		if menu == 1 {
			fmt.Println("\n========================================")
			fmt.Println("               DAFTAR PRODUK")
			fmt.Println("========================================")
			fmt.Println("Kode   Nama Produk       Harga       Stok")
			fmt.Println("----------------------------------------")
			fmt.Println("P001  ", nama1, "     Rp", harga1, "     ", stok1)
			fmt.Println("P002  ", nama2, "            Rp", harga2, "     ", stok2)
			fmt.Println("P003  ", nama3, "       Rp", harga3, "     ", stok3)
			fmt.Println("========================================")

		} else if menu == 2 {
			var jumlah1 int = 0
			var jumlah2 int = 0
			var jumlah3 int = 0

			var lanjutBelanja string = "y"

			fmt.Println("\n========================================")
			fmt.Println("               TRANSAKSI BARU")
			fmt.Println("========================================")

			for lanjutBelanja == "y" || lanjutBelanja == "Y" {
				fmt.Println("\nDAFTAR PRODUK")
				fmt.Println("P001 -", nama1, "| Rp", harga1, "| Stok:", stok1)
				fmt.Println("P002 -", nama2, "| Rp", harga2, "| Stok:", stok2)
				fmt.Println("P003 -", nama3, "| Rp", harga3, "| Stok:", stok3)

				var kodeProduk string
				var jumlahBeli int

				fmt.Print("\nMasukkan kode produk: ")
				fmt.Scan(&kodeProduk)

				var namaDipilih string = ""
				var hargaDipilih int = 0
				var stokDipilih int = 0
				var jumlahKeranjang int = 0
				var valid bool = false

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

				if valid == true {
					fmt.Println("Produk:", namaDipilih)
					fmt.Println("Harga: Rp", hargaDipilih)
					fmt.Print("Masukkan jumlah beli: ")
					fmt.Scan(&jumlahBeli)

					if jumlahBeli > 0 {
						if jumlahBeli <= stokDipilih-jumlahKeranjang {
							if kodeProduk == "P001" {
								jumlah1 = jumlah1 + jumlahBeli

							} else if kodeProduk == "P002" {
								jumlah2 = jumlah2 + jumlahBeli

							} else if kodeProduk == "P003" {
								jumlah3 = jumlah3 + jumlahBeli
							}

							fmt.Println("Produk berhasil ditambahkan ke keranjang.")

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

				fmt.Print("\nTambah produk lagi? (y/n): ")
				fmt.Scan(&lanjutBelanja)

				if (lanjutBelanja != "y" && lanjutBelanja != "Y") &&
					(lanjutBelanja != "n" && lanjutBelanja != "N") {
					fmt.Println("Pilihan tidak valid. Transaksi dihentikan.")
					lanjutBelanja = "n"
				}
			}

			var subtotal1 int = harga1 * jumlah1
			var subtotal2 int = harga2 * jumlah2
			var subtotal3 int = harga3 * jumlah3

			var totalBelanja int = subtotal1 + subtotal2 + subtotal3

			if totalBelanja == 0 {
				fmt.Println("\nTransaksi dibatalkan karena tidak ada barang yang dibeli.")
			} else {
				var diskon float64 = 0
				var persentaseDiskon float64 = 0

				if totalBelanja >= 100000 {
					persentaseDiskon = 0.10

				} else if totalBelanja >= 50000 {
					persentaseDiskon = 0.05
				}

				diskon = float64(totalBelanja) * persentaseDiskon

				var potongan int = int(diskon)
				var totalBayar int = totalBelanja - potongan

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
				fmt.Println("Total Belanja :", "Rp", totalBelanja)
				fmt.Println("Diskon        :", persentaseDiskon*100, "%")
				fmt.Println("Potongan      :", "Rp", potongan)
				fmt.Println("Total Bayar   :", "Rp", totalBayar)

				var uangDiterima int
				var pembayaranBerhasil bool = false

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

				stok1 = stok1 - jumlah1
				stok2 = stok2 - jumlah2
				stok3 = stok3 - jumlah3

				totalTransaksi = totalTransaksi + 1
				totalPendapatan = totalPendapatan + totalBayar
				totalBarangTerjual = totalBarangTerjual + jumlah1 + jumlah2 + jumlah3

				var statusTransaksi rune = 'S'

				fmt.Println("\n========================================")
				fmt.Println("              MINIPOS RECEIPT")
				fmt.Println("========================================")
				fmt.Println("Status Transaksi:", string(statusTransaksi))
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
				fmt.Println("Total Belanja :", "Rp", totalBelanja)
				fmt.Println("Diskon        :", "Rp", potongan)
				fmt.Println("Total Bayar   :", "Rp", totalBayar)
				fmt.Println("Uang Diterima :", "Rp", uangDiterima)
				fmt.Println("Kembalian     :", "Rp", kembalian)
				fmt.Println("========================================")
				fmt.Println("       TERIMA KASIH TELAH BERBELANJA")
				fmt.Println("========================================")
			}

			// MENU 3: LAPORAN PENJUALAN
		} else if menu == 3 {
			fmt.Println("\n========================================")
			fmt.Println("            LAPORAN PENJUALAN")
			fmt.Println("========================================")
			fmt.Println("Total Transaksi     :", totalTransaksi)
			fmt.Println("Total Pendapatan    : Rp", totalPendapatan)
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
