package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/seeders/demo"
)

// All registers only the necessary top-level seeders.
// Core seeders live in focused files; optional demo data lives in database/seeders/demo.
var All = []laravel.Seeder{
	{Name: "rbac", Run: seedRolesAndPermissions, WithoutEvents: true},
	{Name: "taxonomies", Run: seedTaxonomies, WithoutEvents: true},
	{Name: "users", Run: seedDefaultUsers, WithoutEvents: true},
	{Name: "demo", Run: demo.Seed, WithoutEvents: true},
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	for _, name := range []string{"rbac", "taxonomies", "users", "demo"} {
		if err := laravel.CallSeeder(ctx, name); err != nil {
			return err
		}
	}
	return nil
}
