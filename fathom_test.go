package fathom_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	fathom "github.com/jeffersongoncalves/laravel-go-fathom"
)

func TestRendersTheScriptWithItsOptions(t *testing.T) {
	s := fathom.Settings{WebsiteID: new(`ABC"D`), Canonical: false, Auto: false, Spa: new("history"), HonorDNT: new(true)}
	want := `<script nonce="n" src="https://cdn.usefathom.com/script.js" defer data-site="ABC&quot;D" data-canonical="false" data-spa="history" data-honor-dnt="true" data-auto-track="false"></script>`
	if html := string(fathom.Script(s, "n")); html != want {
		t.Fatal(html)
	}
}

func TestDefaultsRenderAutoTrackingAndNothingWithoutASite(t *testing.T) {
	s := fathom.Settings{}.Defaults()
	if html := string(fathom.Script(s, "")); html != "" {
		t.Fatal(html)
	}
	s.WebsiteID = new("XYZ")
	html := string(fathom.Script(s, ""))
	if !strings.Contains(html, `data-site="XYZ" data-auto-track="true"`) || strings.Contains(html, "canonical") || strings.Contains(html, "nonce") {
		t.Fatal(html)
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := fathom.Render(ctx)
	if err != nil || html != "" {
		t.Fatalf("Render without settings = %q, %v", html, err)
	}
	if err := settings.Save(ctx, func() fathom.Settings { s := fathom.Settings{}.Defaults(); s.WebsiteID = new("XYZ"); return s }()); err != nil {
		t.Fatal(err)
	}
	html, err = fathom.Render(ctx)
	if err != nil || !strings.Contains(string(html), `<script nonce="n"`) {
		t.Fatalf("Render = %q, %v", html, err)
	}
}
