package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Suit string

const (
	Spades   Suit = "Spades"   //โพดำ
	Hearts   Suit = "Hearts"   //โพแดง
	Diamonds Suit = "Diamonds" //ข้าวหลามตัด
	Clubs    Suit = "Clubs"    //ดอกจิก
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

func (c Card) ReadingCard() string {
	return fmt.Sprintf("[%s %s]", rankLabel[c.Rank], c.Suit)
}

func NewDeck() []Card {
	suits := []Suit{Spades, Hearts, Diamonds, Clubs}
	var deck []Card

	for _, suit := range suits {
		for rank := Rank(2); rank <= 14; rank++ {
			deck = append(deck, Card{Suit: suit, Rank: rank})
		}
	}
	return deck
}

func Shuffle(deck []Card) []Card {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// i and j are two random positions — we swap the cards at those positions
	r.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
	return deck
}

// Example: 4 players, 5 cards each
//
//	Round 1: Player 1 gets card[0], Player 2 gets card[1], Player 3 gets card[2], Player 4 gets card[3]
//	Round 2: Player 1 gets card[4], Player 2 gets card[5], ...
//	... 5 rounds total
//
// INPUT:  deck=52 shuffled cards, numPlayers=4, cardsPerPlayer=5
// OUTPUT: hands = 4 groups of 5 cards, remainingDeck = 32 leftover cards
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
