![Laravel Go Quebec](banners/laravel-go-quebec.png)

# Laravel Go Quebec

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-quebec?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-quebec/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-quebec?style=flat-square)](LICENSE.md)

Quebec Law 25 (Act respecting the protection of personal information in the private sector) core for [Laravel for Go](https://go.laravel.com): personal and sensitive information, information communicated outside Quebec and information collected with profiling technology, typed on each column, on top of the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine (inventory, export, anonymization, retention, audit log, consent ledger).

Go port of [jeffersongoncalves/laravel-quebec](https://github.com/jeffersongoncalves/laravel-quebec).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-quebec
```

Register `quebec.New` instead of `privacy.New`: it is the same engine (models, purposes, the `privacy_*` migrations and `privacy:*` commands), keyed with `QUEBEC_HASH_KEY`.

```go
import (
	"github.com/jeffersongoncalves/laravel-go-privacy"
	"github.com/jeffersongoncalves/laravel-go-quebec"
)

laravel.Options{
	Packages: []laravel.Package{quebec.New(func(cfg *privacy.Config) {
		cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
			quebec.Describe(privacy.Field{Column: "email", Anonymize: privacy.Hash},
				quebec.Details{Purpose: "billing", OutsideQuebec: true}),
			quebec.Describe(privacy.Field{Column: "location"},
				quebec.Details{Category: quebec.Sensitive, Profiling: true}),
		}}}
	})},
}
```

| Env | Default | |
|---|---|---|
| `QUEBEC_HASH_KEY` | `PRIVACY_HASH_KEY`, then `APP_KEY` | Key of the `Hash` strategy's HMAC-SHA256 |

## Usage

The category, purpose and the `outside_quebec` (s. 17) / `profiling` (s. 8.1) flags land in the inventory (`privacy:inventory`); everything else is the engine's:

```go
p := privacy.From(ctx)
p.Inventory()                        // one row per column, with category/purpose/outside_quebec/profiling
p.Export(ctx, "Customer", 1)         // access and portability (s. 27)
p.Anonymize(ctx, "Customer", 1)      // destruction or anonymization (s. 23), tombstoned and audited
```

Errors come back as `error` (unknown model, missing record, no hash key, query errors).

Differences from the PHP package: columns are declared on a `privacy.Model` (no `#[PersonalData]` attribute or model trait), and the anonymize strategies are the engine's `privacy.Strategy`.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
