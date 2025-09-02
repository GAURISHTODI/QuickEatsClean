package main

import (
	"fmt"
	"strings"
)

type Menu struct {
	itemNo    uint
	itemName  string
	itemPrice float64
}

var menu = []Menu{
	// itemNo  itemName              itemPrice
	{1, "Classic Burger", 120},
	{2, "Cheese Pizza Slice", 150},
	{3, "French Fries", 80},
	{4, "Cold Coffee", 90},
	{5, "Iced Lemonade", 70},
	{6, "Grilled Sandwich", 110},
	{7, "Veg Wrap", 100},
	{8, "Paneer Roll", 130},
	{9, "Tandoori Momos", 140},
	{10, "Pasta Alfredo", 160},
	{11, "Veggie Maggi", 60},
	{12, "Brownie", 75},
	{13, "Choco Lava Cake", 95},
}

func printMenu() {
	fmt.Printf("%15s\n", "QuickEats Menu")
	fmt.Printf("%s\n", strings.Repeat("-", 40))
	fmt.Printf("%-7s %6s    %12s\n", "S.No.", "Price", "Item Name")
	fmt.Printf("%s\n", strings.Repeat("-", 40))

	for _, element := range menu {
		fmt.Printf(" %-7d %.2f    %-4s\n", element.itemNo, element.itemPrice, element.itemName)
	}
	fmt.Printf("%s", strings.Repeat("-", 40))
	fmt.Println()
}
