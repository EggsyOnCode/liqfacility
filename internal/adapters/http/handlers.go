package http

import (
	nethttp "net/http"

	"github.com/EggsyOnCode/liqfacility/internal/app"
	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// handler runs one use case. It returns the 2xx outcome or an error that is
// mapped by StatusFor.
type handler func(c *call) (outcome, error)

// outcome is a successful response; a nil body means no content.
type outcome struct {
	status    int
	body      any
	aggregate string
}

func created(body any, aggregate string) outcome {
	return outcome{status: nethttp.StatusCreated, body: body, aggregate: aggregate}
}

func noContent(aggregate string) outcome {
	return outcome{status: nethttp.StatusNoContent, aggregate: aggregate}
}

func ok(body any, aggregate string) outcome {
	return outcome{status: nethttp.StatusOK, body: body, aggregate: aggregate}
}

func (s *Server) healthz(*call) (outcome, error) {
	return ok(map[string]string{"status": "ok"}, ""), nil
}

func (s *Server) registerProvider(c *call) (outcome, error) {
	cmd, err := parseRegister(c.body, c.cmdKey())
	if err != nil {
		return outcome{}, err
	}
	id, err := s.svc.Capacity.RegisterProvider(c.ctx, cmd)
	if err != nil {
		return outcome{}, err
	}
	return created(idBody{ProviderID: id.String()}, id.String()), nil
}

func (s *Server) postCommitment(c *call) (outcome, error) {
	cmd, err := parsePostCommitment(c.body, c.cmdKey(), c.who.id, s.maxWindow)
	if err != nil {
		return outcome{}, err
	}
	id, err := s.svc.Capacity.PostCommitment(c.ctx, cmd)
	if err != nil {
		return outcome{}, err
	}
	return created(idBody{CommitmentID: id.String()}, id.String()), nil
}

func (s *Server) cancelCommitment(c *call) (outcome, error) {
	id, err := c.pathID("id")
	if err != nil {
		return outcome{}, err
	}
	cmd, err := parseCancelCommitment(c.body, c.cmdKey(id), c.who.id, id)
	if err != nil {
		return outcome{}, err
	}
	if err := s.svc.Capacity.CancelCommitment(c.ctx, cmd); err != nil {
		return outcome{}, err
	}
	return noContent(id), nil
}

func (s *Server) capacityCurve(c *call) (outcome, error) {
	q, err := parseQuery(c.r.URL.RawQuery, "symbol", "chain", "address", "at")
	if err != nil {
		return outcome{}, err
	}
	asset, err := q.asset()
	if err != nil {
		return outcome{}, err
	}
	at := s.now()
	if raw, present := q["at"]; present {
		if at, err = parseTime(raw); err != nil {
			return outcome{}, badRequest("invalid query parameter: at")
		}
	}
	curve, err := s.svc.Capacity.CapacityCurve(c.ctx, asset, at)
	if err != nil {
		return outcome{}, err
	}
	return ok(toCurveJSON(curve), asset.String()), nil
}

func (s *Server) submit(c *call) (outcome, error) {
	cmd, err := parseSubmit(c.body, c.cmdKey(), c.who.id)
	if err != nil {
		return outcome{}, err
	}
	id, err := s.svc.Liquidation.Submit(c.ctx, cmd)
	if err != nil {
		return outcome{}, err
	}
	return created(idBody{RequestID: id.String()}, id.String()), nil
}

func (s *Server) cure(c *call) (outcome, error) {
	id, err := c.pathID("id")
	if err != nil {
		return outcome{}, err
	}
	cmd, err := parseCure(c.body, c.cmdKey(id), c.who.id, id)
	if err != nil {
		return outcome{}, err
	}
	if err := s.svc.Liquidation.Cure(c.ctx, cmd); err != nil {
		return outcome{}, err
	}
	return noContent(id), nil
}

func (s *Server) cancelLiquidation(c *call) (outcome, error) {
	id, err := c.pathID("id")
	if err != nil {
		return outcome{}, err
	}
	cmd, err := parseCancelLiquidation(c.body, c.cmdKey(id), c.who.id, id)
	if err != nil {
		return outcome{}, err
	}
	if err := s.svc.Liquidation.Cancel(c.ctx, cmd); err != nil {
		return outcome{}, err
	}
	return noContent(id), nil
}

// status hides requests of other venues as not found (D-66, D-L10-02 b).
func (s *Server) status(c *call) (outcome, error) {
	id, err := c.pathID("id")
	if err != nil {
		return outcome{}, err
	}
	c.rc.aggregate = id
	view, err := s.svc.Liquidation.Status(c.ctx, shared.RequestID(id))
	if err != nil {
		return outcome{}, err
	}
	if view.VenueID.String() != c.who.id {
		return outcome{}, shared.ErrNotFound
	}
	return ok(toRequestJSON(view), id), nil
}

func (s *Server) findByPosition(c *call) (outcome, error) {
	q, err := parseQuery(c.r.URL.RawQuery, "positionId")
	if err != nil {
		return outcome{}, err
	}
	if err := q.require("positionId"); err != nil {
		return outcome{}, err
	}
	views, err := s.svc.Liquidation.FindByPosition(c.ctx, shared.VenueID(c.who.id), shared.PositionID(q["positionId"]))
	if err != nil {
		return outcome{}, err
	}
	out := requestsJSON{Requests: []requestJSON{}}
	for _, v := range views {
		if v.VenueID.String() == c.who.id {
			out.Requests = append(out.Requests, toRequestJSON(v))
		}
	}
	return ok(out, q["positionId"]), nil
}

func (s *Server) placeBid(c *call) (outcome, error) {
	cmd, err := parseBid(c.body, c.cmdKey(), c.who.id)
	if err != nil {
		return outcome{}, err
	}
	id, err := s.svc.Auction.PlaceBid(c.ctx, cmd)
	if err != nil {
		return outcome{}, err
	}
	return created(idBody{BidID: id.String()}, id.String()), nil
}

func (s *Server) indicative(c *call) (outcome, error) {
	q, err := parseQuery(c.r.URL.RawQuery, "symbol", "chain", "address")
	if err != nil {
		return outcome{}, err
	}
	asset, err := q.asset()
	if err != nil {
		return outcome{}, err
	}
	view, err := s.svc.Auction.Indicative(c.ctx, asset)
	if err != nil {
		return outcome{}, err
	}
	return ok(toIndicativeJSON(view), view.AuctionID.String()), nil
}

// ownProvider reads the {providerId} path parameter, which must be the caller.
func (c *call) ownProvider() (string, error) {
	id, err := c.pathID("providerId")
	if err != nil {
		return "", err
	}
	if id != c.who.id {
		return "", forbidden()
	}
	return id, nil
}

func (s *Server) deposit(c *call) (outcome, error) {
	id, err := c.ownProvider()
	if err != nil {
		return outcome{}, err
	}
	amount, err := parseAmount(c.body)
	if err != nil {
		return outcome{}, err
	}
	cmd := app.Deposit{IdempotencyKey: c.cmdKey(), ProviderID: shared.ProviderID(id), Amount: amount}
	if err := s.svc.Escrow.Deposit(c.ctx, cmd); err != nil {
		return outcome{}, err
	}
	return noContent(id), nil
}

func (s *Server) withdraw(c *call) (outcome, error) {
	id, err := c.ownProvider()
	if err != nil {
		return outcome{}, err
	}
	amount, err := parseAmount(c.body)
	if err != nil {
		return outcome{}, err
	}
	cmd := app.Withdraw{IdempotencyKey: c.cmdKey(), ProviderID: shared.ProviderID(id), Amount: amount}
	if err := s.svc.Escrow.Withdraw(c.ctx, cmd); err != nil {
		return outcome{}, err
	}
	return noContent(id), nil
}

func (s *Server) balance(c *call) (outcome, error) {
	id, err := c.ownProvider()
	if err != nil {
		return outcome{}, err
	}
	c.rc.aggregate = id
	view, err := s.svc.Escrow.Balance(c.ctx, shared.ProviderID(id))
	if err != nil {
		return outcome{}, err
	}
	return ok(toBalanceJSON(view), id), nil
}

func (s *Server) reconciliation(c *call) (outcome, error) {
	report, err := s.svc.Escrow.Reconcile(c.ctx)
	if err != nil {
		return outcome{}, err
	}
	return ok(toReportJSON(report, c.who.id), c.who.id), nil
}
