package services

import (
	"context"
	"regexp"
	"strings"

	"app/models"
	"app/repositories"
)

var (
	kindToTable = map[string]string{
		"hotel-types": "hotel_types", "traveller-types": "traveller_types",
		"amenities": "amenities", "badges": "badges",
	}
	slugRe = regexp.MustCompile(`[^a-z0-9]+`)
)

type AdminCoreService struct {
	tx    repositories.TxRunner
	users repositories.UsersAdminRepository
	md    repositories.MasterDataRepository
}

func NewAdminCoreService(tx repositories.TxRunner, users repositories.UsersAdminRepository, md repositories.MasterDataRepository) *AdminCoreService {
	return &AdminCoreService{tx: tx, users: users, md: md}
}

func (s *AdminCoreService) ListMasterData(ctx context.Context) (map[string]any, error) {
	ht, err := s.md.ListTable(ctx, "hotel_types")
	if err != nil {
		return nil, err
	}
	tt, err := s.md.ListTable(ctx, "traveller_types")
	if err != nil {
		return nil, err
	}
	am, err := s.md.ListTable(ctx, "amenities")
	if err != nil {
		return nil, err
	}
	bg, err := s.md.ListTable(ctx, "badges")
	if err != nil {
		return nil, err
	}
	return map[string]any{"hotelTypes": ht, "travellerTypes": tt, "amenities": am, "badges": bg}, nil
}

func (s *AdminCoreService) CreateTaxonomy(ctx context.Context, kind, name string, desc *string, active *bool) (*models.TaxonomyItem, error) {
	table, ok := kindToTable[kind]
	if !ok {
		return nil, ErrNotFound
	}
	isActive := true
	if active != nil {
		isActive = *active
	}
	item, dup, err := s.md.InsertInTable(ctx, table, strings.TrimSpace(name), slugify(name), desc, isActive)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, &ValidationError{Field: "name", Message: "An item with this name already exists."}
	}
	return item, nil
}

func (s *AdminCoreService) UpdateTaxonomy(ctx context.Context, kind string, id int64, setName bool, name string, setDesc bool, desc *string, setActive bool, active bool) (*models.TaxonomyItem, error) {
	table, ok := kindToTable[kind]
	if !ok {
		return nil, ErrNotFound
	}
	existing, err := s.md.FindInTable(ctx, table, id)
	if err != nil || existing == nil {
		if err == nil {
			err = ErrNotFound
		}
		return nil, err
	}
	n, sl, d, act := existing.Name, existing.Slug, existing.Description, existing.IsActive
	if setName {
		n, sl = strings.TrimSpace(name), slugify(name)
	}
	if setDesc {
		d = desc
	}
	if setActive {
		act = active
	}
	updated, dup, err := s.md.UpdateInTable(ctx, table, id, n, sl, d, act)
	if err != nil {
		return nil, err
	}
	if dup {
		return nil, &ValidationError{Field: "name", Message: "An item with this name already exists."}
	}
	return updated, nil
}

func (s *AdminCoreService) DeleteTaxonomy(ctx context.Context, kind string, id int64) error {
	table, ok := kindToTable[kind]
	if !ok {
		return ErrNotFound
	}
	deleted, err := s.md.DeleteInTable(ctx, table, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrNotFound
	}
	return nil
}

func slugify(s string) string {
	return strings.Trim(slugRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(s)), "-"), "-")
}
