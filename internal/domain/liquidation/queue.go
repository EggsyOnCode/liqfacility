package liquidation

// Queue is the LiquidationQueue aggregate root: one per asset. It orders queued
// requests by (eligibility time, sequence number), optionally with the
// shortfall tiebreak of FR-LIQ-07, and offers Enqueue, Remove, Drain and Snapshot.
//
// This declaration freezes only the type's name and package so that ports
// compile (D-18). Lane L3 (M3) adds the unexported fields, the constructor and
// the behaviour methods per SRS 3.2.
type Queue struct{}
