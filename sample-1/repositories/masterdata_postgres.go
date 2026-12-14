package repositories

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/models"
)

type MasterDataRepository interface {
	ListTable(ctx context.Context, table string) ([]models.TaxonomyItem, error)
	FindInTable(ctx context.Context, table string, id int64) (*models.TaxonomyItem, error)
	InsertInTable(ctx context.Context, table, name, slug string, desc *string, active bool) (*models.TaxonomyItem, bool, error)
	UpdateInTable(ctx context.Context, table string, id int64, name, slug string, desc *string, active bool) (*models.TaxonomyItem, bool, error)
	DeleteInTable(ctx context.Context, table string, id int64) (bool, error)
}

type PostgresMasterDataRepo struct{}

func (PostgresMasterDataRepo) ListTable(ctx context.Context, table string) ([]models.TaxonomyItem, error) {
	items, err := db.Select[models.TaxonomyItem](ctx, fmt.Sprintf("SELECT id, name, slug, description, is_active, created_at, updated_at FROM %s ORDER BY name", table))
	return orEmpty(items), err
}

func (PostgresMasterDataRepo) FindInTable(ctx context.Context, table string, id int64) (*models.TaxonomyItem, error) {
	item, err := db.SelectOne[models.TaxonomyItem](ctx, fmt.Sprintf("SELECT id, name, slug, description, is_active, created_at, updated_at FROM %s WHERE id = ?", table), id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &item, err
}

func (PostgresMasterDataRepo) InsertInTable(ctx context.Context, table, name, slug string, desc *string, active bool) (*models.TaxonomyItem, bool, error) {
	item, err := db.SelectOne[models.TaxonomyItem](ctx,
		fmt.Sprintf("INSERT INTO %s (name, slug, description, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) RETURNING id, name, slug, description, is_active, created_at, updated_at", table),
		name, slug, desc, active,
	)
	if db.IsUniqueViolation(err) {
		return nil, true, nil
	}
	return &item, false, err
}

func (PostgresMasterDataRepo) UpdateInTable(ctx context.Context, table string, id int64, name, slug string, desc *string, active bool) (*models.TaxonomyItem, bool, error) {
	item, err := db.SelectOne[models.TaxonomyItem](ctx,
		fmt.Sprintf("UPDATE %s SET name = ?, slug = ?, description = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? RETURNING id, name, slug, description, is_active, created_at, updated_at", table),
		name, slug, desc, active, id,
	)
	if db.IsUniqueViolation(err) {
		return nil, true, nil
	}
	return &item, false, err
}

func (PostgresMasterDataRepo) DeleteInTable(ctx context.Context, table string, id int64) (bool, error) {
	res, err := db.Exec(ctx, fmt.Sprintf("DELETE FROM %s WHERE id = ?", table), id)
	if err != nil {
		return false, err
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}
