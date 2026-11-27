package http

import (
	"net/url"
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// The boundary parsers: raw JSON (already strictly parsed) or query string to
// command, validated here and again by the value-object constructors (NFR-08).

func parseRegister(body any, key string) (app.RegisterProvider, error) {
	f := newFields(body)
	c := app.RegisterProvider{IdempotencyKey: key, DisplayName: f.str("displayName"), SettlementAddress: f.str("settlementAddress")}
	return c, f.done()
}

// ownerField reads the optional body member naming the acting principal and
// refuses a different one (NFR-07).
func ownerField(f *fields, name, principal string) error {
	if v, present := f.optionalID(name); present && v != principal {
		return forbidden()
	}
	return nil
}

func parsePostCommitment(body any, key, provider string, maxWindow time.Duration) (app.PostCommitment, error) {
	f := newFields(body)
	if err := ownerField(f, "providerId", provider); err != nil {
		return app.PostCommitment{}, err
	}
	c := app.PostCommitment{IdempotencyKey: key, ProviderID: shared.ProviderID(provider)}
	c.Asset = f.asset("asset")
	start, end := f.timestamp("windowStart"), f.timestamp("windowEnd")
	c.Quantity = f.quantity("quantity")
	c.Discount = f.basisPoints("discountBp", true)
	c.Fee = f.basisPoints("feeBp", false)
	if f.err == nil {
		w, err := shared.NewCapacityWindow(start, end, maxWindow)
		if err != nil {
			f.fail("window")
		}
		c.Window = w
	}
	return c, f.done()
}

func parseCancelCommitment(body any, key, provider, id string) (app.CancelCommitment, error) {
	f := newFields(body)
	c := app.CancelCommitment{IdempotencyKey: key, ProviderID: shared.ProviderID(provider), CommitmentID: shared.CommitmentID(id), Asset: f.asset("asset")}
	return c, f.done()
}

func parseSubmit(body any, key, venue string) (app.SubmitLiquidation, error) {
	f := newFields(body)
	if err := ownerField(f, "venueId", venue); err != nil {
		return app.SubmitLiquidation{}, err
	}
	c := app.SubmitLiquidation{IdempotencyKey: key, VenueID: shared.VenueID(venue)}
	c.PositionID = shared.PositionID(f.id("positionId"))
	c.Asset = f.asset("asset")
	c.Quantity = f.quantity("quantity")
	c.MaxDiscount = f.basisPoints("maxDiscountBp", true)
	c.EligibleAt = f.timestamp("eligibleAt")
	c.HealthFactor = f.basisPoints("healthFactorBp", true)
	c.EstimatedShortfall = f.money("estimatedShortfall", false, false)
	return c, f.done()
}

func parseCure(body any, key, venue, id string) (app.CureLiquidation, error) {
	c := app.CureLiquidation{IdempotencyKey: key, VenueID: shared.VenueID(venue), RequestID: shared.RequestID(id)}
	return c, newFields(body).done()
}

func parseCancelLiquidation(body any, key, venue, id string) (app.CancelLiquidation, error) {
	f := newFields(body)
	reason := shared.CancelReason(f.str("reason"))
	if f.err == nil && !reason.IsValid() {
		f.fail("reason")
	}
	c := app.CancelLiquidation{IdempotencyKey: key, VenueID: shared.VenueID(venue), RequestID: shared.RequestID(id), Reason: reason}
	return c, f.done()
}

func parseBid(body any, key, provider string) (app.PlaceBid, error) {
	f := newFields(body)
	if err := ownerField(f, "providerId", provider); err != nil {
		return app.PlaceBid{}, err
	}
	c := app.PlaceBid{IdempotencyKey: key, ProviderID: shared.ProviderID(provider)}
	c.Asset = f.asset("asset")
	c.LimitPrice = f.price("limitPrice")
	c.Quantity = f.quantity("quantity")
	return c, f.done()
}

func parseAmount(body any) (shared.Money, error) {
	f := newFields(body)
	m := f.money("amount", true, true)
	return m, f.done()
}

// query is a validated query string: only the allowed names, each once,
// bounded, no control characters.
type query map[string]string

func parseQuery(raw string, allowed ...string) (query, error) {
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return nil, badRequest("invalid query")
	}
	ok := map[string]bool{}
	for _, a := range allowed {
		ok[a] = true
	}
	q := query{}
	for k, v := range vals {
		if !ok[k] || len(v) != 1 || !validText(v[0], true) {
			return nil, badRequest("invalid query")
		}
		q[k] = v[0]
	}
	return q, nil
}

func (q query) require(names ...string) error {
	for _, n := range names {
		if q[n] == "" {
			return badRequest("missing query parameter: " + n)
		}
	}
	return nil
}

func (q query) asset() (shared.AssetID, error) {
	if err := q.require("symbol", "chain", "address"); err != nil {
		return shared.AssetID{}, err
	}
	a, err := shared.NewAssetID(q["symbol"], q["chain"], q["address"])
	if err != nil {
		return shared.AssetID{}, badRequest("invalid asset")
	}
	return a, nil
}
