/*
PSEUDOCODE PROGRAM KASIR SEDERHANA

DEKLARASI:
    struct Barang
        nama   : string
        harga  : integer
        jumlah : integer
    belanja : array of Barang
    total, bayar, kembalian : integer

ALGORITMA:
    MULAI
    belanja <- daftar kosong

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

    total <- 0
    OUTPUT "--- Struk ---"
    UNTUK SETIAP item DI belanja
        subtotal <- item.harga x item.jumlah
        total <- total + subtotal
        OUTPUT item.nama, item.jumlah, item.harga, subtotal
    AKHIR UNTUK
    OUTPUT "Total: ", total

    ULANGI
        INPUT bayar
        JIKA bayar bukan angka ATAU bayar < total MAKA
            OUTPUT "Uang tidak cukup."
        AKHIR JIKA
    SAMPAI bayar >= total

    kembalian <- bayar - total
    OUTPUT "Kembalian: ", kembalian
    SELESAI
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type barang struct {
	nama   string
	harga  int
	jumlah int
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var belanja []barang

	for {
		fmt.Print("Nama barang (ketik selesai jika sudah): ")
		if !scanner.Scan() {
			break
		}
		nama := strings.TrimSpace(scanner.Text())
		if nama == "" {
			continue
		}
		if strings.ToLower(nama) == "selesai" {
			break
		}

		var harga int
		for {
			fmt.Print("Harga: ")
			if !scanner.Scan() {
				return
			}
			val, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err == nil && val >= 0 {
				harga = val
				break
			}
			fmt.Println("Harga harus berupa angka.")
		}

		var jumlah int
		for {
			fmt.Print("Jumlah: ")
			if !scanner.Scan() {
				return
			}
			val, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if err == nil && val > 0 {
				jumlah = val
				break
			}
			fmt.Println("Jumlah minimal 1.")
		}

		belanja = append(belanja, barang{nama, harga, jumlah})
	}

	if len(belanja) == 0 {
		fmt.Println("Belum ada barang yang dibeli.")
		return
	}

	total := 0
	fmt.Println("\n--- Struk ---")
	for _, item := range belanja {
		sub := item.harga * item.jumlah
		total += sub
		fmt.Printf("%s (%dx Rp%d) = Rp%d\n", item.nama, item.jumlah, item.harga, sub)
	}
	fmt.Printf("Total: Rp%d\n", total)

	for {
		fmt.Print("Uang bayar: ")
		if !scanner.Scan() {
			return
		}
		bayar, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil || bayar < total {
			fmt.Println("Uang tidak cukup.")
			continue
		}
		fmt.Printf("Kembalian: Rp%d\n", bayar-total)
		break
	}
}
