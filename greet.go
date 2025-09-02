package main

import (
	"fmt"
)

func greet(customerName string) {
	fmt.Printf("%52s %s\n", "Namaste ", customerName)
	fmt.Printf("%72s\n", "_/\\_ Welcome to QuickEats by Gaurish Todi! _/\\_ ")
	fmt.Println()
}

func sayTata(customerName string) {
	fmt.Println()
	fmt.Printf("%17s", " ")
	fmt.Printf("_/\\_ Thank you %v for choosing QuickEats by Gaurish Todi! _/\\_\n", customerName)
	fmt.Printf("%55s\n", "We hope to serve you again!")
	fmt.Printf("%51s\n", "Have a nice day! ")
}
