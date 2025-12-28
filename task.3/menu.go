package Task3

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Menu() {
	reader := bufio.NewReader(os.Stdin)
	manager := NewUserManager()

	for {
	    fmt.Println("\n=== Sistem Manajemen User ===")
	    fmt.Println("1. Tambah User")
	    fmt.Println("2. Cari User berdasarkan ID")
	    fmt.Println("0. Keluar")
	    fmt.Print("Pilih menu: ")

		menuChoice, err := readMenuChoice(reader)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		switch menuChoice {
		case 1:
			addUser(reader, manager)
		case 2:
			findUser(reader, manager)
		case 0:
			fmt.Println("Keluar dari program...")
			return
		default:
			fmt.Println("Menu tidak valid")
		}
	}
}



func readMenuChoice(reader *bufio.Reader) (int, error) {
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	choice, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("menu harus berupa angka")
	}

	return choice, nil
}
// add users
func addUser(reader *bufio.Reader, manager *UserManager) {
	id, err := inputInteger(reader, "Masukkan ID: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	name := inputString(reader, "Masukkan Nama: ")

	err = manager.AddUser(&User{
		ID:   id,
		Name: name,
	})

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("User berhasil ditambahkan")
}

// find users
func findUser(reader *bufio.Reader, manager *UserManager) {
	id, err := inputInteger(reader, "Masukkan ID User: ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	user, err := manager.GetUserByID(id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("User ditemukan → ID: %d | Nama: %s\n", user.ID, user.Name)
}
