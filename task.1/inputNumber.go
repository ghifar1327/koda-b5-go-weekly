package task1

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func InputNumber() {
	reader := bufio.NewReader(os.Stdin)
	var numbers []int

	for {
		fmt.Print("Masukkan angka: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Input harus berupa angka")
			continue
		}

		numbers = append(numbers, num)

		fmt.Print("Mau input lagi? (y/n): ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(strings.ToLower(choice))

		switch choice {
		case "y":
			continue
		case "n":
			processNumber(numbers)
			return
		default:
			fmt.Println("Input tidak sesuai, silakan jawab y atau n")
		}
	}
}
