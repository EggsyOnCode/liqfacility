// Package app declares the driving ports of the facility: the application
// service interfaces (CapacityService, LiquidationService, AuctionService,
// EscrowService, Scheduler) and their command and view structs. HTTP handlers,
// the CLI, the backtest harness and the evm watcher call these interfaces and
// nothing else does. The use-case implementations live in the sub-packages
// capacity, liquidation, auction, escrow and scheduler.
package app
