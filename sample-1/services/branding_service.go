package services

import (
	"context"
	"regexp"
	"strings"

	"app/models"
	"app/repositories"
)

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type UpdateBrandingInput struct {
	BrandName    string
	Tagline      string
	PrimaryColor string
	AccentColor  string
	ActorID      *int64
}

type BrandingService struct {
	repo repositories.BrandingRepository
}

func NewBrandingService(repo repositories.BrandingRepository) *BrandingService {
	return &BrandingService{repo: repo}
}

func (s *BrandingService) Current(ctx context.Context) models.BrandConfig {
	return s.repo.Get(ctx)
}

func (s *BrandingService) Update(ctx context.Context, in UpdateBrandingInput) (rowID int64, before, after models.BrandConfig, err error) {
	primary := strings.ToLower(strings.TrimSpace(in.PrimaryColor))
	accent := strings.ToLower(strings.TrimSpace(in.AccentColor))
	if !hexColorRe.MatchString(primary) {
		return 0, models.BrandConfig{}, models.BrandConfig{}, Invalid("primary_color", "Primary color must be a valid 6-digit hex code (e.g. #0f2544).")
	}
	if !hexColorRe.MatchString(accent) {
		return 0, models.BrandConfig{}, models.BrandConfig{}, Invalid("accent_color", "Accent color must be a valid 6-digit hex code (e.g. #1d70d8).")
	}

	name := strings.TrimSpace(in.BrandName)
	tagline := strings.TrimSpace(in.Tagline)
	if tagline == "" {
		tagline = models.DefaultBrandTagline
	}

	before = s.repo.Get(ctx)
	rowID, err = s.repo.SaveIdentity(ctx, models.BrandConfig{
		BrandName:    name,
		Tagline:      tagline,
		PrimaryColor: primary,
		AccentColor:  accent,
	}, in.ActorID)
	if err != nil {
		return 0, before, models.BrandConfig{}, err
	}
	return rowID, before, s.repo.Get(ctx), nil
}

func (s *BrandingService) SetLogo(ctx context.Context, logoURL *string, actorID *int64) (rowID int64, before, after models.BrandConfig, err error) {
	before = s.repo.Get(ctx)
	rowID, err = s.repo.SaveLogo(ctx, logoURL, actorID)
	if err != nil {
		return 0, before, models.BrandConfig{}, err
	}
	return rowID, before, s.repo.Get(ctx), nil
}

func (s *BrandingService) Reset(ctx context.Context, actorID *int64) (rowID int64, before, after models.BrandConfig, err error) {
	before = s.repo.Get(ctx)
	rowID, err = s.repo.Reset(ctx, actorID)
	if err != nil {
		return 0, before, models.BrandConfig{}, err
	}
	return rowID, before, s.repo.Get(ctx), nil
}
