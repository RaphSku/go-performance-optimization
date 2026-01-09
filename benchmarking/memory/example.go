package benchmarking

import (
	"math/rand"
	"strings"
	"sync"
	"time"
)

type RandomParser struct {
	tokens []string

	random *rand.Rand
}

func (r *RandomParser) Parse(s string) {
	for _, c := range s {
		r.tokens = append(r.tokens, string(rune(int(c)+r.random.Intn(32))))
	}
}

func (r *RandomParser) Reset() {
	r.tokens = r.tokens[:0]
}

func InefficientParsing(s string) string {
	parser := RandomParser{
		random: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	parser.Parse(s)

	return strings.Join(parser.tokens, "")
}

var pool = sync.Pool{
	New: func() any {
		return &RandomParser{
			tokens: make([]string, 0, 16),
			random: rand.New(rand.NewSource(time.Now().UnixNano())),
		}
	},
}

func EfficientParsing(s string) string {
	parser := pool.Get().(*RandomParser)
	parser.Reset()
	defer pool.Put(parser)

	parser.Parse(s)

	return strings.Join(parser.tokens, "")
}
