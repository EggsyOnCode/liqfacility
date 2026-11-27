package systemclock_test

import (
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/systemclock"
)

func TestD06_SystemClockReportsUTCNearWallClock(t *testing.T) {
	before := time.Now()
	got := systemclock.New().Now()
	after := time.Now()
	if got.Location() != time.UTC {
		t.Fatalf("location = %v, want UTC", got.Location())
	}
	if got.Before(before.Add(-time.Second)) || got.After(after.Add(time.Second)) {
		t.Fatalf("Now() = %v outside [%v, %v]", got, before, after)
	}
}
