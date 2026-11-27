// Package idgen holds the deterministic IDGenerator and SequenceSource adapters (NFR-02, FR-BT-04).
package idgen

import (
	"context"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

// Generator is the deterministic ports.IDGenerator: "<prefix>-<n>" with n the
// call count from 1, zero-padded to eight digits (D-L8-07). Safe for concurrent use.
type Generator struct{}

var _ ports.IDGenerator = (*Generator)(nil)

// New returns a Generator that starts at 1.
func New(prefix string) *Generator { panic("unimplemented: idgen.New") }

// New implements ports.IDGenerator.
func (g *Generator) New() string { panic("unimplemented: idgen.Generator.New") }

// SequenceSource is the deterministic ports.SequenceSource: 1, 2, 3, ... Safe for concurrent use.
type SequenceSource struct{}

var _ ports.SequenceSource = (*SequenceSource)(nil)

// NewSequenceSource returns a source whose first Next is 1.
func NewSequenceSource() *SequenceSource { panic("unimplemented: idgen.NewSequenceSource") }

// Next implements ports.SequenceSource.
func (s *SequenceSource) Next(ctx context.Context) (shared.Sequence, error) {
	panic("unimplemented: idgen.SequenceSource.Next")
}
