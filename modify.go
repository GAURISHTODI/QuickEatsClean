package main

import "fmt"

func modifyOrder() {
	for {
		var isOrderOK string
		fmt.Println("Do you want to change your order? [y/n]")
		fmt.Scan(&isOrderOK)
		if isOrderOK != "y" {
			return
		}
		var serialNo uint
		var modifyType uint

		fmt.Println("Please enter the respective number to proceed further: ")
		fmt.Println("Press '1' to update item quantity.")
		fmt.Println("Press '2' to delete an item from the order list.")
		fmt.Println("Press '3' to add new item(s) to the order list.")
		fmt.Scan(&modifyType)

		switch modifyType {
		case 1:
			printMenu()
			fmt.Println("Please enter the S.No. of the item to update: ")
			fmt.Scan(&serialNo)
			updateQuantity(serialNo)

		case 2:
			printMenu()
			fmt.Println("Please enter the S.No. of the item to remove: ")
			fmt.Scan(&serialNo)
			delFromOrder(serialNo)

		case 3:
			insertIntoOrder()
		default:
			return
		}
		displayGeneratingBill()
		generateBill()
	}
}

func updateQuantity(serialNo uint) {
	var newQuantity uint

	for _, targetItem := range menu {
		if serialNo == targetItem.itemNo {
			itemName := targetItem.itemName
			oldQuantity := customerOrder[itemName]

			fmt.Printf("Current quantity of %v is %v.\n", itemName, oldQuantity)
			fmt.Printf("Enter the new quantity for %v: \n", itemName)
			fmt.Scan(&newQuantity)

			if newQuantity == 0 {
				delFromOrder(serialNo)
				return
			}

			customerOrder[itemName] = newQuantity
			fmt.Printf("Updated %v quantity from %v → %v.\n", itemName, oldQuantity, newQuantity)

			subTotalBill -= float64(oldQuantity) * targetItem.itemPrice
			subTotalBill += float64(newQuantity) * targetItem.itemPrice

			break
		}
	}
}

func delFromOrder(serialNo uint) {
	for _, targetItem := range menu {
		if serialNo == targetItem.itemNo {
			itemName := targetItem.itemName
			subTotalBill -= float64(customerOrder[itemName]) * targetItem.itemPrice
			delete(customerOrder, itemName)
			fmt.Printf("%v removed from your order.\n", itemName)
			break
		}
	}
}

func insertIntoOrder() {
	orderItems()
}
