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
