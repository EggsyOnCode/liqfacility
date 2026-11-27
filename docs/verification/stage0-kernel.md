# Verification: stage 0 shared kernel (internal/domain/shared)

Verdict: PASS. RED=3388485, GREEN=c706e38. Verifier is read-only; no source changed.

## Sensors

| Sensor | Result |
|---|---|
| `make ci` (fmt-check, vet, lint, staticcheck, test -race, cover, arch, trace, nofloat, gates-selftest, forge fmt, forge test) | exit 0. shared coverage 96.1% (gate 90%); traceability 2 of 2 IDs; nofloat OK |
| `scripts/gates/test_integrity.sh 3388485 c706e38` | exit 0: no test file changed between RED and GREEN |
| `make mutation` (default: 12 workers) | exit 0. Killed 11, Lived 0, Not covered 14, Timed out 99. Efficacy reported 100% but is not trustworthy: 99 of 124 mutants timed out from worker contention |
| `gremlins unleash --workers 2 --test-cpu 2 --timeout-coefficient 20 ./internal/domain` (rerun, same mutators, `.tools/bin/gremlins` v0.5.0) | Killed 110, Lived 0, Not covered 14, Timed out 0. Efficacy 100%, mutator coverage 88.71% |

## Not-covered mutants (14)

- basispoints.go:31,33 and sequence.go:37,39 are the `case` clauses of `Cmp`. The Go cover profile shows those blocks executed (count 1) and the tests call `Cmp`, so this is a gremlins coverage-attribution quirk, not a test gap.
- price.go:65-69 is the nil branches of `cmpNil` (comparing invalid, zero-value Price/Money/Quantity). Genuinely untested: `cmpNil` 40%, `Price.Cmp` 66.7%, `Money.Sign` 66.7%, `cloneOrNil` 66.7%. Behaviour is correct by reading (nil orders below any value). Low severity.

## Code review against SRS 1.4, 3.3, 6.4, NFR-03, D-12, D-13

- Float: none in non-test code (grep, AST-scan test, nofloat gate all agree).
- Exported fields: none. All value objects are structs with unexported fields; reflect test covers them.
- Immutability: constructors copy the input `big.Int`; accessors (`Micros`, `Units`) return copies; arithmetic allocates new values; `DiscountedPrice` holds only immutable `Price` values. Tests mutate both the input and the returned value and assert the object is unchanged (Price, Money, Quantity, DiscountedPrice), and that `Sequence.Next` does not mutate the receiver.
- Mutable state: no package-level `var`, no `init()`, no goroutines. Only constants and sentinel errors.
- Zero values invalid (Price, Money, Quantity, AssetID, CapacityWindow, Sequence, DiscountedPrice, RoundingMode). `BasisPoints{}` is a valid 0, which matches "Integer 0-10 000". Quantity zero is valid only when constructed (non-nil).
- Rounding direction: `divRound` uses Euclidean `DivMod`, which equals floor for a positive divisor; RoundUp adds 1 when the remainder is non-zero. So RoundDown is floor and RoundUp is ceiling, including for negative Money (table tests: -1 x 50% gives -1 down, 0 up; -3 x 33.33% gives -1 down, 0 up). The mode is validated in every lossy op (`rescale`, `ScaleBP`, `Notional`, `QuantityForMoney`); there is no default. `DiscountedPrice` is hard-wired to RoundDown (D-13) and tests assert floor-not-nearest cases (999999 at 1bp, 10001 at 5000bp), rounding to zero rejected, and a monotonicity property. Notional up/down differ by at most one; the round-trip property asserts that no value is created.
- Overflow: `big.Int` throughout; `Sequence.Next` refuses `MaxUint64` and zero; `NewCapacityWindow` bounds length; `maxDecimals`=255 bounds the exponent in `rescale`. Tests cover huge reference prices and extremes.
- Validation: Price > 0, Quantity >= 0 (also from `PriceFromDecimal`/`QuantityFromDecimal` after rescale), Money non-nil, BasisPoints 0..10000, AssetID non-empty parts, window start < end and 0 < length <= max, Sequence > 0, `QuantityForMoney` rejects negative Money, `Quantity.Sub` rejects negative results. `parseDecimal` is strict (no sign for unsigned, no '+', exponent, whitespace, '.5', '5.', or excess scale digits).

## Observations (non-blocking)

1. `make mutation` with default workers produces mostly TIMED OUT mutants on this machine (12 CPUs), which gremlins does not count against efficacy. The gate can report 100% while barely testing. Consider pinning `--workers`, `--test-cpu` and `--timeout-coefficient` in `scripts/gates/mutation.sh`. The rerun above shows the tests do kill the mutants.
2. `parseDecimal` and `rescale` accept unbounded-length digit strings and `units` (cost grows with input size); acceptable for a domain kernel, but adapters should bound external input.
3. Small untested nil/invalid-operand branches listed above.

## Spec traceability

- 1.4, NFR-03 (no float, big.Int, overflow impossible): met.
- 3.3 and D-12 (immutable big.Int, Price>0 6dp, Quantity>=0 18dp, Money signed 6dp, no exported fields, constructors return (T, error), compare by value): met.
- D-13 and 1.4 (explicit RoundDown/RoundUp, DiscountedPrice rounds down): met.
- 6.4 (zero values invalid, sentinel errors in shared/errors.go, no package state or init or goroutines): met.
