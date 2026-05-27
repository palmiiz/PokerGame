package main

import "fmt"

func main() {
	var hands [][]Card

	// Step 1: Create a full 52-card deck and shuffle it
	deck := Shuffle(NewDeck())

	// Step 2: Deal 5 cards to each of the 4 players
	hands, _ = Deal(deck, 4, 5)

	// Step 3: Check result each player's hand and print the result
	allPlayerResults := make([]Hand, len(hands))
	for i, cards := range hands {
		allPlayerResults[i] = HandValue(cards)
		fmt.Printf("Player %d: %s -> %s\n",
			i+1,
			FormatCards(cards),
			handName[allPlayerResults[i].HandType],
		)
	}

	// Step 4: Find and announce the winner
	winnerIndexes := FindWinners(allPlayerResults)
	fmt.Println()

	if len(winnerIndexes) == 1 {
		winnerIndex := winnerIndexes[0]
		winnerHand := allPlayerResults[winnerIndex]
		winnerHandName := handName[winnerHand.HandType]
		fmt.Printf("*** Winner is Player %d with %s! ***\n", winnerIndex+1, winnerHandName)
	} else {
		fmt.Print("*** It's a tie! Winners: ")
		for i, w := range winnerIndexes {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("Player %d", w+1)
		}
		fmt.Println(" ***")
	}
}
