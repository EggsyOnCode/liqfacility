// Package events defines the DomainEvent interface and the domain event types raised by aggregates; contexts collaborate only through these events.
//
// Value rule (D-62): every shared.Money and shared.Quantity field of an event is
// a valid value. A field documented as "zero" holds shared.ZeroMoney() or
// shared.ZeroQuantity(), never the unset Money{} or Quantity{}, which are
// invalid. The documented exception is a shared.Price field that does not apply
// (AuctionCleared.ClearingPrice without a clearing), which is the unset Price.
package events
