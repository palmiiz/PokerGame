package main

import (
	"sort"
	"strings"
)

type HandRank int

const (
	HighCard      HandRank = 0 // weakest  — no combination, just look at the highest card
	OnePair       HandRank = 1 //          — two cards same rank,          e.g. K K 7 4 2
	TwoPair       HandRank = 2 //          — two different pairs,          e.g. K K 5 5 A
	ThreeOfAKind  HandRank = 3 //          — three cards same rank,        e.g. Q Q Q 4 7
	Straight      HandRank = 4 //          — five ranks in a row,          e.g. 5 6 7 8 9
	Flush         HandRank = 5 //          — five cards same suit,         e.g. all Spades
	FullHouse     HandRank = 6 //          — three of a kind + a pair,     e.g. K K K 5 5
	FourOfAKind   HandRank = 7 //          — four cards same rank,         e.g. A A A A 2
	StraightFlush HandRank = 8 //          — five in a row + same suit
	RoyalFlush    HandRank = 9 // strongest — A K Q J 10 all same suit
)

var handName = map[HandRank]string{
	HighCard:      "High Card",
	OnePair:       "One Pair",
	TwoPair:       "Two Pair",
	ThreeOfAKind:  "Three of a Kind",
	Straight:      "Straight",
	Flush:         "Flush",
	FullHouse:     "Full House",
	FourOfAKind:   "Four of a Kind",
	StraightFlush: "Straight Flush",
	RoyalFlush:    "Royal Flush",
}

type Hand struct {
	Cards            []Card
	HandType         HandRank
	TiebreakerValues []int
}

// getCardValuesSorted pulls the rank number out of each card and sorts them high to low
// We need plain numbers because all our logic compares numbers, not card structs
//
// Example:
//
//	cards input  : [K♠  K♥  5♦  5♣  A♠]
//	rank numbers : [13  13   5   5  14]
//	sorted result: [14  13  13   5   5]
func getCardValuesSorted(cards []Card) []int {
	cardValues := make([]int, len(cards))
	for i, card := range cards {
		cardValues[i] = int(card.Rank)
	}
	sort.Slice(cardValues, func(i, j int) bool {
		return cardValues[i] > cardValues[j]
	})
	return cardValues
}

// countHowManyTimesEachRankAppears counts how often each rank shows up in the hand
// Example:
//
//	cards input: [K♠  K♥  5♦  5♣  A♠]
//	result:      { 13:2,  5:2,  14:1 }
//	               K×2    5×2    A×1
func countHowManyTimesEachRankAppears(cards []Card) map[int]int {
	rankCount := make(map[int]int)

	for _, card := range cards {
		rankCount[int(card.Rank)]++
	}

	return rankCount
}

// groupRanksByCount separates ranks into four buckets based on how many times they appear
//
// Example:
//
//	input : { 13:2, 5:2, 14:1 }
//	output:
//	  fourOfAKindRanks  = []       nothing appeared 4 times
//	  threeOfAKindRanks = []       nothing appeared 3 times
//	  pairRanks         = [13, 5]  K and 5 both appeared 2 times
//	  singleRanks       = [14]     Ace appeared 1 time
//
// # Each bucket is sorted high to low so we always compare the strongest rank first
func groupRanksByCount(rankCount map[int]int) ([]int, []int, []int, []int) {
	var fourOfAKindRanks []int
	var threeOfAKindRanks []int
	var pairRanks []int
	var singleRanks []int

	for rank, count := range rankCount {
		switch count {
		case 4:
			fourOfAKindRanks = append(fourOfAKindRanks, rank)
		case 3:
			threeOfAKindRanks = append(threeOfAKindRanks, rank)
		case 2:
			pairRanks = append(pairRanks, rank)
		case 1:
			singleRanks = append(singleRanks, rank)
		}
	}

	sortHighToLow(fourOfAKindRanks)
	sortHighToLow(threeOfAKindRanks)
	sortHighToLow(pairRanks)
	sortHighToLow(singleRanks)

	return fourOfAKindRanks, threeOfAKindRanks, pairRanks, singleRanks
}

// sortHighToLow reorders numbers from highest to lowest
func sortHighToLow(numbers []int) {
	sort.Slice(numbers, func(i, j int) bool {
		return numbers[i] > numbers[j]
	})
}

// isAllSameSuit returns true if every card has the same suit (this is the Flush check)
//
// Example:
//
//	[A♠ 10♠ 5♠ 2♠ K♠] → true  (all Spades)
//	[A♠ 10♥ 5♠ 2♠ K♠] → false (one Heart breaks it)
func isAllSameSuit(cards []Card) bool {
	firstSuit := cards[0].Suit
	for _, card := range cards[1:] {
		if card.Suit != firstSuit {
			return false
		}
	}
	return true
}

// isSequenceOfFive checks if card values form an unbroken sequence like 5-6-7-8-9
// Special case — the "wheel" straight: A-2-3-4-5
//
//	Ace is normally 14, but in this straight it acts as 1.
//	After sorting high to low it looks like [14, 5, 4, 3, 2]
//	14-5=9 so normal check fails — we detect this pattern separately
//
// Examples:
//
//	[9, 8, 7, 6, 5]    → (true,  9)  normal straight, high card is 9
//	[14, 5, 4, 3, 2]   → (true,  5)  wheel straight,  high card is 5
//	[14, 13, 13, 5, 5] → (false, 0)  not a straight
func isSequenceOfFive(cardValues []int) (bool, int) {
	isAllOneApart := true
	for i := 1; i < len(cardValues); i++ {
		if cardValues[i-1]-cardValues[i] != 1 {
			isAllOneApart = false
			break
		}
	}
	if isAllOneApart {
		return true, cardValues[0]
	}

	// Wheel straight: always looks like [14, 5, 4, 3, 2] after sorting
	isWheel := cardValues[0] == 14 &&
		cardValues[1] == 5 &&
		cardValues[2] == 4 &&
		cardValues[3] == 3 &&
		cardValues[4] == 2
	if isWheel {
		return true, 5
	}

	return false, 0
}

// HandValue checks a player's 5 cards and returns the hand type + tiebreaker values
//
// Stage 1 — Prepare : get numbers, count repeats, group by count
// Stage 2 — Check   : flush? straight?
// Stage 3 — Classify: match hand type, strongest first
func HandValue(cards []Card) Hand {

	// Stage 1
	cardValues := getCardValuesSorted(cards)
	rankCount := countHowManyTimesEachRankAppears(cards)
	fourOfAKindRanks, threeOfAKindRanks, pairRanks, singleRanks := groupRanksByCount(rankCount)

	// Stage 2
	isFlush := isAllSameSuit(cards)
	isStraight, highestCardInStraight := isSequenceOfFive(cardValues)

	// Stage 3
	var handType HandRank
	var tiebreakerValues []int

	switch {

	case isStraight && isFlush && highestCardInStraight == 14:
		// Royal Flush: A K Q J 10 all same suit
		handType = RoyalFlush
		tiebreakerValues = []int{14}

	case isStraight && isFlush:
		// Straight Flush: five in a row, all same suit
		handType = StraightFlush
		tiebreakerValues = []int{highestCardInStraight}

	case len(fourOfAKindRanks) > 0:
		// Four of a Kind
		// GO NOTE: append(a, b...) joins two slices — same as a.AddRange(b) in C#
		//          The "..." means "spread all items from b into append"
		handType = FourOfAKind
		tiebreakerValues = append(fourOfAKindRanks, singleRanks...)

	case len(threeOfAKindRanks) > 0 && len(pairRanks) > 0:
		// Full House: three of a kind + a pair
		handType = FullHouse
		tiebreakerValues = append(threeOfAKindRanks, pairRanks...)

	case isFlush:
		// Flush: all five cards same suit, not in sequence
		handType = Flush
		tiebreakerValues = cardValues

	case isStraight:
		// Straight: five cards in sequence, different suits
		handType = Straight
		tiebreakerValues = []int{highestCardInStraight}

	case len(threeOfAKindRanks) > 0:
		// Three of a Kind
		handType = ThreeOfAKind
		tiebreakerValues = append(threeOfAKindRanks, singleRanks...)

	case len(pairRanks) == 2:
		// Two Pair
		handType = TwoPair
		tiebreakerValues = append(pairRanks, singleRanks...)

	case len(pairRanks) == 1:
		// One Pair
		handType = OnePair
		tiebreakerValues = append(pairRanks, singleRanks...)

	default:
		// High Card: nothing matched
		handType = HighCard
		tiebreakerValues = cardValues
	}

	return Hand{Cards: cards, HandType: handType, TiebreakerValues: tiebreakerValues}
}

// FindWinners compares all hands and returns the index of the winner(s)
// Returns more than one index when there is a tie
//
// Example:
//
//	[3]    → Player 4 wins (index 3 = Player 4, because index starts at 0)
//	[0, 2] → Player 1 and Player 3 tied
func FindWinners(allPlayerHands []Hand) []int {
	winnerIndexes := []int{0} // assume Player 1 is winning to start

	for currentPlayer := 1; currentPlayer < len(allPlayerHands); currentPlayer++ {
		currentHand := allPlayerHands[currentPlayer]
		bestHandSoFar := allPlayerHands[winnerIndexes[0]]

		result := compareTwoHands(currentHand, bestHandSoFar)

		if result == 1 {
			// Current player has a better hand — they are the new winner
			winnerIndexes = []int{currentPlayer}
		} else if result == 0 {
			// Current player tied — add them to the winners list
			winnerIndexes = append(winnerIndexes, currentPlayer)
		}
		// result == -1 means current player lost — do nothing
	}

	return winnerIndexes
}

// compareTwoHands compares hand A against hand B
// Returns  1 if A wins
// Returns -1 if A loses
// Returns  0 if it is a perfect tie
func compareTwoHands(handA Hand, handB Hand) int {
	// Compare hand type first — e.g. Flush (5) always beats Straight (4)
	if handA.HandType > handB.HandType {
		return 1
	}
	if handA.HandType < handB.HandType {
		return -1
	}

	// Same hand type — compare tiebreaker values one by one
	for i := 0; i < len(handA.TiebreakerValues) && i < len(handB.TiebreakerValues); i++ {
		if handA.TiebreakerValues[i] > handB.TiebreakerValues[i] {
			return 1
		}
		if handA.TiebreakerValues[i] < handB.TiebreakerValues[i] {
			return -1
		}
	}

	return 0 // perfect tie
}

func FormatCards(cards []Card) string {
	parts := make([]string, len(cards))
	for i, card := range cards {
		parts[i] = card.ReadingCard()
	}
	return strings.Join(parts, " ")
}
