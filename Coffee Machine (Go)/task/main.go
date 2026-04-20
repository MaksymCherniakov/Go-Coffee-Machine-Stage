package main

import (
	"fmt"
)

var (
	waterRemaining          = 400
	milkRemaining           = 540
	beansRemaining          = 120
	disposableCupsRemaining = 9
	sumRemaining            = 550
)

var (
	espresso = Coffee{
		Name:  "espresso",
		Water: 250,
		Milk:  0,
		Beans: 16,
		Cost:  4,
	}

	latte = Coffee{
		Name:  "latte",
		Water: 350,
		Milk:  75,
		Beans: 20,
		Cost:  7,
	}

	cappuccino = Coffee{
		Name:  "cappuccino",
		Water: 200,
		Milk:  100,
		Beans: 12,
		Cost:  6,
	}
)

func main() {

	for {

		action := chooiceAction()

		if action == "buy" {
			buy()
		} else if action == "fill" {
			fill()
		} else if action == "take" {
			take()
		} else if action == "remaining" {
			showInfo()
		} else if action == "exit" {
			break
		}
	}

}

func showInfo() {

	fmt.Println()
	fmt.Println("coffee machine has:")
	fmt.Printf("%d ml of water\n", waterRemaining)
	fmt.Printf("%d ml of milk\n", milkRemaining)
	fmt.Printf("%d g of coffee beans\n", beansRemaining)
	fmt.Printf("%d disposable cups\n", disposableCupsRemaining)
	fmt.Printf("$%d of money\n", sumRemaining)

}

func buy() {

	fmt.Println()
	fmt.Println("What do you want to buy? 1 - espresso, 2 - latte, 3 - cappuccino, back - to main menu: ")

	var coffeeType int
	fmt.Scan(&coffeeType)

	switch coffeeType {
	case 1:
		sellCoffe(espresso)
	case 2:
		sellCoffe(latte)
	case 3:
		sellCoffe(cappuccino)
	}

}

func fill() {

	var water, milk, beans, disposableCups int

	fmt.Println("Write how many ml of water the coffee machine has:")
	fmt.Scanln(&water)

	fmt.Println("Write how many ml of milk the coffee machine has:")
	fmt.Scanln(&milk)

	fmt.Println("Write how many grams of coffee beans the coffee machine has:")
	fmt.Scanln(&beans)

	fmt.Println("Write how many disposable cups you want to add: ")
	fmt.Scanln(&disposableCups)

	waterRemaining += water
	milkRemaining += milk
	beansRemaining += beans
	disposableCupsRemaining += disposableCups

}

func take() {

	fmt.Printf("I gave you $%d\n", sumRemaining)

	sumRemaining = 0

}

func chooiceAction() string {

	fmt.Println()
	fmt.Println("Write action (buy, fill, take, remaining, exit): ")

	var action string
	fmt.Scan(&action)

	return action

}

type Coffee struct {
	Name  string
	Water int
	Milk  int
	Beans int
	Cost  int
}

func sellCoffe(coffee Coffee) {

	if waterRemaining >= coffee.Water && milkRemaining >= coffee.Milk && beansRemaining >= coffee.Beans && disposableCupsRemaining >= 1 {

		fmt.Printf("I have enough resources, making you a coffee! \n")

		waterRemaining -= coffee.Water
		milkRemaining -= coffee.Milk
		beansRemaining -= coffee.Beans
		disposableCupsRemaining -= 1
		sumRemaining += coffee.Cost

	} else if waterRemaining < coffee.Water {
		fmt.Printf("Sorry, not enough water! \n")
	} else if milkRemaining < coffee.Milk {
		fmt.Printf("Sorry, not enough milk! \n")
	} else if beansRemaining < coffee.Beans {
		fmt.Printf("Sorry, not enough beans! \n")
		//} else if (disposableCupsRemaining <= 0 ){
		//	fmt.Printf("Sorry, not enough ! \n")
	}

}
