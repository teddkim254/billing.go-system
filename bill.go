package main

import "fmt"

type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

// making new bills
func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{"coffee": 2.50, "donut": 1.25, "eggs": 3.99},
		tip:   1.99,
	}
	return b
}

func (b bill) format() string {
	formattedBill := "\nBill breakdown:\n"
	var total float64 = 0

	formattedBill += fmt.Sprintf("%-25v %v\n", "Owner:", b.name)

	for itemAsKey, priceAsValue := range b.items {
		formattedBill += fmt.Sprintf("%-25v ...$%v\n", itemAsKey+":", priceAsValue)
		total += priceAsValue
	}
	formattedBill += fmt.Sprintf("%-25v ...%v\n", "Tip:", b.tip)
	formattedBill += fmt.Sprintf("%-25v ...$%0.2f\n", "Total:", total + b.tip)
	return formattedBill
}