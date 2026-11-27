package app

import (
	"reflect"
	"testing"
)

// TestD22_DrivingPortsAreDeclared pins the frozen driving-port declarations
// (D-42): the service interfaces exist and every command carries an IdempotencyKey.
func TestD22_DrivingPortsAreDeclared(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeOf((*CapacityService)(nil)).Elem(), reflect.TypeOf((*LiquidationService)(nil)).Elem(),
		reflect.TypeOf((*AuctionService)(nil)).Elem(), reflect.TypeOf((*EscrowService)(nil)).Elem(),
		reflect.TypeOf((*Scheduler)(nil)).Elem(),
	} {
		if typ.Kind() != reflect.Interface {
			t.Fatalf("%s must be an interface", typ)
		}
	}
	keys := []string{
		RegisterProvider{IdempotencyKey: "k"}.IdempotencyKey, PostCommitment{IdempotencyKey: "k"}.IdempotencyKey,
		CancelCommitment{IdempotencyKey: "k"}.IdempotencyKey, SubmitLiquidation{IdempotencyKey: "k"}.IdempotencyKey,
		CureLiquidation{IdempotencyKey: "k"}.IdempotencyKey, CancelLiquidation{IdempotencyKey: "k"}.IdempotencyKey,
		PlaceBid{IdempotencyKey: "k"}.IdempotencyKey, Deposit{IdempotencyKey: "k"}.IdempotencyKey,
		Withdraw{IdempotencyKey: "k"}.IdempotencyKey,
	}
	for _, k := range keys {
		if k != "k" {
			t.Fatal("command must carry an IdempotencyKey")
		}
	}
}
