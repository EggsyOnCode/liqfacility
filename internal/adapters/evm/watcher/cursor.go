package watcher

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/EggsyOnCode/liqfacility/internal/domain/shared"
)

// fileCursor keeps the cursor as a decimal number in one file.
type fileCursor struct{ path string }

// NewFileCursor returns a CursorStore that keeps the cursor in a file (written atomically); a missing file means no
// cursor yet. An unreadable or malformed file is an error that wraps shared.ErrInvalidValue.
func NewFileCursor(path string) CursorStore { return &fileCursor{path: path} }

// Load implements CursorStore.
func (c *fileCursor) Load(ctx context.Context) (uint64, bool, error) {
	if err := ctx.Err(); err != nil {
		return 0, false, err
	}
	raw, err := os.ReadFile(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("%w: reading cursor %s: %v", shared.ErrInvalidValue, c.path, err)
	}
	block, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("%w: cursor file %s does not hold a block number: %v", shared.ErrInvalidValue, c.path, err)
	}
	return block, true, nil
}

// Save implements CursorStore: write a temporary file next to the cursor and rename it over the cursor.
func (c *fileCursor) Save(ctx context.Context, block uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("watcher: cursor directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".cursor-*")
	if err != nil {
		return fmt.Errorf("watcher: cursor temp file: %w", err)
	}
	name := tmp.Name()
	_, werr := tmp.WriteString(strconv.FormatUint(block, 10) + "\n")
	if serr := tmp.Sync(); werr == nil {
		werr = serr
	}
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(name, c.path)
	}
	if werr != nil {
		_ = os.Remove(name)
		return fmt.Errorf("watcher: saving cursor: %w", werr)
	}
	return nil
}
