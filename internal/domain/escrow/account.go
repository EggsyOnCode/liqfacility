package escrow

// ProviderAccount is the ProviderAccount aggregate root: one per capital
// provider or registered liquidator (D-19). It is the lock ledger of escrowed
// stablecoins, amounts locked by live commitments and bids, and accrued fees
// (the FeeLedger is part of this aggregate). The on-chain FacilityEscrow is the
// balance truth; this aggregate only mirrors it (D-24). Invariant: locked <=
// escrowed at all times.
//
// This declaration freezes only the type's name and package so that ports
// compile (D-18). Lane L4 (M4) adds the unexported fields, the constructor and
// the behaviour methods per SRS 3.2 and FR-ESC-01..06.
type ProviderAccount struct{}
