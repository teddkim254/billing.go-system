package main

import (
	"fmt"
	"os"
)

// bill model
type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

// making new bills
func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{},
		tip:   0,
	}
	return b
}

// format method formats the bill and returns a string
func (b *bill) format() string {
	// Sprint statements Formats data and returns the resulting string without printing it to the terminal
	formattedBill := "\nBill breakdown:\n"
	var total float64 = 0

	formattedBill += fmt.Sprintf("%-25v %v\n", "Owner:", b.name + "'s bill")

	for itemAsKey, priceAsValue := range b.items {
		formattedBill += fmt.Sprintf("%-25v ...$%v\n", itemAsKey+":", priceAsValue)
		total += priceAsValue
	}
	formattedBill += fmt.Sprintf("%-25v ...$%v\n", "Tip:", b.tip)

	formattedBill += fmt.Sprintf("%-25v ...$%0.2f\n", "Total:", total + b.tip)
	return formattedBill
}

// func exampleCall() string {
// 	aString := fmt.Sprintf/Printf("This is an example %v", b.name)
// 	return aString
// }

// update tip method
func (b *bill) updateTip(tip float64) {
	b.tip = tip
}

// add item method
func (b *bill) addItem(name string, price float64) {
	b.items[name] = price
}

// save bill
func (b *bill) save() {
 data := []byte(b.format())

 err := os.WriteFile("bills/"+b.name+".txt", data, 0644)
 if err != nil {
	panic(err)
 }
 fmt.Println("Successfully saved to file")
}