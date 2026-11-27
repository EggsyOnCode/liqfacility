package shared

import "testing"

// TestD62_ZeroConstructorsAreValidAndUnsetIsNot pins the zero-value rule: a
// constructed zero is valid and computes, the unset value is invalid.
func TestD62_ZeroConstructorsAreValidAndUnsetIsNot(t *testing.T) {
	zm, zq := ZeroMoney(), ZeroQuantity()
	if !zm.IsValid() || !zm.IsZero() || zm.Sign() != 0 {
		t.Errorf("ZeroMoney %+v", zm)
	}
	if !zq.IsValid() || !zq.IsZero() {
		t.Errorf("ZeroQuantity %+v", zq)
	}
	if (Money{}).IsValid() || (Money{}).IsZero() || (Quantity{}).IsValid() || (Quantity{}).IsZero() {
		t.Error("unset value must be invalid and not zero")
	}
	one, err := ParseMoney("1")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := zm.Add(one)
	if err != nil || !sum.Equal(one) {
		t.Errorf("ZeroMoney.Add = %v, %v", sum, err)
	}
	if _, err := (Money{}).Add(one); err == nil {
		t.Error("unset Money.Add must fail")
	}
	if !zm.Equal(ZeroMoney()) || !zq.Equal(ZeroQuantity()) || zm.Cmp(one) >= 0 {
		t.Error("zero comparison")
	}
	q, err := ParseQuantity("2")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := zq.Add(q); err != nil || !got.Equal(q) {
		t.Errorf("ZeroQuantity.Add = %v, %v", got, err)
	}
}
