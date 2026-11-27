package scenario

import (
	"fmt"
	"net/http"
	"time"
)

// actor runs scenario actions through the gateway and remembers what they created.
type actor struct {
	g        *gateway
	sc       *Scenario
	actions  map[string]Action
	requests map[string]string // action ref -> request id
	commits  map[string]string // action ref -> commitment id
	bids     map[string]string // action ref -> bid id
}

func newActor(g *gateway, sc *Scenario) *actor {
	return &actor{g: g, sc: sc, actions: map[string]Action{}, requests: map[string]string{}, commits: map[string]string{}, bids: map[string]string{}}
}

func (sc *Scenario) asset(symbol string) map[string]string {
	for _, a := range sc.Assets {
		if a.Symbol == symbol {
			return map[string]string{"symbol": a.Symbol, "chain": a.Chain, "address": a.Address}
		}
	}
	return nil
}

func rfc(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// credential is the principal key the action is sent with.
func (x *actor) credential(a Action) string {
	if a.Credential != "" {
		return a.Credential
	}
	owner := a
	if t, ok := x.actions[a.Target]; ok {
		if owner.Provider == "" {
			owner.Provider = t.Provider
		}
		if owner.Venue == "" {
			owner.Venue = t.Venue
		}
	}
	switch a.Kind {
	case ActionSubmitLiquidation, ActionCure, ActionCancelLiquidation:
		return "venue:" + owner.Venue
	default:
		return "provider:" + owner.Provider
	}
}

// request is the method, path and body of an action.
type request struct {
	path string
	body any
}

func (x *actor) build(a Action) (request, error) {
	target := x.actions[a.Target]
	switch a.Kind {
	case ActionPostCommitment:
		return request{"/v1/commitments", map[string]any{
			"asset": x.sc.asset(a.Asset), "windowStart": rfc(a.WindowStart), "windowEnd": rfc(a.WindowEnd),
			"quantity": a.Quantity, "discountBp": a.DiscountBP, "feeBp": a.FeeBP,
		}}, nil
	case ActionCancelCommitment:
		return request{"/v1/commitments/" + x.commits[a.Target] + "/cancel", map[string]any{"asset": x.sc.asset(target.Asset)}}, nil
	case ActionSubmitLiquidation:
		return request{"/v1/liquidations", x.submitBody(a)}, nil
	case ActionCure:
		return request{"/v1/liquidations/" + x.requests[a.Target] + "/cure", map[string]any{}}, nil
	case ActionCancelLiquidation:
		return request{"/v1/liquidations/" + x.requests[a.Target] + "/cancel", map[string]any{"reason": a.Reason}}, nil
	case ActionPlaceBid:
		return request{"/v1/auctions/bids", map[string]any{"asset": x.sc.asset(a.Asset), "limitPrice": a.LimitPrice, "quantity": a.Quantity}}, nil
	case ActionDeposit:
		return request{"/v1/escrow/" + x.g.providerIDs[a.Provider] + "/deposits", map[string]any{"amount": a.Amount}}, nil
	case ActionWithdraw:
		return request{"/v1/escrow/" + x.g.providerIDs[a.Provider] + "/withdrawals", map[string]any{"amount": a.Amount}}, nil
	}
	return request{}, fmt.Errorf("scenario: unknown action kind %q", a.Kind)
}

func (x *actor) submitBody(a Action) map[string]any {
	eligible, health := a.EligibleAt, a.HealthFactorBP
	if eligible.IsZero() {
		eligible = a.At
	}
	if health == 0 {
		health = 9000
	}
	body := map[string]any{
		"positionId": a.Position, "asset": x.sc.asset(a.Asset), "quantity": a.Quantity,
		"maxDiscountBp": a.MaxDiscountBP, "eligibleAt": rfc(eligible), "healthFactorBp": health,
	}
	if a.EstimatedShortfall != "" {
		body["estimatedShortfall"] = a.EstimatedShortfall
	}
	return body
}

// run issues one action (twice for a replay) and remembers the id it created.
func (x *actor) run(a Action) error {
	x.actions[a.Ref] = a
	req, err := x.build(a)
	if err != nil {
		return err
	}
	cred, key := x.credential(a), "scn-"+a.Ref
	res, err := x.g.send(http.MethodPost, req.path, cred, a.Ref, key, false, req.body, true)
	if err != nil {
		return err
	}
	x.remember(a, res)
	if a.Replay {
		if _, err := x.g.send(http.MethodPost, req.path, cred, a.Ref, key, true, req.body, true); err != nil {
			return err
		}
	}
	return nil
}

func (x *actor) remember(a Action, res result) {
	if !res.ok() {
		return
	}
	var out struct{ RequestID, CommitmentID, BidID string }
	if err := unmarshal(res.body, &out); err != nil {
		return
	}
	switch a.Kind {
	case ActionSubmitLiquidation:
		x.requests[a.Ref] = out.RequestID
	case ActionPostCommitment:
		x.commits[a.Ref] = out.CommitmentID
	case ActionPlaceBid:
		x.bids[a.Ref] = out.BidID
	}
}
