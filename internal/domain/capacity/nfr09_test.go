package capacity

import (
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/domain/events"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

const nfr09Commitments = 10_000

// nfr09Book builds a book with n Active commitments of ample size and varied
// discounts, so that Reserve has to walk a realistic price-priority order.
func nfr09Book(tb testing.TB, n int, startIdx int, start, end time.Time) *Book {
	tb.Helper()
	b, err := NewBook(testAsset(), cfg)
	if err != nil {
		tb.Fatal(err)
	}
	for i := 0; i < n; i++ {
		s := pspec(startIdx+i, 1_000_000, int64(1+(i*37)%5000), start, end)
		if _, err := b.Post(s, t0.Add(time.Duration(i)*time.Millisecond)); err != nil {
			tb.Fatalf("Post %d: %v", i, err)
		}
	}
	if _, err := b.Activate(start, mustPrice("10")); err != nil {
		tb.Fatal(err)
	}
	if b.LiveCount() != n {
		tb.Fatalf("LiveCount = %d, want %d", b.LiveCount(), n)
	}
	return b
}

func reserveOnce(tb testing.TB, b *Book, i int, now time.Time) {
	evs, err := b.Reserve(shared.RequestID(fmt.Sprintf("req-%d", i)), pq(3), now)
	if err != nil {
		tb.Fatalf("Reserve %d: %v", i, err)
	}
	if len(of[events.CapacityReserved](evs)) != 1 {
		tb.Fatalf("Reserve %d raised %v", i, names(evs))
	}
}

func p99(d []time.Duration) time.Duration {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[(len(d)*99+99)/100-1]
}

// BenchmarkNFR_09_Reserve measures one Reserve against a book of 10 000 live commitments.
func BenchmarkNFR_09_Reserve(b *testing.B) {
	book := nfr09Book(b, nfr09Commitments, 0, winStart, winEnd)
	now := winStart.Add(time.Minute)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reserveOnce(b, book, i, now)
	}
}

// TestNFR_09_ReserveP99Under5msWith10000Commitments asserts the SRS bound with a
// measured percentile (in-memory book, 10 000 live commitments).
func TestNFR_09_ReserveP99Under5msWith10000Commitments(t *testing.T) {
	book := nfr09Book(t, nfr09Commitments, 0, winStart, winEnd)
	now := winStart.Add(time.Minute)
	const samples = 2000
	d := make([]time.Duration, 0, samples)
	for i := 0; i < samples; i++ {
		start := time.Now()
		_, err := book.Reserve(shared.RequestID(fmt.Sprintf("req-%d", i)), pq(3), now)
		d = append(d, time.Since(start))
		if err != nil {
			t.Fatal(err)
		}
	}
	got := p99(d)
	t.Logf("Reserve over %d live commitments: p99 = %v over %d samples", nfr09Commitments, got, samples)
	if got >= 5*time.Millisecond {
		t.Fatalf("NFR-09: Reserve p99 = %v, want < 5ms", got)
	}
}

// TestNFR_09_ReserveStaysFastAsTheBookAges (D-15): 10 000 expired commitments are
// pruned, and the bound still holds with 10 000 live ones added afterwards.
func TestNFR_09_ReserveStaysFastAsTheBookAges(t *testing.T) {
	oldStart := winStart.Add(-200 * time.Hour)
	oldEnd := oldStart.Add(48 * time.Hour)
	book, err := NewBook(testAsset(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < nfr09Commitments; i++ {
		if _, err := book.Post(pspec(i, 10, 100, oldStart, oldEnd), oldStart.Add(-2*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := book.Activate(oldStart, mustPrice("10")); err != nil {
		t.Fatal(err)
	}
	if evs, err := book.Tick(oldEnd); err != nil || len(of[events.CommitmentExpired](evs)) != nfr09Commitments {
		t.Fatalf("Tick expired %d commitments (err %v), want %d", len(of[events.CommitmentExpired](evs)), err, nfr09Commitments)
	}
	if book.LiveCount() != 0 {
		t.Fatalf("LiveCount after expiry = %d, want 0 (pruned)", book.LiveCount())
	}
	for i := 0; i < nfr09Commitments; i++ {
		s := pspec(nfr09Commitments+i, 1_000_000, int64(1+(i*37)%5000), winStart, winEnd)
		if _, err := book.Post(s, t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := book.Activate(winStart, mustPrice("10")); err != nil {
		t.Fatal(err)
	}
	now := winStart.Add(time.Minute)
	d := make([]time.Duration, 0, 1000)
	for i := 0; i < 1000; i++ {
		start := time.Now()
		_, err := book.Reserve(shared.RequestID(fmt.Sprintf("req-%d", i)), pq(3), now)
		d = append(d, time.Since(start))
		if err != nil {
			t.Fatal(err)
		}
	}
	got := p99(d)
	t.Logf("aged book: Reserve p99 = %v", got)
	if got >= 5*time.Millisecond {
		t.Fatalf("NFR-09: aged-book Reserve p99 = %v, want < 5ms", got)
	}
}
