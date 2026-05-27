package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Suit string

const (
	Spades   Suit = "Spades"
	Hearts   Suit = "Hearts"
	Diamonds Suit = "Diamonds"
	Clubs    Suit = "Clubs"
)

type Rank int

var rankLabel = map[Rank]string{
	2: "2", 3: "3", 4: "4", 5: "5", 6: "6",
	7: "7", 8: "8", 9: "9", 10: "10",
	11: "J", 12: "Q", 13: "K", 14: "A",
}

type Card struct {
	Suit Suit
	Rank Rank
}

// returns a human-readable label for this card.
func (c Card) ReadingCard() string {
	return fmt.Sprintf("[%s %s]", rankLabel[c.Rank], c.Suit)
}

// NewDeck creates a standard 52-card deck
func NewDeck() []Card {
	suits := []Suit{Spades, Hearts, Diamonds, Clubs} //โพธิ์ดำ, โพธิ์แดง, ข้าวหลามตัด, ดอกจิก
	var deck []Card
	for _, suit := range suits {
		for rank := Rank(2); rank <= 14; rank++ {
			deck = append(deck, Card{Suit: suit, Rank: rank})
		}
	}
	return deck
}

// Shuffle randomly reorders the cards in the deck.
func Shuffle(deck []Card) []Card {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
	return deck
}

// Example with 4 players, 5 cards each:
//
//	Round 1: Player1 gets card[0], Player2 gets card[1], Player3 gets card[2], Player4 gets card[3]
//	Round 2: Player1 gets card[4], Player2 gets card[5], ...
//	... continues for 5 rounds
//
// INPUT:  deck=[]Card(52 shuffled cards), numPlayers=4, cardsPerPlayer=5
// OUTPUT: hands=[][]Card (4 hands, each with 5 cards), remainingDeck=[]Card (32 cards left)
func Deal(deck []Card, numPlayers int, cardsPerPlayer int) ([][]Card, []Card) {
	hands := make([][]Card, numPlayers)

	index := 0
	for round := 0; round < cardsPerPlayer; round++ {
		for player := 0; player < numPlayers; player++ {
			hands[player] = append(hands[player], deck[index])
			index++
		}
	}

	remainingDeck := deck[index:]
	return hands, remainingDeck
}
