// Package ports declares the driven-port interfaces of the application layer (Clock, PriceFeed, Settlement, VenueGateway and others) and their DTOs. It may import domain aggregates.
//
// Value rule (D-62): every shared.Money and shared.Quantity a port accepts or
// returns is a valid value. A field documented as "zero" holds shared.ZeroMoney()
// or shared.ZeroQuantity(), never the unset Money{} or Quantity{}, which are
// invalid.
//
// Ordering rule (D-66): every list a port returns has a documented order, and
// where none is documented it is ascending by the element's ID string (bytewise).
package ports
