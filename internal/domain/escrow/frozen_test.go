package escrow

import (
	"reflect"
	"testing"
)

// TestD18_ProviderAccountAggregateRootIsDeclared pins the frozen declaration so a lane cannot silently rename or remove it
// (D-42); the lane's own tests add the behaviour tests.
func TestD18_ProviderAccountAggregateRootIsDeclared(t *testing.T) {
	if reflect.TypeOf((*ProviderAccount)(nil)).Elem().Kind() != reflect.Struct {
		t.Fatal("ProviderAccount must be a struct")
	}
}
