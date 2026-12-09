![Laravel Go Fathom](banners/laravel-go-fathom.png)

# Laravel Go Fathom

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-fathom?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-fathom/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-fathom/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-fathom/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-fathom?style=flat-square)](LICENSE.md)

[Fathom Analytics script](https://usefathom.com) for [Laravel for Go](https://laravel.com/go), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-fathom](https://github.com/jeffersongoncalves/laravel-fathom). The settings live in the same `settings` rows (group `fathom`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-fathom
```

Add the settings package (it creates the `settings` table):

```go
import settings "github.com/jeffersongoncalves/laravel-go-settings"

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
import fathom "github.com/jeffersongoncalves/laravel-go-fathom"

s := fathom.Settings{}.Defaults()
s.WebsiteID = new("ABCDEFG")
err := settings.Save(ctx, s)

// in your layout's <head>; "" without a site ID
html, err := fathom.Render(r)
```

`Render` adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `fathom.Script(s, nonce)` renders from given settings. Both return `template.HTML`, ready for `html/template`.

## Settings

| Setting | Default | Meaning |
|---|---|---|
| `website_id` | `nil` | Fathom site ID. Empty renders nothing. |
| `canonical` | `true` | `false` adds `data-canonical="false"`. |
| `auto` | `true` | Automatic pageview tracking (`data-auto-track`). |
| `spa` | `nil` | SPA mode (`auto`, `history`, `hash`). |
| `honor_dnt` | `nil` | `true` adds `data-honor-dnt="true"`. |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

`Render` fails when the settings can't be read (the PHP package renders nothing instead).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
