# Pseudocode Program Kasir Sederhana

```
DEKLARASI:
    struct Barang
        nama   : string
        harga  : integer
        jumlah : integer
    belanja : array of Barang
    total, bayar, kembalian : integer

ALGORITMA:
    MULAI
    belanja ← daftar kosong

    ULANGI
        INPUT nama
        JIKA nama = "" MAKA lanjut ke iterasi berikutnya
        JIKA nama = "selesai" (tidak peka huruf besar/kecil) MAKA keluar perulangan

        ULANGI
            INPUT harga
        SAMPAI harga berupa angka DAN harga >= 0
        JIKA input berakhir MAKA SELESAI

        ULANGI
            INPUT jumlah
        SAMPAI jumlah berupa angka DAN jumlah > 0
        JIKA input berakhir MAKA SELESAI

        tambahkan Barang{nama, harga, jumlah} ke belanja
    SAMPAI pengguna selesai memasukkan barang

    JIKA belanja kosong MAKA
        OUTPUT "Belum ada barang yang dibeli."
        SELESAI
    AKHIR JIKA

    total ← 0
    OUTPUT "--- Struk ---"
    UNTUK SETIAP item DI belanja
        subtotal ← item.harga × item.jumlah
        total ← total + subtotal
        OUTPUT item.nama, item.jumlah, item.harga, subtotal
    AKHIR UNTUK
    OUTPUT "Total: ", total

    ULANGI
        INPUT bayar
        JIKA bayar bukan angka ATAU bayar < total MAKA
            OUTPUT "Uang tidak cukup."
        AKHIR JIKA
    SAMPAI bayar >= total

    kembalian ← bayar − total
    OUTPUT "Kembalian: ", kembalian
    SELESAI
```
