package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

var (
	ErrEmptySlice    = errors.New("slice is empty")
	ErrInvalidSize   = errors.New("size must be non-negative")
	ErrInvalidChunks = errors.New("chunks must be positive")
)

type ElementsGenerator interface {
	Generate(size int) ([]int, error)
}

type MaxFinder interface {
	Maximum(data []int) (int, error)
}

type RandomGenerator struct {
	rnd *rand.Rand
}

func NewRandomGenerator(seed int64) *RandomGenerator {
	return &RandomGenerator{rnd: rand.New(rand.NewSource(seed))}
}

func (g *RandomGenerator) Generate(size int) ([]int, error) {
	if size < 0 {
		return nil, ErrInvalidSize
	}
	data := make([]int, size)
	for i := range data {
		data[i] = g.rnd.Int()
	}
	return data, nil
}

type SingleThreadMaxFinder struct{}

func NewSingleThreadMaxFinder() *SingleThreadMaxFinder { return &SingleThreadMaxFinder{} }

func (f *SingleThreadMaxFinder) Maximum(data []int) (int, error) {
	if len(data) == 0 {
		return 0, ErrEmptySlice
	}
	mx := data[0]
	for _, v := range data[1:] {
		if v > mx {
			mx = v
		}
	}
	return mx, nil
}

type ConcurrentMaxFinder struct {
	chunks int
}

func NewConcurrentMaxFinder(chunks int) (*ConcurrentMaxFinder, error) {
	if chunks <= 0 {
		return nil, ErrInvalidChunks
	}
	return &ConcurrentMaxFinder{chunks: chunks}, nil
}

func (f *ConcurrentMaxFinder) Maximum(data []int) (int, error) {
	n := len(data)
	if n == 0 {
		return 0, ErrEmptySlice
	}
	if n == 1 {
		return data[0], nil
	}

	chunks := min(f.chunks, n)
	chunkSize := n / chunks

	partial := make([]int, chunks)
	var wg sync.WaitGroup
	wg.Add(chunks)

	for i := range chunks {
		start := i * chunkSize
		end := start + chunkSize
		if i == chunks-1 {
			end = n
		}
		go func(idx, start, end int) {
			defer wg.Done()
			m := data[start]
			for _, v := range data[start+1 : end] {
				if v > m {
					m = v
				}
			}
			partial[idx] = m
		}(i, start, end)
	}
	wg.Wait()

	result := partial[0]
	for _, v := range partial[1:] {
		if v > result {
			result = v
		}
	}
	return result, nil
}

type Config struct {
	Size   int
	Chunks int
	Seed   int64
}

func DefaultConfig() Config {
	return Config{
		Size:   SIZE,
		Chunks: CHUNKS,
		Seed:   time.Now().UnixNano(),
	}
}

type FindResult struct {
	Max     int
	Elapsed time.Duration
}

type MaxFinderUseCase interface {
	Find(data []int) (FindResult, error)
}

type findMaxUseCase struct {
	finder MaxFinder
}

func NewFindMaxUseCase(finder MaxFinder) MaxFinderUseCase {
	return &findMaxUseCase{finder: finder}
}

func (u *findMaxUseCase) Find(data []int) (FindResult, error) {
	start := time.Now()
	mx, err := u.finder.Maximum(data)
	if err != nil {
		return FindResult{}, err
	}
	return FindResult{Max: mx, Elapsed: time.Since(start)}, nil
}

func generateRandomElements(size int) []int {
	data, _ := NewRandomGenerator(time.Now().UnixNano()).Generate(size)
	return data
}

func maximum(data []int) int {
	mx, _ := NewSingleThreadMaxFinder().Maximum(data)
	return mx
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	finder, err := NewConcurrentMaxFinder(CHUNKS)
	if err != nil {
		return 0
	}
	mx, _ := finder.Maximum(data)
	return mx
}

type NamedUseCase struct {
	Name    string
	UseCase MaxFinderUseCase
}

type Runner struct {
	generator ElementsGenerator
	useCases  []NamedUseCase
	out       io.Writer
}

func NewRunner(generator ElementsGenerator, out io.Writer, useCases ...NamedUseCase) *Runner {
	return &Runner{generator: generator, useCases: useCases, out: out}
}

func (r *Runner) Run(cfg Config) error {
	fmt.Fprintf(r.out, "Генерируем %d целых чисел\n", cfg.Size)
	data, err := r.generator.Generate(cfg.Size)
	if err != nil {
		return fmt.Errorf("generate elements: %w", err)
	}

	for _, uc := range r.useCases {
		fmt.Fprintf(r.out, "Ищем максимальное значение %s\n", uc.Name)
		result, err := uc.UseCase.Find(data)
		if err != nil {
			return fmt.Errorf("%s: %w", uc.Name, err)
		}
		fmt.Fprintf(
			r.out,
			"Максимальное значение элемента: %d\nВремя поиска: %d μs\n\n",
			result.Max, result.Elapsed.Microseconds(),
		)
	}
	return nil
}

func main() {
	cfg := DefaultConfig()

	generator := NewRandomGenerator(cfg.Seed)

	nonConcurrentFinder := NewSingleThreadMaxFinder()
	concurrentFinder, err := NewConcurrentMaxFinder(cfg.Chunks)
	if err != nil {
		log.Fatalf("create concurrent finder: %v", err)
	}

	runner := NewRunner(
		generator,
		os.Stdout,
		NamedUseCase{Name: "в один поток", UseCase: NewFindMaxUseCase(nonConcurrentFinder)},
		NamedUseCase{Name: fmt.Sprintf("в %d потоков", cfg.Chunks), UseCase: NewFindMaxUseCase(concurrentFinder)},
	)

	if err := runner.Run(cfg); err != nil {
		log.Fatalf("run: %v", err)
	}
}
