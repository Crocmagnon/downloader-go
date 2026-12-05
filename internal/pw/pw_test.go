package pw

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mxschmitt/playwright-go"
)

// TestRunFailureCitesScreenshot skips when Playwright isn't available.
func TestRunFailureCitesScreenshot(t *testing.T) {
	if os.Getenv("PLAYWRIGHT_DRIVER_PATH") == "" {
		t.Skip("PLAYWRIGHT_DRIVER_PATH not set, run inside `nix develop`")
	}

	t.Chdir(t.TempDir())

	cause := errors.New("selector #nope not found")

	err := Run(io.Discard, io.Discard, true, BrowserDefault, func(page playwright.Page) error {
		return cause
	})
	if !errors.Is(err, cause) {
		t.Fatalf("err = %v, want it to wrap %v", err, cause)
	}

	want, absErr := filepath.Abs(filepath.Join("screenshots", "screenshot.png"))
	if absErr != nil {
		t.Fatal(absErr)
	}

	if !strings.Contains(err.Error(), want) {
		t.Errorf("err = %q, want it to cite %s", err, want)
	}

	if _, statErr := os.Stat(want); statErr != nil {
		t.Errorf("screenshot not written: %v", statErr)
	}
}
