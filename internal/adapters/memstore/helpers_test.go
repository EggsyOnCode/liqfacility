package memstore_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/capacity"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func porttestBook(t testing.TB, a shared.AssetID) *capacity.Book {
	t.Helper()
	b, err := capacity.NewBook(a, capacity.Config{ReservationTTL: 15 * time.Minute, MaxWindow: 72 * time.Hour, LeadTime: time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	return b
}
