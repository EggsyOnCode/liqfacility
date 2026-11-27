package shared

import (
	"errors"
	"testing"
)

func TestNFR_08_IdentifiersRejectEmptyAndKeepText(t *testing.T) {
	type idCase struct {
		name  string
		build func(string) (string, bool, error)
	}
	mk := func(name string, build func(string) (string, bool, error)) idCase { return idCase{name, build} }
	cases := []idCase{
		mk("ProviderID", func(s string) (string, bool, error) {
			id, err := NewProviderID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("CommitmentID", func(s string) (string, bool, error) {
			id, err := NewCommitmentID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("ReservationID", func(s string) (string, bool, error) {
			id, err := NewReservationID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("RequestID", func(s string) (string, bool, error) {
			id, err := NewRequestID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("PositionID", func(s string) (string, bool, error) {
			id, err := NewPositionID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("VenueID", func(s string) (string, bool, error) {
			id, err := NewVenueID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("BidID", func(s string) (string, bool, error) {
			id, err := NewBidID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("AuctionID", func(s string) (string, bool, error) {
			id, err := NewAuctionID(s)
			return id.String(), id.IsValid(), err
		}),
		mk("FillID", func(s string) (string, bool, error) {
			id, err := NewFillID(s)
			return id.String(), id.IsValid(), err
		}),
	}
	for _, c := range cases {
		if _, valid, err := c.build(""); err == nil || !errors.Is(err, ErrInvalidValue) || valid {
			t.Errorf("%s: empty id accepted (valid=%v err=%v)", c.name, valid, err)
		}
		txt, valid, err := c.build("abc-1")
		if err != nil || !valid || txt != "abc-1" {
			t.Errorf("%s: got (%q, %v, %v)", c.name, txt, valid, err)
		}
	}
}
