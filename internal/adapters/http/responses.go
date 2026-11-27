package http

import (
	"time"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// The JSON views of the API. Quantities, prices and money are decimal strings,
// basis points are integers (NFR-03); instants are RFC 3339 in UTC.

type assetJSON struct {
	Symbol  string `json:"symbol"`
	Chain   string `json:"chain"`
	Address string `json:"address"`
}

func toAssetJSON(a shared.AssetID) assetJSON {
	return assetJSON{Symbol: a.Symbol(), Chain: a.Chain(), Address: a.Address()}
}

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

type idBody struct {
	ProviderID   string `json:"providerId,omitempty"`
	CommitmentID string `json:"commitmentId,omitempty"`
	RequestID    string `json:"requestId,omitempty"`
	BidID        string `json:"bidId,omitempty"`
}

type tierJSON struct {
	DiscountBp int64  `json:"discountBp"`
	Quantity   string `json:"quantity"`
	Cumulative string `json:"cumulative"`
}

type curveJSON struct {
	Asset assetJSON  `json:"asset"`
	At    string     `json:"at"`
	Tiers []tierJSON `json:"tiers"`
}

func toCurveJSON(c app.CapacityCurve) curveJSON {
	out := curveJSON{Asset: toAssetJSON(c.Asset), At: ts(c.At), Tiers: make([]tierJSON, 0, len(c.Tiers))}
	for _, t := range c.Tiers {
		out.Tiers = append(out.Tiers, tierJSON{t.Discount.Value(), quantityString(t.Quantity), quantityString(t.Cumulative)})
	}
	return out
}

type requestJSON struct {
	RequestID       string    `json:"requestId"`
	ParentRequestID string    `json:"parentRequestId,omitempty"`
	VenueID         string    `json:"venueId"`
	PositionID      string    `json:"positionId"`
	Asset           assetJSON `json:"asset"`
	State           string    `json:"state"`
	CancelReason    string    `json:"cancelReason,omitempty"`
	Quantity        string    `json:"quantity"`
	FilledQuantity  string    `json:"filledQuantity"`
	MaxDiscountBp   int64     `json:"maxDiscountBp"`
	EligibleAt      string    `json:"eligibleAt"`
	Sequence        uint64    `json:"sequence"`
	Shortfall       string    `json:"shortfall"`
	FillIDs         []string  `json:"fillIds"`
	UpdatedAt       string    `json:"updatedAt"`
}

func toRequestJSON(v app.RequestView) requestJSON {
	out := requestJSON{
		RequestID: v.RequestID.String(), ParentRequestID: v.ParentRequestID.String(),
		VenueID: v.VenueID.String(), PositionID: v.PositionID.String(), Asset: toAssetJSON(v.Asset),
		State: v.State.String(), CancelReason: string(v.CancelReason),
		Quantity: quantityString(v.Quantity), FilledQuantity: quantityString(v.FilledQuantity),
		MaxDiscountBp: v.MaxDiscount.Value(), EligibleAt: ts(v.EligibleAt), Sequence: v.Sequence.Value(),
		Shortfall: moneyString(v.Shortfall), FillIDs: make([]string, 0, len(v.FillIDs)), UpdatedAt: ts(v.UpdatedAt),
	}
	for _, f := range v.FillIDs {
		out.FillIDs = append(out.FillIDs, f.String())
	}
	return out
}

type requestsJSON struct {
	Requests []requestJSON `json:"requests"`
}

type indicativeJSON struct {
	AuctionID        string    `json:"auctionId"`
	Asset            assetJSON `json:"asset"`
	State            string    `json:"state"`
	ReferencePrice   string    `json:"referencePrice"`
	HasIndicative    bool      `json:"hasIndicative"`
	IndicativePrice  string    `json:"indicativePrice,omitempty"`
	IndicativeVolume string    `json:"indicativeVolume"`
	CollectUntil     string    `json:"collectUntil"`
	PublishedAt      string    `json:"publishedAt"`
}

func toIndicativeJSON(v app.IndicativeView) indicativeJSON {
	out := indicativeJSON{
		AuctionID: v.AuctionID.String(), Asset: toAssetJSON(v.Asset), State: string(v.State),
		ReferencePrice: priceString(v.ReferencePrice), HasIndicative: v.HasIndicative,
		IndicativeVolume: quantityString(v.IndicativeVolume),
		CollectUntil:     ts(v.CollectUntil), PublishedAt: ts(v.PublishedAt),
	}
	if v.HasIndicative {
		out.IndicativePrice = priceString(v.IndicativePrice)
	}
	return out
}

type balanceJSON struct {
	ProviderID  string `json:"providerId"`
	Total       string `json:"total"`
	Locked      string `json:"locked"`
	Free        string `json:"free"`
	AccruedFees string `json:"accruedFees"`
}

func toBalanceJSON(v app.BalanceView) balanceJSON {
	return balanceJSON{v.ProviderID.String(), moneyString(v.Total), moneyString(v.Locked), moneyString(v.Free), moneyString(v.AccruedFees)}
}

type breakJSON struct {
	ProviderID string `json:"providerId"`
	Field      string `json:"field"`
	Ledger     string `json:"ledger"`
	Settlement string `json:"settlement"`
	Difference string `json:"difference"`
}

type reportJSON struct {
	RanAt            string      `json:"ranAt"`
	ProvidersChecked int         `json:"providersChecked"`
	Breaks           []breakJSON `json:"breaks"`
}

// toReportJSON keeps only the breaks of the caller (D-L10-02 c).
func toReportJSON(r app.ReconciliationReport, provider string) reportJSON {
	out := reportJSON{RanAt: ts(r.RanAt), ProvidersChecked: r.ProvidersChecked, Breaks: []breakJSON{}}
	for _, b := range r.Breaks {
		if b.ProviderID.String() != provider {
			continue
		}
		out.Breaks = append(out.Breaks, breakJSON{
			b.ProviderID.String(), string(b.Field), moneyString(b.Ledger), moneyString(b.Settlement), moneyString(b.Difference),
		})
	}
	return out
}

type errorJSON struct {
	Error     errorBody `json:"error"`
	RequestID string    `json:"requestId"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
