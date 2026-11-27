package fakeclock_test

import (
	"sync"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/adapters/clock/fakeclock"
)

var start = time.Date(2026, 1, 9, 21, 0, 0, 0, time.UTC)

func TestNFR_02_FakeClockHoldsStartUntilMoved(t *testing.T) {
	c := fakeclock.New(start)
	first, second := c.Now(), c.Now()
	if !first.Equal(start) || !second.Equal(start) {
		t.Fatal("fake clock must not drift")
	}
}

func TestNFR_02_FakeClockNormalisesToUTC(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("no tzdata")
	}
	c := fakeclock.New(start.In(ny))
	if c.Now().Location() != time.UTC {
		t.Fatalf("location = %v", c.Now().Location())
	}
	c.Set(start.In(ny))
	if c.Now().Location() != time.UTC || !c.Now().Equal(start) {
		t.Fatal("Set must normalise to UTC")
	}
}

func TestNFR_02_FakeClockAdvanceAndSet(t *testing.T) {
	c := fakeclock.New(start)
	if got := c.Advance(15 * time.Minute); !got.Equal(start.Add(15 * time.Minute)) {
		t.Fatalf("Advance returned %v", got)
	}
	if !c.Now().Equal(start.Add(15 * time.Minute)) {
		t.Fatal("Advance did not stick")
	}
	c.Set(start.Add(-time.Hour))
	if !c.Now().Equal(start.Add(-time.Hour)) {
		t.Fatal("Set backwards failed")
	}
	c.Advance(-time.Hour)
	if !c.Now().Equal(start.Add(-2 * time.Hour)) {
		t.Fatal("negative Advance failed")
	}
}

func TestNFR_02_FakeClockConcurrentUse(t *testing.T) {
	c := fakeclock.New(start)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Advance(time.Second)
			_ = c.Now()
		}()
	}
	wg.Wait()
	if !c.Now().Equal(start.Add(50 * time.Second)) {
		t.Fatalf("lost updates: %v", c.Now())
	}
}
