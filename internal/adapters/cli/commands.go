package cli

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Every subcommand parses its operands, builds the API body of docs/api.md and
// calls the API; nothing here knows a domain rule (the API owns validation).

var idem = []string{"idempotency-key"}

func providerRegister(e *exec, args []string) error {
	p, err := parseArgs("provider register", spec{required: []string{"name", "address"}, optional: idem}, args)
	if err != nil {
		return err
	}
	return e.mutate(p, "/v1/providers", map[string]any{"displayName": p.flags["name"], "settlementAddress": p.flags["address"]})
}

func commitmentPost(e *exec, args []string) error {
	sp := spec{required: []string{"asset", "window-start", "window-end", "quantity", "discount-bp"}, optional: append([]string{"fee-bp"}, idem...)}
	p, err := parseArgs("commitment post", sp, args)
	if err != nil {
		return err
	}
	a, err := p.asset("asset")
	if err != nil {
		return err
	}
	start, err := p.instant("window-start")
	if err != nil {
		return err
	}
	end, err := p.instant("window-end")
	if err != nil {
		return err
	}
	disc, err := p.integer("discount-bp")
	if err != nil {
		return err
	}
	body := map[string]any{"asset": a, "windowStart": start, "windowEnd": end, "quantity": p.flags["quantity"], "discountBp": disc}
	if p.has("fee-bp") {
		fee, err := p.integer("fee-bp")
		if err != nil {
			return err
		}
		body["feeBp"] = fee
	}
	return e.mutate(p, "/v1/commitments", body)
}

func commitmentCancel(e *exec, args []string) error {
	p, err := parseArgs("commitment cancel", spec{positional: true, required: []string{"asset"}, optional: idem}, args)
	if err != nil {
		return err
	}
	a, err := p.asset("asset")
	if err != nil {
		return err
	}
	return e.mutate(p, "/v1/commitments/"+esc(p.pos)+"/cancel", map[string]any{"asset": a})
}

func capacityCurve(e *exec, args []string) error {
	p, err := parseArgs("capacity curve", spec{required: []string{"asset"}, optional: []string{"at"}}, args)
	if err != nil {
		return err
	}
	a, err := p.asset("asset")
	if err != nil {
		return err
	}
	q := assetQuery(a)
	if p.has("at") {
		at, err := p.instant("at")
		if err != nil {
			return err
		}
		q.Set("at", at)
	}
	return e.read("/v1/capacity/curve", q)
}

func liqSubmit(e *exec, args []string) error {
	sp := spec{
		required: []string{"position", "asset", "quantity", "max-discount-bp", "eligible-at", "health-factor-bp"},
		optional: append([]string{"estimated-shortfall"}, idem...),
	}
	p, err := parseArgs("liquidation submit", sp, args)
	if err != nil {
		return err
	}
	a, err := p.asset("asset")
	if err != nil {
		return err
	}
	maxDisc, err := p.integer("max-discount-bp")
	if err != nil {
		return err
	}
	hf, err := p.integer("health-factor-bp")
	if err != nil {
		return err
	}
	at, err := p.instant("eligible-at")
	if err != nil {
		return err
	}
	body := map[string]any{
		"positionId": p.flags["position"], "asset": a, "quantity": p.flags["quantity"],
		"maxDiscountBp": maxDisc, "eligibleAt": at, "healthFactorBp": hf,
	}
	if p.has("estimated-shortfall") {
		body["estimatedShortfall"] = p.flags["estimated-shortfall"]
	}
	return e.mutate(p, "/v1/liquidations", body)
}

func liqCure(e *exec, args []string) error {
	p, err := parseArgs("liquidation cure", spec{positional: true, optional: idem}, args)
	if err != nil {
		return err
	}
	return e.mutate(p, "/v1/liquidations/"+esc(p.pos)+"/cure", nil)
}

func liqCancel(e *exec, args []string) error {
	p, err := parseArgs("liquidation cancel", spec{positional: true, required: []string{"reason"}, optional: idem}, args)
	if err != nil {
		return err
	}
	if r := p.flags["reason"]; r != "venue_cancelled" && r != "liquidated_elsewhere" {
		return usagef("--reason must be venue_cancelled or liquidated_elsewhere")
	}
	return e.mutate(p, "/v1/liquidations/"+esc(p.pos)+"/cancel", map[string]any{"reason": p.flags["reason"]})
}

func liqStatus(e *exec, args []string) error {
	p, err := parseArgs("liquidation status", spec{positional: true}, args)
	if err != nil {
		return err
	}
	return e.read("/v1/liquidations/"+esc(p.pos), nil)
}

func liqFind(e *exec, args []string) error {
	p, err := parseArgs("liquidation find", spec{required: []string{"position"}}, args)
	if err != nil {
		return err
	}
	return e.read("/v1/liquidations", url.Values{"positionId": {p.flags["position"]}})
}

func auctionBid(e *exec, args []string) error {
	p, err := parseArgs("auction bid", spec{required: []string{"asset", "limit-price", "quantity"}, optional: idem}, args)
	if err != nil {
		return err
	}
	a, err := p.asset("asset")
	if err != nil {
		return err
	}
	return e.mutate(p, "/v1/auctions/bids", map[string]any{"asset": a, "limitPrice": p.flags["limit-price"], "quantity": p.flags["quantity"]})
}

func auctionIndicative(e *exec, args []string) error {
	p, err := parseArgs("auction indicative", spec{required: []string{"asset"}}, args)
	if err != nil {
		return err
	}
	a, err := p.asset("asset")
	if err != nil {
		return err
	}
	return e.read("/v1/auctions/indicative", assetQuery(a))
}

func escrowMove(e *exec, name, suffix string, args []string) error {
	p, err := parseArgs(name, spec{required: []string{"provider", "amount"}, optional: idem}, args)
	if err != nil {
		return err
	}
	return e.mutate(p, "/v1/escrow/"+esc(p.flags["provider"])+"/"+suffix, map[string]any{"amount": p.flags["amount"]})
}

func escrowDeposit(e *exec, args []string) error {
	return escrowMove(e, "escrow deposit", "deposits", args)
}

func escrowWithdraw(e *exec, args []string) error {
	return escrowMove(e, "escrow withdraw", "withdrawals", args)
}

func escrowBalance(e *exec, args []string) error {
	p, err := parseArgs("escrow balance", spec{required: []string{"provider"}}, args)
	if err != nil {
		return err
	}
	return e.read("/v1/escrow/"+esc(p.flags["provider"])+"/balance", nil)
}

func reconciliationReport(e *exec, args []string) error {
	if _, err := parseArgs("reconciliation report", spec{}, args); err != nil {
		return err
	}
	return e.read("/v1/reconciliation", nil)
}

func backtestRun(e *exec, args []string) error {
	p, err := parseArgs("backtest run", spec{positional: true, optional: []string{"o"}}, args)
	if err != nil {
		return err
	}
	if e.env.Runner == nil {
		return ErrNotWired
	}
	scenario := strings.TrimSpace(p.pos)
	if p.flags["o"] == "" {
		return e.env.Runner.Backtest(e.ctx, scenario, e.env.Stdout)
	}
	var report bytes.Buffer
	if err := e.env.Runner.Backtest(e.ctx, scenario, &report); err != nil {
		return err
	}
	return os.WriteFile(p.flags["o"], report.Bytes(), 0o600)
}

func benchRun(e *exec, args []string) error {
	p, err := parseArgs("bench run", spec{optional: []string{"o"}}, args)
	if err != nil {
		return err
	}
	if e.env.Runner == nil {
		return ErrNotWired
	}
	dir := p.flags["o"]
	if dir == "" {
		return e.env.Runner.Bench(e.ctx, e.env.Stdout)
	}
	if dr, ok := e.env.Runner.(DirRunner); ok {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
		return dr.BenchDir(e.ctx, dir)
	}
	var report bytes.Buffer
	if err := e.env.Runner.Bench(e.ctx, &report); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "report.md"), report.Bytes(), 0o600)
}
