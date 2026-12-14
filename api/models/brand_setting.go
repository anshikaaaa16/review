package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/model"
)

const (
	DefaultBrandName    = "TripFactory"
	DefaultBrandTagline = "Partner. Grow. Together."
	DefaultPrimaryColor = "#0f2544"
	DefaultAccentColor  = "#1d70d8"
)

type BrandSetting struct {
	ID           int64     `json:"id"`
	BrandName    string    `json:"brand_name"`
	Tagline      string    `json:"tagline"`
	LogoURL      *string   `json:"logo_url"`
	PrimaryColor string    `json:"primary_color"`
	AccentColor  string    `json:"accent_color"`
	UpdatedBy    *int64    `json:"updated_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (BrandSetting) Table() string { return "brand_settings" }

type BrandConfig struct {
	BrandName    string  `json:"brand_name"`
	Tagline      string  `json:"tagline"`
	LogoURL      *string `json:"logo_url"`
	PrimaryColor string  `json:"primary_color"`
	AccentColor  string  `json:"accent_color"`
}

func DefaultBranding() BrandConfig {
	return BrandConfig{
		BrandName:    DefaultBrandName,
		Tagline:      DefaultBrandTagline,
		LogoURL:      nil,
		PrimaryColor: DefaultPrimaryColor,
		AccentColor:  DefaultAccentColor,
	}
}

// CurrentBranding fetches the singleton platform branding row from PostgreSQL,
// falling back gracefully to TripFactory defaults if no row exists yet.
func CurrentBranding(ctx context.Context) BrandConfig {
	row, err := model.Query[BrandSetting]().OrderBy("id").First(ctx)
	if err != nil {
		return DefaultBranding()
	}
	cfg := BrandConfig{
		BrandName:    strings.TrimSpace(row.BrandName),
		Tagline:      strings.TrimSpace(row.Tagline),
		LogoURL:      row.LogoURL,
		PrimaryColor: strings.TrimSpace(row.PrimaryColor),
		AccentColor:  strings.TrimSpace(row.AccentColor),
	}
	if cfg.BrandName == "" {
		cfg.BrandName = DefaultBrandName
	}
	if cfg.Tagline == "" {
		cfg.Tagline = DefaultBrandTagline
	}
	if cfg.PrimaryColor == "" {
		cfg.PrimaryColor = DefaultPrimaryColor
	}
	if cfg.AccentColor == "" {
		cfg.AccentColor = DefaultAccentColor
	}
	return cfg
}
