package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	printBanner()

	if !confirmOperation() {
		fmt.Println("Operasi dibatalkan")
		return
	}

	hash := getHashInput()
	wordlist := loadWordlist("worldlist.txt")

	result := crackBcrypt(hash, wordlist)

	if result != "" {
		fmt.Printf("\nHasil Decode Bcrypt: %s\n", result)
	} else {
		fmt.Println("\nHash tidak berhasil didecode dengan wordlist yang diberikan")
	}
}

func printBanner() {
	fmt.Println()
	fmt.Println("=============================   Welcome To Tot-bcrypt       ===========================")
	fmt.Println("=   ████████╗ ██████╗ ████████╗   ██████╗  ██████╗██████╗ ██╗   ██╗██████╗ ████████╗  =")
	fmt.Println("=   ╚══██╔══╝██╔═══██╗╚══██╔══╝   ██╔══██╗██╔════╝██╔══██╗╚██╗ ██╔╝██╔══██╗╚══██╔══╝  =")
	fmt.Println("=      ██║   ██║   ██║   ██║█████╗██████╔╝██║     ██████╔╝ ╚████╔╝ ██████╔╝   ██║     =")
	fmt.Println("=      ██║   ██║   ██║   ██║╚════╝██╔══██╗██║     ██╔══██╗  ╚██╔╝  ██╔═══╝    ██║     =")
	fmt.Println("=      ██║   ╚██████╔╝   ██║      ██████╔╝╚██████╗██║  ██║   ██║   ██║        ██║     =")
	fmt.Println("=      ╚═╝    ╚═════╝    ╚═╝      ╚═════╝  ╚═════╝╚═╝  ╚═╝   ╚═╝   ╚═╝        ╚═╝     =")
	fmt.Println("============================= https://gagaltotal.github.io/ ===========================")
	fmt.Println()
}

func confirmOperation() bool {
	fmt.Print("Decode bcrypt nya bro? ketik (y) untuk melanjutkan decode: ")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	return strings.ToLower(input) == "y"
}

func getHashInput() string {
	fmt.Print("Masukan hash bcrypt: ")

	reader := bufio.NewReader(os.Stdin)
	hash, _ := reader.ReadString('\n')

	return strings.TrimSpace(hash)
}

func loadWordlist(filename string) []string {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Printf("Error membuka file %s: %v\n", filename, err)
		os.Exit(1)
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		words = append(words, strings.TrimSpace(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error membaca file: %v\n", err)
		os.Exit(1)
	}

	return words
}

func crackBcrypt(hash string, wordlist []string) string {
	total := len(wordlist)
	startTime := time.Now()

	for i, word := range wordlist {
		// Tampilkan progress
		if i%100 == 0 || i == total-1 {
			progress := float64(i+1) / float64(total) * 100
			elapsed := time.Since(startTime)
			fmt.Printf("\rProgress: %.2f%% (%d/%d) - Elapsed: %v", progress, i+1, total, elapsed.Round(time.Second))
		}

		// Cek apakah password cocok
		err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(word))
		if err == nil {
			fmt.Printf("\nPassword ditemukan setelah %d percobaan\n", i+1)
			return word
		}
	}

	fmt.Println()
	return ""
}
