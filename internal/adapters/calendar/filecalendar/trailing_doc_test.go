package filecalendar

import (
	"errors"
	"testing"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

func TestD05_TrailingSecondDocumentRejected(t *testing.T) {
	_, err := Parse([]byte(minimal+"---\nversion: \"x\"\n"), nyc)
	if !errors.Is(err, shared.ErrInvalidValue) {
		t.Fatalf("err = %v, want ErrInvalidValue", err)
	}
}
