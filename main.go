package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	task1 "github.com/ghifar1327/koda-b5-go-weekly/task.1"
	task2 "github.com/ghifar1327/koda-b5-go-weekly/task.2"
	Task3 "github.com/ghifar1327/koda-b5-go-weekly/task.3"
	task4 "github.com/ghifar1327/koda-b5-go-weekly/task4"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("========= Menu ========")
		fmt.Println("1. Task 1")
		fmt.Println("2. Task 2")
		fmt.Println("3. Task 3")
		fmt.Println("4. Task 4")
		fmt.Println("0. Exit")
		fmt.Print("Pilih menu: ")

		scanner.Scan()
		choose := strings.TrimSpace(scanner.Text())

		switch choose {
		case "1":
			task1.InputNumber()

		case "2":
			task2.WebFetcher()

		case "3":
			Task3.Menu()

		case "4":
			circle := task4.Circle{Radius: 21}
			rectangle := task4.Rectangle{Width: 2, Height: 4}

			shapes := []task4.Geometry{
				circle,
				rectangle,
			}

			totalArea := task4.CalculateArea(shapes)
			fmt.Printf("Total Area: %.2f\n", totalArea)

		case "0":
			fmt.Println("Keluar dari program")
			return

		default:
			fmt.Println("Input tidak valid")
		}
	}
}
