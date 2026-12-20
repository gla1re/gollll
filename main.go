package main

import "awesomeProject/library"
import "awesomeProject/shapes"
func main() {
	lib := library.NewLibrary()
	lib.Run()
	shapes.Run()

}
