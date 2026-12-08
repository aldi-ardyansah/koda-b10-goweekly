package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sync"

	"github.com/aldi-ardyansah/koda-b10-goweekly/internal/goweekly1"
	"github.com/aldi-ardyansah/koda-b10-goweekly/internal/goweekly2"
	"github.com/aldi-ardyansah/koda-b10-goweekly/internal/goweekly3"
	"github.com/aldi-ardyansah/koda-b10-goweekly/internal/goweekly4"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Pilih Menu:")
		fmt.Println("1. Membuat Fungsi Bernama ProcessNum yang Digunakan untuk Menangani Suatu Daftar Angka")
		fmt.Println("2. Menyimulasikan Pengambilan Response dari Beberapa URL Secara Konkuren")
		fmt.Println("3. Membuat Sistem Manajemen Inventori Barang Sederhana")
		fmt.Println("4. Membuat Interface yang Digunakan untuk Template bagi Bentuk-Bentuk Bangun Ruang")
		fmt.Println("0. Keluar")
		fmt.Print("Pilih Opsi: ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(os.Stderr, "Input Error: %v\n", err)
			}
			return
		}

		choice := scanner.Text()
		fmt.Println()

		switch choice {
		case "1":
			numbers := []int{1, 2, 3, 4, 5}

			err := goweekly1.ProcessNum(numbers, func(num int) int {
				return num * 2
			})

			if err != nil {
				fmt.Println("Error:", err)
			}

		case "2":
			urls := []string{
				"https://google.com",
				"https://facebook.com",
				"https://github.com",
				"https://instagram.com",
				"https://stackoverflow.com",
			}

			results := make(chan string)

			var wg sync.WaitGroup
			var receiverWg sync.WaitGroup

			receiverWg.Add(1)

			go func() {
				defer receiverWg.Done()

				for result := range results {
					log.Println(result)
				}
			}()

			for _, url := range urls {
				wg.Add(1)

				go func(url string) {
					defer wg.Done()
					goweekly2.WebFetcher(url, results)
				}(url)
			}

			wg.Wait()

			close(results)

			receiverWg.Wait()

		case "3":
			inventory := goweekly3.NewInventoryManager()

			items := []*goweekly3.Item{
				{
					ID:    "BRG001",
					Name:  "Keyboard",
					Stock: 10,
				},
				{
					ID:    "BRG002",
					Name:  "Mouse",
					Stock: 15,
				},
				{
					ID:    "BRG003",
					Name:  "Monitor",
					Stock: 5,
				},
			}

			for _, item := range items {
				if err := inventory.AddItem(item); err != nil {
					fmt.Println("Error:", err)
				} else {
					fmt.Println("Barang berhasil ditambahkan:", item.Name)
				}
			}

			duplicate := &goweekly3.Item{
				ID:    "BRG001",
				Name:  "Mechanical Keyboard",
				Stock: 20,
			}

			if err := inventory.AddItem(duplicate); err != nil {
				fmt.Println("Error:", err)
			}

			fmt.Println("\nMencari Barang:")

			item, err := inventory.GetItem("BRG002")
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("ID: %s | Nama: %s | Stock: %d\n",
					item.ID, item.Name, item.Stock)
			}

			item, err = inventory.GetItem("BRG999")
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("ID: %s | Nama: %s | Stock: %d\n",
					item.ID, item.Name, item.Stock)
			}

		case "4":
			shapes := []goweekly4.Shape{
				goweekly4.Tube{
					Radius: 7,
					Height: 10,
				},
				goweekly4.Cube{
					Side: 5,
				},
				goweekly4.Tube{
					Radius: 3,
					Height: 8,
				},
				goweekly4.Cube{
					Side: 10,
				},
			}

			goweekly4.Calculator(shapes)

		case "0":
			fmt.Println("Terima Kasih!")
			return

		default:
			fmt.Println("Pilihan Salah! Pilih Nomor 1, 2, 3, 4 atau 0.")
		}

		fmt.Println()
	}
}
