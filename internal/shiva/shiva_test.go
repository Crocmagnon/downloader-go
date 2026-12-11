package shiva

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/Crocmagnon/downloader-go/internal/pw"
	"github.com/mxschmitt/playwright-go"
)

// TestFillLoginForm runs against snapshots of login.shiva.fr/Login, which shows the one-time code
// form by default and the password form once the login_mode=Password cookie is set.
// It skips when Playwright isn't available (e.g. inside the nix build sandbox).
func TestFillLoginForm(t *testing.T) {
	if os.Getenv("PLAYWRIGHT_DRIVER_PATH") == "" {
		t.Skip("PLAYWRIGHT_DRIVER_PATH not set, run inside `nix develop`")
	}

	for _, fixture := range []string{"login-otp.html", "login-password.html"} {
		t.Run(fixture, func(t *testing.T) {
			path, err := filepath.Abs(filepath.Join("testdata", fixture))
			if err != nil {
				t.Fatal(err)
			}

			t.Chdir(t.TempDir()) // pw.Run writes cookies.json in the working directory

			err = pw.Run(io.Discard, io.Discard, true, pw.BrowserDefault, func(page playwright.Page) error {
				if _, err := page.Goto("file://" + path); err != nil {
					return err
				}

				if err := fillLoginForm(page, "user", "secret"); err != nil {
					t.Errorf("fillLoginForm: %v", err)
					return nil
				}

				got, err := page.Evaluate("() => window.submitted")
				if err != nil {
					return err
				}

				m, ok := got.(map[string]any)
				if !ok || m["identifiant"] != "user" || m["password"] != "secret" {
					t.Errorf("submitted = %v, want identifiant=user password=secret", got)
				}

				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
