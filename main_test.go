package main

import (
	"errors"
	"testing"
)

func TestRandomGenerator_Generate(t *testing.T) {
	g := NewRandomGenerator(42)

	t.Run("zero size", func(t *testing.T) {
		data, err := g.Generate(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != 0 {
			t.Errorf("want len=0, got %d", len(data))
		}
	})

	t.Run("negative size", func(t *testing.T) {
		if _, err := g.Generate(-1); !errors.Is(err, ErrInvalidSize) {
			t.Errorf("want ErrInvalidSize, got %v", err)
		}
	})

	t.Run("positive size", func(t *testing.T) {
		const size = 1000
		data, err := g.Generate(size)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(data) != size {
			t.Errorf("want len=%d, got %d", size, len(data))
		}
		for i, v := range data {
			if v < 0 {
				t.Errorf("element[%d]=%d is negative", i, v)
			}
		}
	})

	t.Run("deterministic with same seed", func(t *testing.T) {
		a, _ := NewRandomGenerator(7).Generate(50)
		b, _ := NewRandomGenerator(7).Generate(50)
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("mismatch at %d: %d != %d", i, a[i], b[i])
			}
		}
	})
}

func TestSingleThreadMaxFinder_Maximum(t *testing.T) {
	finder := NewSingleThreadMaxFinder()

	tests := []struct {
		name    string
		data    []int
		want    int
		wantErr error
	}{
		{"nil slice", nil, 0, ErrEmptySlice},
		{"empty slice", []int{}, 0, ErrEmptySlice},
		{"single element", []int{42}, 42, nil},
		{"max at start", []int{100, 1, 2, 3}, 100, nil},
		{"max at end", []int{1, 2, 3, 100}, 100, nil},
		{"max in middle", []int{1, 5, 9, 3, 2}, 9, nil},
		{"duplicates", []int{7, 7, 7}, 7, nil},
		{"zeros", []int{0, 0, 0}, 0, nil},
		{"mixed", []int{3, 1, 4, 1, 5, 9, 2, 6}, 9, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := finder.Maximum(tt.data)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err: got %v, want %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("got=%d, want=%d", got, tt.want)
			}
		})
	}
}

func TestNewConcurrentMaxFinder_InvalidChunks(t *testing.T) {
	for _, chunks := range []int{0, -1, -100} {
		if _, err := NewConcurrentMaxFinder(chunks); !errors.Is(err, ErrInvalidChunks) {
			t.Errorf("chunks=%d: want ErrInvalidChunks, got %v", chunks, err)
		}
	}
}

func TestConcurrentMaxFinder_Maximum(t *testing.T) {
	finder, err := NewConcurrentMaxFinder(8)
	if err != nil {
		t.Fatalf("init: %v", err)
	}

	largeData := make([]int, 1000)
	for i := range largeData {
		largeData[i] = i
	}
	largeData[777] = 999_999

	tests := []struct {
		name    string
		data    []int
		want    int
		wantErr error
	}{
		{"nil slice", nil, 0, ErrEmptySlice},
		{"empty slice", []int{}, 0, ErrEmptySlice},
		{"single element", []int{42}, 42, nil},
		{"fewer than chunks", []int{1, 5, 3}, 5, nil},
		{"exactly chunks", []int{1, 9, 3, 8, 2, 7, 6, 4}, 9, nil},
		{"large slice", largeData, 999_999, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := finder.Maximum(tt.data)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err: got %v, want %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Errorf("got=%d, want=%d", got, tt.want)
			}
		})
	}
}

func TestFindersAgree(t *testing.T) {
	gen := NewRandomGenerator(42)
	data, err := gen.Generate(100_000)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	seq := NewSingleThreadMaxFinder()
	conc, _ := NewConcurrentMaxFinder(8)

	want, err := seq.Maximum(data)
	if err != nil {
		t.Fatalf("seq: %v", err)
	}
	got, err := conc.Maximum(data)
	if err != nil {
		t.Fatalf("conc: %v", err)
	}
	if want != got {
		t.Errorf("finders disagree: seq=%d, conc=%d", want, got)
	}
}

func TestGenerateRandomElements(t *testing.T) {
	t.Run("zero size", func(t *testing.T) {
		if got := generateRandomElements(0); len(got) != 0 {
			t.Errorf("want len=0, got %d", len(got))
		}
	})
	t.Run("positive size", func(t *testing.T) {
		const size = 100
		if got := generateRandomElements(size); len(got) != size {
			t.Errorf("want len=%d, got %d", size, len(got))
		}
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", nil, 0},
		{"single", []int{42}, 42},
		{"normal", []int{1, 5, 3}, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("got=%d, want=%d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	largeData := make([]int, 1000)
	largeData[500] = 100

	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty", nil, 0},
		{"single", []int{42}, 42},
		{"normal", []int{1, 5, 3}, 5},
		{"large", largeData, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("got=%d, want=%d", got, tt.want)
			}
		})
	}
}
