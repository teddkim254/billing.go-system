package main

import "fmt"


func main() {
  fmt.Println("Hello world!")

	marioBill := newBill("Mario's Bill")
	fmt.Println(marioBill.format())

}


