package deck

import (
	"iter"
	"math/rand/v2"
	"slices"
)

type Deck[T any] []T

func (d *Deck[T]) Clone() Deck[T] {
	return slices.Clone(*d)
}

func (d *Deck[T]) Push(item T) {
	*d = append(*d, item)
}

func (d *Deck[T]) Slice() []T {
	return *d
}

// All converts `Deck[T]` into an `iter.Seq[T]` so it can be used with
func (d *Deck[T]) All() iter.Seq[T] {
	return slices.Values(*d)
}

func (d *Deck[T]) Pop() (T, bool) {
	var item T

	if len(*d) == 0 {
		return item, false
	}
	item = (*d)[len(*d)-1]
	*d = (*d)[:len(*d)-1]
	return item, true
}

func (d *Deck[T]) PopN(n uint) ([]T, bool) {
	result := make([]T, 0, min(n, uint(len(*d))))

	for range n {
		item, ok := d.Pop()
		if !ok {
			return result, false
		}
		result = append(result, item)
	}

	return result, true
}

func (d *Deck[T]) Shuffle(rng rand.Source) {
	rand.New(rng).Shuffle(len(*d), func(i, j int) {
		(*d)[i], (*d)[j] = (*d)[j], (*d)[i]
	})
}
