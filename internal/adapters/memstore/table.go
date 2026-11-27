package memstore

import "fmt"

import "github.com/EggsyOnCode/liqfacility/internal/domain/shared"

// entry is one stored aggregate: its value, version and creation index.
type entry[V any] struct {
	val     V
	version uint64
	created uint64
}

// table is the committed state of one repository.
type table[K comparable, V any] struct {
	clone func(V) V
	data  map[K]entry[V]
	next  uint64
}

func newTable[K comparable, V any](clone func(V) V) *table[K, V] {
	return &table[K, V]{clone: clone, data: map[K]entry[V]{}}
}

// view is a transaction's window onto a table: committed rows overlaid by the
// transaction's own writes, which reach the table only on commit.
type view[K comparable, V any] struct {
	base *table[K, V]
	over map[K]entry[V]
}

func newView[K comparable, V any](base *table[K, V]) *view[K, V] {
	return &view[K, V]{base: base, over: map[K]entry[V]{}}
}

func (v *view[K, V]) get(k K) (entry[V], bool) {
	if e, ok := v.over[k]; ok {
		return e, true
	}
	e, ok := v.base.data[k]
	return e, ok
}

// load returns an independent copy of the row and its version.
func (v *view[K, V]) load(k K) (V, uint64, error) {
	e, ok := v.get(k)
	if !ok {
		var zero V
		return zero, 0, fmt.Errorf("%w: %v", shared.ErrNotFound, k)
	}
	return v.base.clone(e.val), e.version, nil
}

// save stores a copy of val when expected is the stored version (0 creates).
func (v *view[K, V]) save(k K, val V, expected uint64) error {
	e, ok := v.get(k)
	cur := uint64(0)
	if ok {
		cur = e.version
	}
	if cur != expected {
		return fmt.Errorf("%w: %v is at version %d, expected %d", shared.ErrConflict, k, cur, expected)
	}
	if !ok {
		v.base.next++
		e.created = v.base.next
	}
	e.val, e.version = v.base.clone(val), cur+1
	v.over[k] = e
	return nil
}

// each calls fn for every row of the merged view; order is unspecified.
func (v *view[K, V]) each(fn func(k K, e entry[V])) {
	for k, e := range v.base.data {
		if o, ok := v.over[k]; ok {
			e = o
		}
		fn(k, e)
	}
	for k, e := range v.over {
		if _, ok := v.base.data[k]; !ok {
			fn(k, e)
		}
	}
}

func (v *view[K, V]) commit() {
	for k, e := range v.over {
		v.base.data[k] = e
	}
}
