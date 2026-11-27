package capacity

// Book is the CapacityBook aggregate root: one per asset (D-15). It holds the
// asset's live Commitments and their Reservations so that allocation is atomic
// and two requests can never reserve the same capacity. Expired and fully
// consumed commitments are pruned from the live set (D-15).
//
// This declaration freezes only the type's name, package and pointer identity
// so that ports compile (D-18). Lane L2 (M2) adds the unexported fields, the
// constructor and the behaviour methods (Post, Reserve, Release, Consume,
// Cancel, Tick, Version) per SRS 3.2 and 6.4. The repository (ports.CapacityBookRepo)
// hands out an independent copy on Load and persists it on Save with an
// optimistic version check (NFR-04).
type Book struct{}
