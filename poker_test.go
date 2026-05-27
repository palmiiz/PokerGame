package main

import "testing"

// -----------------------------------------------------------------------
// Deck tests
// -----------------------------------------------------------------------

// TestNewDeck checks that a new deck has exactly 52 unique cards
func TestNewDeck(t *testing.T) {
	deck := NewDeck()

	if len(deck) != 52 {
		t.Errorf("expected 52 cards, got %d", len(deck))
	}

	// Check there are no duplicate cards
	seen := make(map[string]bool)
	for _, card := range deck {
		key := card.ReadingCard()
		if seen[key] {
			t.Errorf("duplicate card found: %s", key)
		}
		seen[key] = true
	}
}

// TestDeal checks that each player gets the right number of cards
// and the remaining deck has the correct count
func TestDeal(t *testing.T) {
	deck := NewDeck()
	hands, remaining := Deal(deck, 4, 5)

	if len(hands) != 4 {
		t.Errorf("expected 4 hands, got %d", len(hands))
	}
	for i, hand := range hands {
		if len(hand) != 5 {
			t.Errorf("player %d expected 5 cards, got %d", i+1, len(hand))
		}
	}
	if len(remaining) != 32 {
		t.Errorf("expected 32 remaining cards, got %d", len(remaining))
	}
}

// -----------------------------------------------------------------------
// Hand evaluation tests — one test per hand type
// -----------------------------------------------------------------------

// TestRoyalFlush: A K Q J 10 all same suit — the best possible hand
func TestRoyalFlush(t *testing.T) {
	cards := []Card{
		{Spades, 14}, {Spades, 13}, {Spades, 12}, {Spades, 11}, {Spades, 10},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != RoyalFlush {
		t.Errorf("expected Royal Flush, got %s", handName[hand.HandType])
	}
}

// TestStraightFlush: five consecutive ranks, all same suit
func TestStraightFlush(t *testing.T) {
	cards := []Card{
		{Hearts, 9}, {Hearts, 8}, {Hearts, 7}, {Hearts, 6}, {Hearts, 5},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != StraightFlush {
		t.Errorf("expected Straight Flush, got %s", handName[hand.HandType])
	}
}

// TestFourOfAKind: four cards with the same rank
func TestFourOfAKind(t *testing.T) {
	cards := []Card{
		{Spades, 13}, {Hearts, 13}, {Diamonds, 13}, {Clubs, 13}, {Spades, 2},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != FourOfAKind {
		t.Errorf("expected Four of a Kind, got %s", handName[hand.HandType])
	}
}

// TestFullHouse: three of a kind + a pair
func TestFullHouse(t *testing.T) {
	cards := []Card{
		{Spades, 13}, {Hearts, 13}, {Diamonds, 13}, {Clubs, 10}, {Spades, 10},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != FullHouse {
		t.Errorf("expected Full House, got %s", handName[hand.HandType])
	}
}

// TestFlush: five cards all the same suit, not consecutive
func TestFlush(t *testing.T) {
	cards := []Card{
		{Spades, 14}, {Spades, 10}, {Spades, 7}, {Spades, 4}, {Spades, 2},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != Flush {
		t.Errorf("expected Flush, got %s", handName[hand.HandType])
	}
}

// TestStraight: five consecutive ranks, different suits
func TestStraight(t *testing.T) {
	cards := []Card{
		{Spades, 9}, {Hearts, 8}, {Diamonds, 7}, {Clubs, 6}, {Spades, 5},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != Straight {
		t.Errorf("expected Straight, got %s", handName[hand.HandType])
	}
}

// TestWheelStraight: A-2-3-4-5 where Ace acts as 1 (the lowest straight)
func TestWheelStraight(t *testing.T) {
	cards := []Card{
		{Spades, 14}, {Hearts, 2}, {Diamonds, 3}, {Clubs, 4}, {Spades, 5},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != Straight {
		t.Errorf("expected Straight (wheel), got %s", handName[hand.HandType])
	}
	if hand.TiebreakerValues[0] != 5 {
		t.Errorf("wheel straight high card should be 5, got %d", hand.TiebreakerValues[0])
	}
}

// TestThreeOfAKind: three cards with the same rank
func TestThreeOfAKind(t *testing.T) {
	cards := []Card{
		{Spades, 12}, {Hearts, 12}, {Diamonds, 12}, {Clubs, 5}, {Spades, 3},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != ThreeOfAKind {
		t.Errorf("expected Three of a Kind, got %s", handName[hand.HandType])
	}
}

// TestTwoPair: two different pairs
func TestTwoPair(t *testing.T) {
	cards := []Card{
		{Spades, 13}, {Hearts, 13}, {Diamonds, 5}, {Clubs, 5}, {Spades, 14},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != TwoPair {
		t.Errorf("expected Two Pair, got %s", handName[hand.HandType])
	}
}

// TestOnePair: exactly one pair
func TestOnePair(t *testing.T) {
	cards := []Card{
		{Spades, 14}, {Hearts, 14}, {Diamonds, 9}, {Clubs, 5}, {Spades, 2},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != OnePair {
		t.Errorf("expected One Pair, got %s", handName[hand.HandType])
	}
}

// TestHighCard: no combination — nothing matched
func TestHighCard(t *testing.T) {
	cards := []Card{
		{Spades, 14}, {Hearts, 10}, {Diamonds, 7}, {Clubs, 4}, {Spades, 2},
	}
	hand := EvaluateHand(cards)
	if hand.HandType != HighCard {
		t.Errorf("expected High Card, got %s", handName[hand.HandType])
	}
}

// -----------------------------------------------------------------------
// Tiebreaker tests
// -----------------------------------------------------------------------

// TestTiebreakerOnePair: both players have One Pair of Aces.
// Player 1 has a King kicker, Player 2 has a Queen kicker — Player 1 should win.
func TestTiebreakerOnePair(t *testing.T) {
	// Player 1: pair of A, kickers K Q J
	player1 := EvaluateHand([]Card{
		{Spades, 14}, {Hearts, 14}, {Diamonds, 13}, {Clubs, 12}, {Spades, 11},
	})
	// Player 2: pair of A, kickers Q J 10 (weaker kicker)
	player2 := EvaluateHand([]Card{
		{Diamonds, 14}, {Clubs, 14}, {Spades, 12}, {Hearts, 11}, {Diamonds, 10},
	})

	winners := FindWinners([]Hand{player1, player2})

	if len(winners) != 1 || winners[0] != 0 {
		t.Errorf("expected Player 1 to win the tiebreaker, got winners: %v", winners)
	}
}

// TestPerfectTie: Player 1 and Player 3 have identical hands — both should win.
func TestPerfectTie(t *testing.T) {
	hands := []Hand{
		// Player 1: pair of A, kickers K Q J
		EvaluateHand([]Card{
			{Spades, 14}, {Hearts, 14}, {Diamonds, 13}, {Clubs, 12}, {Spades, 11},
		}),
		// Player 2: weaker hand
		EvaluateHand([]Card{
			{Spades, 2}, {Hearts, 3}, {Diamonds, 4}, {Clubs, 6}, {Spades, 8},
		}),
		// Player 3: same hand as Player 1 (different suits, same ranks)
		EvaluateHand([]Card{
			{Diamonds, 14}, {Clubs, 14}, {Spades, 13}, {Hearts, 12}, {Diamonds, 11},
		}),
		// Player 4: weaker hand
		EvaluateHand([]Card{
			{Spades, 5}, {Hearts, 7}, {Diamonds, 9}, {Clubs, 10}, {Spades, 3},
		}),
	}

	winners := FindWinners(hands)

	if len(winners) != 2 {
		t.Errorf("expected 2 winners (tie), got %d winners: %v", len(winners), winners)
	}
	if winners[0] != 0 || winners[1] != 2 {
		t.Errorf("expected Player 1 and Player 3 to tie, got: %v", winners)
	}
}
