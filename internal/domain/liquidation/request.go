package liquidation

// Request is the LiquidationRequest aggregate root: one per request. It moves
// through the ten states of shared.RequestState (D-14, D-23) and carries its
// eligibility time and global Sequence, which together define FIFO order (I5).
//
// This declaration freezes only the type's name and package so that ports
// compile (D-18). Lane L3 (M3) adds the unexported fields, the constructor and
// the behaviour methods (reserve, fill, settle, queue, cure, cancel, ...) per
// SRS 3.2 and 5.1. Every transition returns the events it raised and never
// reads the wall clock; invalid transitions return shared.ErrInvalidTransition.
type Request struct{}
