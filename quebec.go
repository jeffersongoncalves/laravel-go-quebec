// Package quebec is the Quebec Law 25 (Act respecting the protection of personal information in
// the private sector) core for Laravel for Go, on the laravel-go-privacy engine: personal and
// sensitive information, information communicated outside Quebec and information collected with
// profiling technology, typed on each column; and the engine keyed with QUEBEC_HASH_KEY.
//
// Inventory, export, anonymization, retention, the audit log and the consent ledger are the
// engine's: resolve it with privacy.From(ctx).
package quebec

import (
	"maps"

	laravel "go.laravel.com"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// DataCategory is a personal information category.
type DataCategory string

const (
	// Personal is any information concerning a natural person that allows them to be identified
	// (s. 2).
	Personal DataCategory = "personal"
	// Sensitive (s. 12): due to its medical, biometric or otherwise intimate nature, or the context
	// of its use or communication, it entails a high level of reasonable expectation of privacy.
	// Its use for another purpose needs express consent.
	Sensitive DataCategory = "sensitive"
)

// Details are the Law 25 details of a column.
type Details struct {
	// Category: personal (default when empty) or sensitive.
	Category DataCategory
	// Purpose is why the information is collected (s. 4).
	Purpose string
	// OutsideQuebec: the column is communicated outside Quebec (a privacy impact assessment
	// first, s. 17).
	OutsideQuebec bool
	// Profiling: the column is collected with technology that identifies, locates or profiles
	// the person (s. 8.1).
	Profiling bool
}

// Describe returns f with the Law 25 details (category, purpose, outside_quebec, profiling) the
// inventory (privacy:inventory) shows. Empty values are left out.
func Describe(f privacy.Field, d Details) privacy.Field {
	details := maps.Clone(f.Details)
	if details == nil {
		details = map[string]string{}
	}
	for k, v := range map[string]string{"category": string(d.Category), "purpose": d.Purpose} {
		if v != "" {
			details[k] = v
		}
	}
	if d.OutsideQuebec {
		details["outside_quebec"] = "true"
	}
	if d.Profiling {
		details["profiling"] = "true"
	}
	f.Details = details
	return f
}

// Package is the privacy engine with the hash key from QUEBEC_HASH_KEY (then PRIVACY_HASH_KEY,
// then APP_KEY). Register it instead of privacy.New.
type Package struct {
	configure []func(cfg *privacy.Config)
}

// New returns the package. configure runs after the env vars, as on privacy.New.
func New(configure ...func(cfg *privacy.Config)) *Package {
	return &Package{configure: configure}
}

// Register registers the privacy engine (services, migrations, privacy:* commands).
func (p *Package) Register(app *laravel.Registrar) error {
	configure := p.configure
	if key := app.Env().String("QUEBEC_HASH_KEY", ""); key != "" {
		configure = append([]func(cfg *privacy.Config){func(cfg *privacy.Config) { cfg.HashKey = key }}, p.configure...)
	}
	return privacy.New(configure...).Register(app)
}
