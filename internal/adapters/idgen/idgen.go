// Package idgen holds the deterministic IDGenerator and SequenceSource adapters (NFR-02, FR-BT-04).
package idgen

import (
	"context"
	"fmt"
	"sync"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Generator is the deterministic ports.IDGenerator: "<prefix>-<n>" with n the
// call count from 1, zero-padded to eight digits (D-L8-07). Safe for concurrent use.
type Generator struct {
	mu     sync.Mutex
	prefix string
	n      uint64
}

var _ ports.IDGenerator = (*Generator)(nil)

// New returns a Generator that starts at 1.
func New(prefix string) *Generator { return &Generator{prefix: prefix} }

// New implements ports.IDGenerator.
func (g *Generator) New() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.n++
	return fmt.Sprintf("%s-%08d", g.prefix, g.n)
}

// SequenceSource is the deterministic ports.SequenceSource: 1, 2, 3, ... Safe for concurrent use.
type SequenceSource struct {
	mu sync.Mutex
	n  uint64
}

var _ ports.SequenceSource = (*SequenceSource)(nil)

// NewSequenceSource returns a source whose first Next is 1.
func NewSequenceSource() *SequenceSource { return &SequenceSource{} }

// Next implements ports.SequenceSource.
func (s *SequenceSource) Next(context.Context) (shared.Sequence, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	return shared.NewSequence(s.n)
}
