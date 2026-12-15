package main

import(
	"assik1/shapes"
	"assik1/library"
)

func main() {
	shapes.Main()
	library.RunMenu(library.NewLibrary())
}	
