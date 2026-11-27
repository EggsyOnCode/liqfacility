package auction

// Auction is the ReopeningAuction aggregate root: one per asset per reopening
// event. It snapshots the queue as sell orders, collects bids until cutoff and
// clears at one uniform price (I8) while respecting every floor (I9). Its state
// is a shared.AuctionState.
//
// This declaration freezes only the type's name and package so that ports
// compile (D-18). Lane L5 (M5) adds the unexported fields, the constructor, the
// behaviour methods (Open, PlaceBid, Withdraw, Clear) and the clearing algorithm
// per SRS 3.2 and FR-AUC-01..08.
type Auction struct{}
