# Program Kasir Sederhana Berbasis Go

Tugas Proyek Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)
Program Studi S1 Teknologi Informasi

## Deskripsi Singkat
Aplikasi kasir sederhana berbasis antarmuka command line (terminal) yang dibuat menggunakan bahasa pemrograman Go. Program ini menerapkan konsep dasar pemrograman seperti:
- Tipe data (integer, string)
- Struct dan slice (daftar belanja)
- Percabangan (if, else)
- Perulangan (for loop)
- Operasi aritmatika
- Validasi input pengguna

## Fitur Program
1. Input data barang secara berulang (nama, harga, dan jumlah) sampai pengguna mengetik "selesai".
2. Validasi harga barang (harus berupa angka dan tidak boleh negatif).
3. Validasi jumlah barang (minimal 1).
4. Perhitungan subtotal tiap barang dan total belanja secara otomatis.
5. Pencetakan struk belanja yang berisi rincian barang, jumlah, harga satuan, dan subtotal.
6. Validasi uang pembayaran (tidak boleh kurang dari total belanja).
7. Perhitungan uang kembalian secara otomatis.
8. Pesan pemberitahuan apabila belum ada barang yang dibeli.

## Contoh Keluaran
```
--- Struk ---
Indomie Goreng (2x Rp5000) = Rp10000
Total: Rp10000
Uang bayar: 20000
Kembalian: Rp10000
```

## Cara Menjalankan Program
Pastikan Go sudah terinstal pada komputer Anda, kemudian jalankan:
```bash
go run kasirsederhana.go
```
