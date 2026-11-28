package slices

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	assert := func(t *testing.T, got, want int, given []int) {
		t.Helper()

		if got != want {
			t.Errorf("got %d want %d, given %v", got, want, given)
		}
	}

	t.Run("collection of any size", func(t *testing.T) {
		numbers := []int{1, 2, 3, 4, 5}
		got := Sum(numbers)
		want := 15

		assert(t, got, want, numbers)
	})

	t.Run("empty collection", func(t *testing.T) {
		var numbers []int
		got := Sum(numbers)
		want := 0

		assert(t, got, want, numbers)
	})
}

func TestSumAll(t *testing.T) {
	numbers := []int{1, 2, 3}
	otherNumbers := []int{5, 10, 2}
	got := SumAll(numbers, otherNumbers)
	want := []int{6, 17}

	assertSlices(t, got, want, numbers, otherNumbers)
}

func BenchmarkTestSumAll(b *testing.B) {
	for b.Loop() {
		SumAll([]int{3, 5, 8}, []int{2, 2, 2, 2}, []int{3, 4, 8})
	}
}

func TestSumAllTails(t *testing.T) {
	t.Run("sum of all tails", func(t *testing.T) {
		numbers := []int{1, 2, 3}
		otherNumbers := []int{5, 10, 2}
		got := SumAllTails(numbers, otherNumbers)
		want := []int{5, 12}

		assertSlices(t, got, want, numbers, otherNumbers)
	})

	t.Run("sum of all tails with empty slice", func(t *testing.T) {
		numbers := []int{1, 2, 3}
		otherNumbers := []int{}
		got := SumAllTails(numbers, otherNumbers)
		want := []int{5, 0}

		assertSlices(t, got, want, numbers, otherNumbers)
	})
}

func assertSlices(t *testing.T, got, want, given1, given2 []int) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("got %v want %v, given %v %v", got, want, given1, given2)
	}
}
