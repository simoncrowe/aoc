package combos

import (
	"iter"
	"slices"
)

func Product[T any](values []T, n int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		if n == 0 || len(values) == 0 {
			return
		}

		indices := make([]int, n)
		out := make([]T, n)

		for {
			for i := range n {
				out[i] = values[indices[i]]
			}

			if !yield(slices.Clone(out)) {
				return
			}

			indices[n-1] += 1
			for i := n - 1; i > 0; i-- {
				if indices[i] == len(values) {
					indices[i-1]++
					indices[i] = 0
				}
			}
			if indices[0] == len(values) {
				return
			}
		}
	}
}
