package main

import "awesomeProject/library"
import "awesomeProject/shapes"
import "awesomeProject/company"

func main() {
	lib := library.NewLibrary()
	lib.Run()
	shapes.Run()
	company.Run()

}
