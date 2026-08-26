package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	for p := 1; p <= 4; p++ {
		fmt.Printf("Player %v:", p)
		for i := (p - 1) * 3; i < p*3; i++ {
			fmt.Printf(" %v", deck[i])
			if i != (p*3)-1 {
				fmt.Printf(",")
			}
		}
		fmt.Printf("\n")
	}
}
