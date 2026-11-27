package capacity

import (
	"reflect"
	"testing"
)

// TestD18_BookAggregateRootIsDeclared pins the frozen declaration so a lane cannot silently rename or remove it
// (D-42); the lane's own tests add the behaviour tests.
func TestD18_BookAggregateRootIsDeclared(t *testing.T) {
	if reflect.TypeOf((*Book)(nil)).Elem().Kind() != reflect.Struct {
		t.Fatal("Book must be a struct")
	}
}
