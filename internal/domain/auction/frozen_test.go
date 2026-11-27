package auction

import (
	"reflect"
	"testing"
)

// TestD18_AuctionAggregateRootIsDeclared pins the frozen declaration so a lane cannot silently rename or remove it
// (D-42); the lane's own tests add the behaviour tests.
func TestD18_AuctionAggregateRootIsDeclared(t *testing.T) {
	if reflect.TypeOf((*Auction)(nil)).Elem().Kind() != reflect.Struct {
		t.Fatal("Auction must be a struct")
	}
}
