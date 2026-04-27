package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')

	return strings.TrimSpace(input), err

}

func createBill() bill {
	reader := bufio.NewReader(os.Stdin)

	name, _ := getInput("Create a new bill name: ", reader)

	b := newBill(name)
	fmt.Println("Created the bill -", b.name + "'s bill")
	return b

}

func promptOptions(b bill) {
	reader := bufio.NewReader(os.Stdin)

	opt, _ := getInput("Choose option (a - add item, s - save bill, t - add tip): ", reader)
	
	switch opt {
	case "a":
		dish, _ := getInput("Order name: ", reader)
		price, _ := getInput("Order price: ", reader)

		p, err := strconv.ParseFloat(price, 64)
		if err != nil {
			fmt.Println("Price must be a number value.")
			promptOptions(b)
		}
		b.addItem(dish, p)
		//b.items[dish] = p
		fmt.Println("Order added -", dish, p)
		promptOptions(b)

		
	case "s":
		b.save()
		fmt.Println("Bill saved to the file -", b.name)
		//promptOptions(b)

	case "t":
		tip, _ := getInput("Tip amount: ", reader)

		t, err := strconv.ParseFloat(tip, 64)
		if err != nil {
			fmt.Println("Amount must be a number value.")
			promptOptions(b)
		}
		b.updateTip(t)

		fmt.Println("Tip added - $", t)
		promptOptions(b)
		

	default:
		fmt.Println("Invalid option!...")
		promptOptions(b)
	}

}

func main() {
  fmt.Println("Hello world!")

	customBill := createBill()
	promptOptions(customBill)

	fmt.Println(customBill)
	

}


