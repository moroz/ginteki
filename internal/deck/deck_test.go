package deck

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/moroz/ginteki/cards"
	"github.com/stretchr/testify/assert"
)

func TestDeck_Shuffle(t *testing.T) {
	initialRng := *rand.NewPCG(42, 43)
	initialDeck := Deck[cards.Card]{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}

	t.Run("copy of RNG is equal to the original", func(t *testing.T) {
		rng := initialRng
		assert.Equal(t, initialRng, rng)
	})

	t.Run("copy of deck is equal to the original", func(t *testing.T) {
		deck := initialDeck.Clone()
		assert.Equal(t, initialDeck, deck)
	})

	t.Run("shuffling a deck advances RNG state", func(t *testing.T) {
		deck := initialDeck.Clone()
		rng := initialRng
		deck.Shuffle(&rng)
		assert.NotEqual(t, initialRng, rng)
	})

	t.Run("shuffled deck contains the same set of cards", func(t *testing.T) {
		deck := initialDeck.Clone()
		rng := initialRng
		deck.Shuffle(&rng)

		sortedInitialDeck := slices.Sorted(initialDeck.All())
		sortedShuffledDeck := slices.Sorted(deck.All())

		assert.EqualValues(t, sortedInitialDeck, sortedShuffledDeck)
	})

	t.Run("shuffling the same deck with the same RNG returns the same permutation", func(t *testing.T) {
		deckA := initialDeck.Clone()
		deckB := initialDeck.Clone()

		rng := initialRng
		deckA.Shuffle(&rng)
		rng = initialRng
		deckB.Shuffle(&rng)

		assert.NotEqual(t, initialDeck, deckA)
		assert.NotEqual(t, initialDeck, deckB)

		assert.Equal(t, deckA, deckB)
	})

	t.Run("shuffling with different PCG seed returns a different permutation", func(t *testing.T) {
		deckA := initialDeck.Clone()
		rngA := initialRng
		deckA.Shuffle(&rngA)

		deckB := initialDeck.Clone()
		rngB := *rand.NewPCG(420, 69)
		deckB.Shuffle(&rngB)

		assert.NotEqual(t, initialDeck, deckA)
		assert.NotEqual(t, initialDeck, deckB)
		assert.NotEqual(t, deckA, deckB)
	})

	t.Run("shuffling with a different source of randomness returns a different permutation", func(t *testing.T) {
		deckA := initialDeck.Clone()
		pcg := initialRng
		deckA.Shuffle(&pcg)

		var seed [32]byte
		for i := range seed {
			seed[i] = 0x5C
		}
		deckB := initialDeck.Clone()
		chachaSource := rand.NewChaCha8(seed)
		deckB.Shuffle(chachaSource)

		// Pedantic Codex mentioned that these three lines introduce the assumption that different sources of randomness must produce different permutations. Although technically true, with 10 cards, the number of possible permutations grows to 10! = 3_628_000, so the odds of a collision are negligible.
		assert.NotEqual(t, initialDeck, deckA)
		assert.NotEqual(t, initialDeck, deckB)
		assert.NotEqual(t, deckA, deckB)
	})
}
