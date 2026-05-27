package main

import (
	"sort"
	"strings"
)

// HandRank represents how strong a poker hand is.
// We use numbers so we can compare hands with > and <.
// Higher number = stronger hand.
type HandRank int

const (
	HighCard      HandRank = 0 // nothing matched — just look at highest card
	OnePair       HandRank = 1 // two cards with the same rank, e.g. K K 7 4 2
	TwoPair       HandRank = 2 // two different pairs, e.g. K K 5 5 A
	ThreeOfAKind  HandRank = 3 // three cards same rank, e.g. Q Q Q 4 7
	Straight      HandRank = 4 // five consecutive ranks, e.g. 5 6 7 8 9 (different suits)
	Flush         HandRank = 5 // five cards same suit, e.g. all Spades (not consecutive)
	FullHouse     HandRank = 6 // three of a kind + a pair, e.g. K K K 5 5
	FourOfAKind   HandRank = 7 // four cards same rank, e.g. A A A A 2
	StraightFlush HandRank = 8 // five consecutive ranks AND same suit
	RoyalFlush    HandRank = 9 // A K Q J 10 all same suit — the best possible hand
)

// handName maps a HandRank number to a display string for printing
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

// Hand holds everything we know about one player's hand after we evaluate it
type Hand struct {
	Cards    []Card
	HandType HandRank // what type of hand this is, e.g. TwoPair or Flush

	// TiebreakerValues is used when two players have the same hand type.
	// We compare values left to right — first difference decides the winner.
	//
	// Example: both players have One Pair of Aces
	//   Player A tiebreaker: [14, 13, 7, 2]  meaning: pair=A, then kickers K 7 2
	//   Player B tiebreaker: [14, 12, 8, 3]  meaning: pair=A, then kickers Q 8 3
	//   Compare index 0: 14 == 14 → same, keep going
	//   Compare index 1: 13 > 12  → Player A wins (King kicker beats Queen kicker)
	TiebreakerValues []int
}

// sorted high to low card.
func sortedRanks(cards []Card) []int {
	cardValues := make([]int, len(cards))
	for i, card := range cards {
		cardValues[i] = int(card.Rank)
	}
	sort.Slice(cardValues, func(i, j int) bool {
		return cardValues[i] > cardValues[j]
	})
	return cardValues
}

// counts how many times each rank appears in the hand.
func countByRank(cards []Card) map[int]int {
	timesEachRankAppears := make(map[int]int)
	for _, card := range cards {
		timesEachRankAppears[int(card.Rank)]++
	}
	return timesEachRankAppears
}

// Example input : { 13:2, 5:2, 14:1 }
// Example output:
//
//	fourOfAKindRanks = []       nothing appeared 4 times
//	threeOfAKindRanks= []       nothing appeared 3 times
//	pairRanks        = [13, 5]  K pair first (higher rank), then 5 pair
//	singleRanks      = [14]     Ace is the only leftover card
func groupByCount(timesEachRankAppears map[int]int) (fourOfAKindRanks, threeOfAKindRanks, pairRanks, singleRanks []int) {
	for rank, count := range timesEachRankAppears {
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
	return
}

// reorders a slice of numbers from highest to lowest.
func sortHighToLow(numbers []int) {
	sort.Slice(numbers, func(i, j int) bool {
		return numbers[i] > numbers[j]
	})
}

func allSameSuit(cards []Card) bool {
	firstSuit := cards[0].Suit
	for _, card := range cards[1:] {
		if card.Suit != firstSuit {
			return false
		}
	}
	return true
}

// checks if card ranks form an unbroken sequence like 5-6-7-8-9.
//
//	Ace is normally 14 (highest), but in this straight it acts as 1 (lowest).
//	After sorting high to low, the wheel looks like [14, 5, 4, 3, 2].
//	We detect this pattern and return highestCard=5 (not 14).
//
// Examples:
//
//	[9, 8, 7, 6, 5]    → (true,  9)   normal straight, high card is 9
//	[14, 5, 4, 3, 2]   → (true,  5)   wheel straight,  high card is 5
//	[14, 13, 13, 5, 5] → (false, 0)   not a straight (has duplicates)

func isConsecutive(cardValues []int) (bool, int) {
	// Normal straight: every step down is exactly 1
	allOneApart := true
	for i := 1; i < len(cardValues); i++ {
		if cardValues[i-1]-cardValues[i] != 1 {
			allOneApart = false
			break
		}
	}
	if allOneApart {
		return true, cardValues[0] // return the highest card
	}

	// Special case — wheel straight: [14, 5, 4, 3, 2]
	isWheel := cardValues[0] == 14 &&
		cardValues[1] == 5 &&
		cardValues[2] == 4 &&
		cardValues[3] == 3 &&
		cardValues[4] == 2
	if isWheel {
		return true, 5 // highest card is 5, not Ace, in a wheel
	}

	return false, 0
}

// It works in 3 stages:
//
//	Stage 1 — Prepare : extract card numbers, count how often each rank appears
//	Stage 2 — Check   : is it a flush? is it a straight?
//	Stage 3 — Classify: match against hand types, strongest first
func EvaluateHand(cards []Card) Hand {
	// Stage 1 — Prepare
	cardValues := sortedRanks(cards)
	timesEachRankAppears := countByRank(cards)
	fourOfAKindRanks, threeOfAKindRanks, pairRanks, singleRanks := groupByCount(timesEachRankAppears)

	// Stage 2: Check for flush and straight
	isFlush := allSameSuit(cards)                                  // true if all 5 cards share a suit
	isStraight, highestCardInStraight := isConsecutive(cardValues) // true if ranks are consecutive

	// Stage 3: Classify — check strongest hand type first, weakest last
	var handType HandRank
	var tiebreakerValues []int

	switch {

	case isStraight && isFlush && highestCardInStraight == 14:
		// Royal Flush: A K Q J 10 all same suit
		handType = RoyalFlush
		tiebreakerValues = []int{14}

	case isStraight && isFlush:
		// Straight Flush: five consecutive ranks, all same suit
		handType = StraightFlush
		tiebreakerValues = []int{highestCardInStraight}

	case len(fourOfAKindRanks) > 0:
		// Four of a Kind: four cards with the same rank
		// Compare: the quad rank first, then the leftover card
		handType = FourOfAKind
		tiebreakerValues = append(fourOfAKindRanks, singleRanks...)

	case len(threeOfAKindRanks) > 0 && len(pairRanks) > 0:
		// Full House: three of a kind + a pair
		// Compare: the triple rank first (more important), then the pair rank
		handType = FullHouse
		tiebreakerValues = append(threeOfAKindRanks, pairRanks...)

	case isFlush:
		// Flush: five cards all the same suit, not consecutive
		// Compare: all five card values high to low
		handType = Flush
		tiebreakerValues = cardValues

	case isStraight:
		// Straight: five consecutive ranks, different suits
		handType = Straight
		tiebreakerValues = []int{highestCardInStraight}

	case len(threeOfAKindRanks) > 0:
		// Three of a Kind: three cards with the same rank
		// Compare: the triple rank first, then the two leftover cards
		handType = ThreeOfAKind
		tiebreakerValues = append(threeOfAKindRanks, singleRanks...)

	case len(pairRanks) == 2:
		// Two Pair: two different pairs
		// Compare: high pair first, then low pair, then the leftover card
		handType = TwoPair
		tiebreakerValues = append(pairRanks, singleRanks...)

	case len(pairRanks) == 1:
		// One Pair: exactly one pair
		// Compare: pair rank first, then the three remaining cards high to low
		handType = OnePair
		tiebreakerValues = append(pairRanks, singleRanks...)

	default:
		// High Card: no combination — compare all five cards high to low
		handType = HighCard
		tiebreakerValues = cardValues
	}

	return Hand{Cards: cards, HandType: handType, TiebreakerValues: tiebreakerValues}
}

// Example:
//
//	input : 4 evaluated hands
//	output: [3]      → Player 4 wins
//	output: [0, 2]   → Player 1 and Player 3 tied
func FindWinners(allPlayerHands []Hand) []int {
	winnerIndexes := []int{0} // start by assuming Player 1 (index 0) is winning

	for currentPlayer := 1; currentPlayer < len(allPlayerHands); currentPlayer++ {
		comparisonResult := compareTwo(allPlayerHands[currentPlayer], allPlayerHands[winnerIndexes[0]])

		if comparisonResult > 0 {
			// Current player beats the previous winner — they are the new winner
			winnerIndexes = []int{currentPlayer}
		} else if comparisonResult == 0 {
			// Current player tied with the winner — add them to the winners list
			winnerIndexes = append(winnerIndexes, currentPlayer)
		}
		// comparisonResult < 0 means current player lost — do nothing
	}

	return winnerIndexes
}

// compares two hands and returns:
//
//	 1  if handA wins
//	-1  if handA loses
//	 0  if it is a perfect tie (every card matched)
//
// Step 1: compare hand type  (e.g. Flush always beats Straight)
// Step 2: if same hand type, compare TiebreakerValues one position at a time
func compareTwo(handA, handB Hand) int {
	// Step 1: does one hand type beat the other?
	if handA.HandType > handB.HandType {
		return 1
	}
	if handA.HandType < handB.HandType {
		return -1
	}

	// Step 2: same hand type — go through tiebreaker values one by one
	for i := 0; i < len(handA.TiebreakerValues) && i < len(handB.TiebreakerValues); i++ {
		if handA.TiebreakerValues[i] > handB.TiebreakerValues[i] {
			return 1
		}
		if handA.TiebreakerValues[i] < handB.TiebreakerValues[i] {
			return -1
		}
	}

	return 0 // every value matched — perfect tie
}

// returns a readable string of cards for printing to the console.
func FormatCards(cards []Card) string {
	parts := make([]string, len(cards))
	for i, card := range cards {
		parts[i] = card.ReadingCard()
	}
	return strings.Join(parts, " ")
}
