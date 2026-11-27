// Package scenario loads the declarative golden scenarios of testdata/scenarios
// (srs 9.4, FR-BT-02) and drives them end to end over HTTP (milestone M6 exit).
//
// # Driver contract
//
// Run boots the full in-memory system exactly as cmd/liqfacility wires it
// (config, filecalendar, memstore with membus, simledger wrapped by simvenue,
// facility, the facility's event handler subscribed to the bus), with two
// differences that are scenario inputs: the clock is a fakeclock and the halt
// feed is built from the scenario's halts (replayhalts) instead of nohalts. The
// facility is served by the HTTP adapter through net/http/httptest. Every
// scenario action is an HTTP request with the API key of its principal and an
// Idempotency-Key; nothing but the HTTP API (and the setup below) touches the
// services.
//
// Setup before the first instant, in file order: the clock is set to Start;
// positions are opened on the simulated venue and the simulated ledger;
// providers are registered (POST /v1/providers) and funded (POST
// /v1/escrow/{providerId}/deposits). A scenario provider id is a label; the
// real provider id is the one the API returned.
//
// At every instant t = Start + k*Tick up to and including End, in this order:
//
//  1. the clock is set to t;
//  2. the reference feed is refreshed: for each asset the latest price point
//     with at <= t (the path of `prices`, plus each official open inserted as a
//     point at the regular-open instant 09:30 New York of its session) is
//     observed at t on the feed and on the ledger's oracle, unless t lies in a
//     `stale` interval of the asset (from <= t < to), in which case nothing is
//     published for that asset;
//  3. the actions with at == t run in file order through the HTTP API;
//  4. Scheduler.Tick(t) runs.
//
// After step 4 the driver samples, for each asset, the number of scenario
// requests (children included) in state Queued or InAuction (QueueSample).
//
// Action semantics: post_commitment, cancel_commitment (target = the ref of a
// post_commitment), submit_liquidation (health factor 9000 bp, no estimated
// shortfall and eligibility = at unless given), cure and cancel_liquidation
// (target = the ref of a submit_liquidation), place_bid, deposit and withdraw.
// `credential` overrides the principal's API key: "provider:<id>",
// "venue:<id>" or "none". `replay: true` sends the identical request a second
// time with the same Idempotency-Key right after the first. An action the API
// refuses is not a driver error: it is recorded in Report.API with its status
// and error code and the run continues. A transport failure, an unexpected 5xx
// or a Scheduler.Tick error makes Run return an error.
//
// The Report is canonical: slices are in a fixed order, maps have sorted keys
// (encoding/json), money, price and quantity are the domain's decimal strings,
// instants are UTC. Two runs of one scenario produce byte-identical Report.JSON
// (NFR-02, FR-BT-04).
package scenario
