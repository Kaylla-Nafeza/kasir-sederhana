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

// PROGRAM KasirSederhana
// KAMUS
//    Barang : record { nama : string, harga : integer, jumlah : integer }
//    belanja : array of Barang
//    nama : string
//    harga, jumlah, subtotal, total, bayar, kembalian : integer
// ALGORITMA
//    belanja <- daftar kosong
//    while true do
//        input(nama)
//        if nama = "" then
//            lanjut ke iterasi berikutnya
//        endif
//        if lowercase(nama) = "selesai" then
//            break
//        endif
//        while true do
//            input(harga)
//            if harga berupa angka and harga >= 0 then
//                break
//            endif
//            output("Harga harus berupa angka.")
//        endwhile
//        while true do
//            input(jumlah)
//            if jumlah berupa angka and jumlah > 0 then
//                break
//            endif
//            output("Jumlah minimal 1.")
//        endwhile
//        belanja <- belanja + Barang(nama, harga, jumlah)
//    endwhile
//    if panjang(belanja) = 0 then
//        output("Belum ada barang yang dibeli.")
//        stop
//    endif
//    total <- 0
//    output("--- Struk ---")
//    for each item in belanja do
//        subtotal <- item.harga * item.jumlah
//        total <- total + subtotal
//        output(item.nama, item.jumlah, item.harga, subtotal)
//    endfor
//    output("Total: Rp", total)
//    while true do
//        input(bayar)
//        if bayar < total then
//            output("Uang tidak cukup.")
//        else
//            kembalian <- bayar - total
//            output("Kembalian: Rp", kembalian)
//            break
//        endif
//    endwhile
// ENDPROGRAM
