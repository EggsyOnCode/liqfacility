package nohalts

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
	"github.com/EggsyOnCode/liqfacility/internal/ports"
)

var _ ports.HaltFeed = (*Feed)(nil)

func TestFR_MKT_03_NoHaltsReportsNothing(t *testing.T) {
	f := New()
	now := time.Date(2026, 1, 12, 15, 0, 0, 0, time.UTC)
	act, err := f.ActiveHalts(context.Background(), now)
	if err != nil || len(act) != 0 {
		t.Fatalf("ActiveHalts: %v %v", act, err)
	}
	for _, w := range [][2]time.Time{{now, now.Add(time.Hour)}, {now, now}, {now.Add(-24 * 365 * time.Hour), now.Add(24 * 365 * time.Hour)}} {
		hs, err := f.HaltsBetween(context.Background(), w[0], w[1])
		if err != nil || len(hs) != 0 {
			t.Fatalf("HaltsBetween: %v %v", hs, err)
		}
	}
}

func TestD51_NoHaltsRejectsReversedWindow(t *testing.T) {
	now := time.Date(2026, 1, 12, 15, 0, 0, 0, time.UTC)
	if _, err := New().HaltsBetween(context.Background(), now, now.Add(-time.Second)); !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("got %v, want ErrInvalidValue", err)
	}
}
