package liquidation

import (
	"reflect"
	"testing"
)

// TestD18_RequestAndQueueAggregateRootsAreDeclared pins the frozen declaration so a lane cannot silently rename or remove it
// (D-42); the lane's own tests add the behaviour tests.
func TestD18_RequestAndQueueAggregateRootsAreDeclared(t *testing.T) {
	if reflect.TypeOf((*Request)(nil)).Elem().Kind() != reflect.Struct {
		t.Fatal("Request must be a struct")
	}
	if reflect.TypeOf((*Queue)(nil)).Elem().Kind() != reflect.Struct {
		t.Fatal("Queue must be a struct")
	}
}
