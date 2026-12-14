package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type PostgresBrandingRepo struct{}

func (PostgresBrandingRepo) Get(ctx context.Context) models.BrandConfig {
	return models.CurrentBranding(ctx)
}

func (r PostgresBrandingRepo) SaveIdentity(ctx context.Context, cfg models.BrandConfig, actorID *int64) (int64, error) {
	row, err := r.ensureRow(ctx)
	if err != nil {
		return 0, err
	}
	if err := model.Update(ctx, &row, db.Values{
		"brand_name":    cfg.BrandName,
		"tagline":       cfg.Tagline,
		"primary_color": cfg.PrimaryColor,
		"accent_color":  cfg.AccentColor,
		"updated_by":    actorID,
	}); err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (r PostgresBrandingRepo) SaveLogo(ctx context.Context, logoURL *string, actorID *int64) (int64, error) {
	row, err := r.ensureRow(ctx)
	if err != nil {
		return 0, err
	}
	if err := model.Update(ctx, &row, db.Values{
		"logo_url":   logoURL,
		"updated_by": actorID,
	}); err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (r PostgresBrandingRepo) Reset(ctx context.Context, actorID *int64) (int64, error) {
	row, err := r.ensureRow(ctx)
	if err != nil {
		return 0, err
	}
	if err := model.Update(ctx, &row, db.Values{
		"brand_name":    models.DefaultBrandName,
		"tagline":       models.DefaultBrandTagline,
		"logo_url":      nil,
		"primary_color": models.DefaultPrimaryColor,
		"accent_color":  models.DefaultAccentColor,
		"updated_by":    actorID,
	}); err != nil {
		return 0, err
	}
	return row.ID, nil
}

func (PostgresBrandingRepo) ensureRow(ctx context.Context) (models.BrandSetting, error) {
	row, err := model.Query[models.BrandSetting]().OrderBy("id").First(ctx)
	if err == nil {
		return row, nil
	}
	row = models.BrandSetting{
		BrandName:    models.DefaultBrandName,
		Tagline:      models.DefaultBrandTagline,
		PrimaryColor: models.DefaultPrimaryColor,
		AccentColor:  models.DefaultAccentColor,
	}
	if err := model.Create(ctx, &row); err != nil {
		return models.BrandSetting{}, err
	}
	return row, nil
}
