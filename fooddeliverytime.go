package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	var Burger, Chips, Nuggest food
	Burger.preptime = 15
	Chips.preptime = 10
	Nuggest.preptime = 12

	switch order {
	case "burger":
		return Burger.preptime
	case "chips":
		return Chips.preptime
	case "nuggets":
		return Nuggest.preptime
	}
	return 404
}
