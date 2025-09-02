package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// Step 1: just beautifying the bill output
func displayGeneratingBill() {
	fmt.Println()
	billText := "************************************* Generating Receipt *************************************"
	for _, ch := range billText {
		fmt.Printf("%c", ch)
		time.Sleep(time.Millisecond * 15)
	}
}

// Step 2: prints dish name, price, quantity and total price with sub total
func generateBill() {
	fmt.Println()
	fmt.Printf("+%s+\n", strings.Repeat("-", 90))
	fmt.Printf(" %-30s %-20s %-20s %-20s\n", "Dish Name", "Cost(₹)", "Quantity", "Total Cost(₹)")
	fmt.Printf("+%s+\n", strings.Repeat("-", 90))

	// prints details of the ordered food
	printCartData()

	fmt.Printf("+%s+\n", strings.Repeat("-", 90))

	// print sub total amount
	fmt.Printf("%47s", " ")
	for _, ch := range "Sub Total (excluding GST): ₹" {
		fmt.Printf("%c", ch)
		time.Sleep(time.Millisecond * 50)
	}
	fmt.Printf("%.2f\n", subTotalBill)
}

// Step 3: prints the data of the items in cart
func printCartData() {
	for key := range customerOrder {
		for _, dish := range menu {
			if key == dish.itemName {
				// calculate cost of each item
				totalCostOfDish := float64(customerOrder[key]) * dish.itemPrice
				fmt.Printf(" %-30s %-20.2f %-20v %-20.2f\n", key, dish.itemPrice, customerOrder[key], totalCostOfDish)
			}
		}
	}
	fmt.Println()
}

// Step 4: final formatted bill
func printFinalBill() {
	for _, ch := range "Here is your final receipt:-" {
		fmt.Printf("%c", ch)
		time.Sleep(time.Millisecond * 50)
	}
	fmt.Println()

	fmt.Printf("\n%52s\n", "QUICKEATS RESTAURANT")
	time.Sleep(time.Millisecond * 200)
	fmt.Printf("%s\n", strings.Repeat("*", 91))
	time.Sleep(time.Millisecond * 200)
	fmt.Printf("%86s\n", "QuickEats, Ground Floor, QuickEats Plaza, Vellore, 632014, India")
	time.Sleep(time.Millisecond * 200)
	fmt.Printf("%50s\n", "Tel: +91 9057971257")
	fmt.Printf("%60s\n\n", "Email: support@quickeats.in")
	time.Sleep(time.Millisecond * 200)
	fmt.Printf("%s", strings.Repeat("-", 42))
	fmt.Printf("%s", "INVOICE")
	fmt.Printf("%s\n", strings.Repeat("-", 42))
	time.Sleep(time.Millisecond * 200)

	rand.Seed(time.Now().Unix())
	fmt.Printf(" Ticket No: %d\n", rand.Intn(550)+1)

	fmt.Printf(" Date: %v\n", time.Now().Local().Format("06-Jan-02"))
	fmt.Printf(" Time: %v", time.Now().Local().Format("3:4 PM"))
	time.Sleep(time.Millisecond * 200)

	generateBill()

	tax := 18 * subTotalBill / 100
	grandTotal := subTotalBill + tax

	time.Sleep(time.Millisecond * 200)
	fmt.Printf("%71s: ₹%.2f\n", "GST", tax)
	fmt.Printf("+%s+\n", strings.Repeat("-", 90))
	time.Sleep(time.Millisecond * 200)
	fmt.Printf("%71s: ₹%.2f\n", "Grand Total", grandTotal)
	fmt.Printf("+%s+\n", strings.Repeat("-", 90))
}
