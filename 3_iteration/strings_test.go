package iteration

import (
	"strings"
	"testing"
)

func TestContains(t *testing.T) {
	t.Run("char true", func(t *testing.T) {
		got := strings.Contains("hop hey A", "A")
		want := true

		assertBool(t, got, want)
	})

	t.Run("char false", func(t *testing.T) {
		got := strings.Contains("hop hey A", "b")
		want := false

		assertBool(t, got, want)
	})

	t.Run("num true", func(t *testing.T) {
		got := strings.Contains("hop3hey A", "3")
		want := true

		assertBool(t, got, want)
	})

	t.Run("substr", func(t *testing.T) {
		got := strings.Contains("hophey lalaley", "hop")
		want := true

		assertBool(t, got, want)
	})
}

func assertBool(t *testing.T, got bool, want bool) {
	t.Helper()

	if got != want {
		t.Errorf("got %t want %t", got, want)
	}
}
