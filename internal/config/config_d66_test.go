package config_test

import (
	"strings"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/config"
)

func TestD64_D66_AssetAndEVMTablesAreValidated(t *testing.T) {
	ok := `
assets:
  - {symbol: NVDAx, chain: base, address: "0x0000000000000000000000000000000000000001"}
evm:
  escrow_address: "0x0000000000000000000000000000000000000002"
  providers:
    - {id: p1, address: "0x0000000000000000000000000000000000000003", signer_key_env: K1}
  venues:
    - {id: v1, kind: ref, address: "0x0000000000000000000000000000000000000004"}
scheduler:
  reconciliation_interval: 1m
`
	c, err := config.ParseBytes([]byte(ok))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Assets) != 1 || c.EVM.Venues[0].Kind != config.VenueKindRef || c.Scheduler.ReconciliationInterval.Minutes() != 1 {
		t.Fatalf("parsed %+v", c)
	}
	bad := map[string]string{
		"assets[1] duplicates":        "assets:\n  - {symbol: A, chain: c, address: x}\n  - {symbol: A, chain: c, address: x}\n",
		"assets[0].chain":             "assets:\n  - {symbol: A, address: x}\n",
		"evm.escrow_address":          "evm:\n  escrow_address: nothex\n",
		"evm.providers[0].signer":     "evm:\n  providers:\n    - {id: p, address: \"0x0000000000000000000000000000000000000003\"}\n",
		"evm.venues[0].kind":          "evm:\n  venues:\n    - {id: v, kind: other, address: \"0x0000000000000000000000000000000000000004\"}\n",
		"reconciliation_interval":     "scheduler:\n  reconciliation_interval: 0s\n",
		"unknown key cursor_file":     "scheduler:\n  cursor_file: x\n",
		"evm.venues[1] duplicates":    "evm:\n  venues:\n    - {id: v, kind: ref, address: \"0x0000000000000000000000000000000000000004\"}\n    - {id: v, kind: ref, address: \"0x0000000000000000000000000000000000000004\"}\n",
		"evm.providers[1] duplicates": "evm:\n  providers:\n    - {id: p, address: \"0x0000000000000000000000000000000000000003\", signer_key_env: K}\n    - {id: p, address: \"0x0000000000000000000000000000000000000003\", signer_key_env: K}\n",
	}
	for want, y := range bad {
		_, err := config.ParseBytes([]byte(y))
		if err == nil {
			t.Errorf("%s: accepted", want)
			continue
		}
		key := strings.Fields(strings.ReplaceAll(want, "unknown key ", ""))[0]
		if !strings.Contains(err.Error(), key) {
			t.Errorf("%s: error %q lacks %q", want, err, key)
		}
	}
}
