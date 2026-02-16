package handler

import (
	"fmt"
	"os"
	"strconv"

	"koda-b6-golang/model"
	"koda-b6-golang/util"
)

func Start(products []model.Product) {
	var cart []model.Product

	for {
		showMenu()

		input := util.ReadInput()

		switch input {

		case "1":
			showCategories(products, &cart)

		case "2":
			showCart(&cart)

		case "0":
			fmt.Println("Terima kasih sudah memesan di Kopi Tuku!")
			return

		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}
func showMenu() {
	defer func() {
		fmt.Println("\n0. Keluar")
		fmt.Print("\nPilih menu: ")
	}()
	fmt.Println("===== Kopi Tuku =====")
	fmt.Println("\n1. Menu")
	fmt.Println("2. Keranjang")
}
func showCategories(products []model.Product, cart *[]model.Product) {
	categoriesMap := make(map[string]bool)
	var categories []string

	fmt.Println("\n===== Kategori Produk =====")
	for _, p := range products {
		if !categoriesMap[p.Kategori] {
			categoriesMap[p.Kategori] = true
			categories = append(categories, p.Kategori)
		}
	}

	for {
		fmt.Println("\nPilih kategori:")
		for i, c := range categories {
			fmt.Printf("%d. %s\n", i+1, c)
		}
		fmt.Println("0. Kembali")
		fmt.Print("Pilih nomor kategori: ")
		input := util.ReadInput()

		if input == "0" {
			return
		}

		num, err := strconv.Atoi(input)
		if err != nil || num < 1 || num > len(categories) {
			fmt.Println("Nomor tidak valid!")
			continue
		}

		kategori := categories[num-1]
		showProductsByCategory(products, kategori, cart)
	}
}
func showProductsByCategory(products []model.Product, kategori string, cart *[]model.Product) {
	var filtered []model.Product

	for _, p := range products {
		if p.Kategori == kategori {
			filtered = append(filtered, p)
		}
	}
	if len(filtered) == 0 {
		fmt.Println("Kategori tidak ditemukan.")
		return
	}

	for {
		fmt.Println("\n=== Menu", kategori, "===")
		for _, p := range filtered {
			fmt.Printf("%d. %s - Rp%d\n", p.ID, p.NamaProduk, p.Harga)
		}

		fmt.Println("0. Kembali")
		fmt.Print("Pilih ID untuk tambah ke keranjang: ")

		input := util.ReadInput()

		if input == "0" {
			return
		}

		id, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("ID harus angka!")
			continue
		}

		for _, p := range filtered {
			if p.ID == id {
				*cart = append(*cart, p)
				fmt.Println("Ditambahkan ke keranjang")
				showCart(cart)
			}
		}

		fmt.Println("Produk tidak ditemukan.")
	}
}
func showCart(cart *[]model.Product) {
	if len(*cart) == 0 {
		fmt.Println("\nKeranjang kosong.")
		return
	}
	for {
		fmt.Println("\n===== Keranjang Anda =====")
		total := 0
		for i, p := range *cart {
			fmt.Printf("%d. %s - Rp%d\n", i+1, p.NamaProduk, p.Harga)
			total += p.Harga
		}
		fmt.Printf("Total: Rp%d\n", total)

		fmt.Println("1. Checkout")
		fmt.Println("0. Kembali")
		fmt.Print("Pilih menu: ")

		input := util.ReadInput()

		switch input {
		case "1":
			total := 0
			for _, p := range *cart {
				total += p.Harga
			}
			printReceipt(*cart, total)
			fmt.Println("Terima kasih sudah memesan di Kopi Tuku!")
			os.Exit(0)
		case "0":
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}

}
func printReceipt(cart []model.Product, total int) {
	fmt.Println("\n===== Struk Pembelian =====")
	for i, p := range cart {
		fmt.Printf("%d. %s - Rp%d\n", i+1, p.NamaProduk, p.Harga)
	}
	fmt.Printf("Total: Rp%d\n", total)
}
