package main

import (
	"fmt"
	"strings"
)

// order using this function
func orderItems() {
	printMenu()
	var itemNumber uint
	var noOfPlates uint

	for {
		fmt.Println()
		fmt.Println("Enter '0' to finish ordering.")
		fmt.Print("Enter the serial number of the item: ")

		fmt.Scan(&itemNumber)
		if itemNumber == 0 {
			break
		}

		var choiceName string
		var itemPrice float64

		for index, item := range menu {
			if index+1 == int(itemNumber) {
				choiceName = item.itemName
				itemPrice = item.itemPrice
				break
			}
		}

		fmt.Printf("How many %v would you like? ", choiceName)
		fmt.Scan(&noOfPlates)

		if noOfPlates == 0 {
			continue
		}

		for index := range menu {
			if index+1 == int(itemNumber) {
				customerOrder[choiceName] += noOfPlates
				subTotalBill += itemPrice * float64(noOfPlates)
				break
			}
		}

		fmt.Printf("\n Added %v × %v → ₹%v\n", noOfPlates, choiceName, itemPrice*float64(noOfPlates))

		// show current cart
		orderTillNow()
	}
}

// print current order after each addition
func orderTillNow() {
	fmt.Println("\n🛒 Your current order:")
	fmt.Printf("%s\n", strings.Repeat("-", 32))
	fmt.Printf(" %-12s %s\n", "Quantity", "Item")
	fmt.Printf("%s\n", strings.Repeat("-", 32))

	for item, qty := range customerOrder {
		fmt.Printf(" %-12v %v\n", qty, item)
	}

	fmt.Printf("%s\n", strings.Repeat("-", 32))
}
