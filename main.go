package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"awesomeProject/bank"
	"awesomeProject/company"
	"awesomeProject/library"
	"awesomeProject/shapes"
)

func main() {
	lib := library.NewLibrary()
	acc := bank.NewBankAccount("1001", "Account Holder")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("=== Menu ===")
		fmt.Println("1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit")
		fmt.Print("> ")
		scanner.Scan()
		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			lib.Run()
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			acc.Run()
		case "0":
			return
		default:
			fmt.Println("Invalid choice")
		}
	}
}
