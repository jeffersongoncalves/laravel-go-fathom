// Package fathom renders the Fathom Analytics script for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same fathom group as the PHP package.
// [Render] returns the HTML for your layout.
package fathom

import (
	"context"
	"html/template"
	"strconv"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the fathom settings group.
type Settings struct {
	// WebsiteID is the Fathom site ID. Empty = no script.
	WebsiteID *string `json:"website_id"`
	// Canonical false adds data-canonical="false".
	Canonical bool `json:"canonical"`
	// Auto is automatic pageview tracking (data-auto-track).
	Auto bool `json:"auto"`
	// Spa is the SPA mode (auto, history, hash).
	Spa *string `json:"spa"`
	// HonorDNT true adds data-honor-dnt="true".
	HonorDNT *bool `json:"honor_dnt"`
}

// Group is the spatie settings group.
func (Settings) Group() string { return "fathom" }

// Defaults are the values of properties without a row (the PHP settings migration's).
func (Settings) Defaults() Settings { return Settings{Canonical: true, Auto: true} }

// Script returns the Fathom <script>, or "" without a site ID.
func Script(s Settings, nonce string) template.HTML {
	site := deref(s.WebsiteID)
	if site == "" {
		return ""
	}
	attributes := ` data-site="` + e(site) + `"`
	if !s.Canonical {
		attributes += ` data-canonical="false"`
	}
	if spa := deref(s.Spa); spa != "" {
		attributes += ` data-spa="` + e(spa) + `"`
	}
	if s.HonorDNT != nil && *s.HonorDNT {
		attributes += ` data-honor-dnt="true"`
	}
	return template.HTML(`<script` + nonceAttribute(nonce) + ` src="https://cdn.usefathom.com/script.js" defer` + attributes +
		` data-auto-track="` + strconv.FormatBool(s.Auto) + `"></script>`)
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce],
// set by e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
