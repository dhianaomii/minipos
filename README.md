# MiniPOS — Mini Market Cashier

Aplikasi kasir sederhana berbasis terminal yang ditulis dalam Go. Program ini dikelola melalui `main.go` dan menyimpan data produk, stok, serta laporan penjualan selama program berjalan.

## Fitur

- Transaksi penjualan produk
- Pencarian produk berdasarkan kode
- Validasi stok dan jumlah pembelian
- Batas maksimal 5 jenis produk dalam satu keranjang
- Perhitungan diskon:
  - 5% untuk total belanja minimal Rp50.000
  - 10% untuk total belanja minimal Rp100.000
- Validasi uang pembayaran dan perhitungan kembalian
- Pembuatan ringkasan belanja dan struk
- Pembaruan stok setelah transaksi berhasil
- Laporan jumlah transaksi, pendapatan, barang terjual, dan sisa stok

## Produk Awal

| Kode | Nama Produk |   Harga | Stok |
| ---- | ----------- | ------: | ---: |
| P001 | Air Mineral | Rp5.000 |   20 |
| P002 | Roti        | Rp8.000 |   15 |
| P003 | Mi Instan   | Rp3.500 |   30 |

## Persyaratan

- Go versi 1.24.4 atau versi Go yang kompatibel

Periksa versi Go yang terpasang:

```bash
go version
```

## Menjalankan Program

Masuk ke direktori proyek, lalu jalankan:

```bash
go run main.go
```

Atau compile terlebih dahulu:

```bash
go build -o minipos.exe main.go
.\minipos.exe
```

## Cara Menggunakan

Program menampilkan menu utama berikut:

```text
2. Transaksi Baru
3. Laporan Penjualan
4. Keluar
```

> **Catatan untuk versi `main.go` saat ini:** kode transaksi baru sebenarnya dijalankan pada pilihan **1**, sedangkan menu utama menampilkan angka **2** untuk transaksi. Pilih **1** untuk memulai transaksi sampai daftar menu diperbaiki agar menu dan logika saling sinkron.

### Alur Transaksi

1. Pilih menu **1** untuk membuat transaksi baru.
2. Masukkan kode produk, seperti `P001`, `P002`, atau `P003`.
3. Masukkan jumlah barang yang ingin dibeli.
4. Ulangi untuk menambah jenis produk lain atau jawab `n` untuk selesai.
5. Periksa ringkasan belanja dan diskon yang diterapkan.
6. Masukkan uang pembayaran minimal sesuai total bayar.
7. Sistem memperbarui stok dan mencetak struk beserta kembalian.

### Melihat Laporan

Pilih menu **3** untuk menampilkan:

- Total transaksi berhasil
- Total pendapatan
- Total barang terjual
- Sisa stok setiap produk

Pilih menu **4** untuk keluar dari program.

## Catatan Implementasi

- Semua data bersifat in-memory; data stok dan laporan akan kembali ke nilai awal setelah program dihentikan.
- Program belum menggunakan database atau penyimpanan file.
- Program menggunakan variabel sederhana, `for`, `if/else`, dan `fmt.Scan` di dalam fungsi `main`.
- Variabel P004 dan P005 tersedia pada bagian keranjang, tetapi tidak memiliki data produk P004/P005 yang terdaftar.
- Kode menampilkan menu **2** untuk transaksi, tetapi menangani transaksi pada kondisi menu **1**. Sinkronisasi ini perlu diperbaiki pada versi berikutnya.

## Struktur Proyek

```text
UAS - MiniPOS/
├── main.go       # Logika aplikasi MiniPOS
├── go.mod        # Konfigurasi module Go
└── README.md     # Dokumentasi penggunaan
```

## License

Gunakan untuk pembelajaran atau tugas akademik.
