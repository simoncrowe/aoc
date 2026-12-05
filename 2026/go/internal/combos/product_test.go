package combos

import (
	"fmt"
	"iter"
	"slices"
	"testing"
)

func collect[T any](seq iter.Seq[[]T]) (combos [][]T) {
	for c := range seq {
		combos = append(combos, slices.Clone(c))
	}
	return combos
}

func TestProductOrder(t *testing.T) {
	got := collect(Product([]string{"a", "b"}, 2))
	want := [][]string{{"a", "a"}, {"a", "b"}, {"b", "a"}, {"b", "b"}}

	if !slices.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestProductCountAndUnique(t *testing.T) {
	tests := []struct{ k, n, want int }{
		{1, 3, 1},
		{2, 3, 8},
		{3, 4, 81},
		{5, 1, 5},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("k=%d,n=%d", tc.k, tc.n), func(t *testing.T) {
			values := make([]int, tc.k)
			for i := range values {
				values[i] = i
			}

			got := collect(Product(values, tc.n))
			if len(got) != tc.want {
				t.Fatalf("got %d combos, want %d", len(got), tc.want)
			}

			seen := map[string]bool{}
			for _, c := range got {
				if len(c) != tc.n {
					t.Fatalf("combo %v has length %d, want %d", c, len(c), tc.n)
				}
				key := fmt.Sprint(c)
				if seen[key] {
					t.Fatalf("duplicate combo %v", c)
				}
				seen[key] = true
			}
		})
	}
}

func TestProductEarlyBreak(t *testing.T) {
	count := 0
	for range Product([]int{1, 2, 3}, 3) {
		count++
		if count == 2 {
			break
		}
	}
	if count != 2 {
		t.Errorf("got %d iterations, want 2", count)
	}
}
