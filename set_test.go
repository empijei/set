package set

import (
	"slices"
	"testing"

	"github.com/empijei/tst"
)

func TestSet(t *testing.T) {
	tst.Go(t)

	t.Run("New and Basic Operations", func(t *testing.T) {
		s := New(1, 2, 3)
		tst.Is(3, s.Len(), t)
		tst.Be(s.Has(1), t)
		tst.Be(s.Has(2), t)
		tst.Be(s.Has(3), t)
		tst.Be(!s.Has(4), t)

		s.Insert(4)
		tst.Is(4, s.Len(), t)
		tst.Be(s.Has(4), t)

		s.Delete(2)
		tst.Is(3, s.Len(), t)
		tst.Be(!s.Has(2), t)
	})

	t.Run("Clone", func(t *testing.T) {
		s1 := New(1, 2)
		s2 := s1.Clone()
		tst.Is(s1, s2, t)

		s1.Insert(3)
		tst.Be(!s2.Has(3), t)
	})

	t.Run("Equals", func(t *testing.T) {
		s1 := New(1, 2, 3)
		s2 := New(3, 2, 1)
		s3 := New(1, 2)

		tst.Be(s1.Equals(s2), t)
		tst.Be(!s1.Equals(s3), t)
	})

	t.Run("HasSubset", func(t *testing.T) {
		s1 := New(1, 2, 3)
		s2 := New(1, 2)
		s3 := New(1, 4)

		tst.Be(s1.HasSubset(s2), t)
		tst.Be(!s1.HasSubset(s3), t)
		tst.Be(s1.HasSubset(New[int]()), t)
	})

	t.Run("Union", func(t *testing.T) {
		s1 := New(1, 2)
		s2 := New(2, 3)
		s1.Union(s2)

		tst.Is(New(1, 2, 3), s1, t)
	})

	t.Run("Subtract", func(t *testing.T) {
		s1 := New(1, 2, 3)
		s2 := New(2, 4)
		s1.Subtract(s2)

		tst.Is(New(1, 3), s1, t)
	})

	t.Run("Intersect", func(t *testing.T) {
		s1 := New(1, 2, 3)
		s2 := New(2, 3, 4)
		s1.Intersect(s2)

		tst.Is(New(2, 3), s1, t)
	})

	t.Run("Collect and All", func(t *testing.T) {
		input := []int{1, 2, 3, 2, 1}
		s := Collect(slices.Values(input))
		tst.Is(3, s.Len(), t)

		got := slices.Sorted(s.All())
		tst.Is([]int{1, 2, 3}, got, t)
	})
}
