package masterdata

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var kindToTable = map[string]string{
	"hotel-types":     "hotel_types",
	"traveller-types": "traveller_types",
	"amenities":       "amenities",
	"badges":          "badges",
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

type StoreTaxonomy struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
}

func (f *StoreTaxonomy) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

type UpdateTaxonomy struct {
	Name        validation.Sometimes[string]  `json:"name"`
	Description validation.Sometimes[*string] `json:"description"`
	IsActive    validation.Sometimes[bool]    `json:"is_active"`
}

func (f *UpdateTaxonomy) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func Index(r *web.Request) *web.Response {
	hotelTypes, err := loadTable(r, "hotel_types")
	if err != nil {
		return web.Fail(err)
	}
	travellerTypes, err := loadTable(r, "traveller_types")
	if err != nil {
		return web.Fail(err)
	}
	amenities, err := loadTable(r, "amenities")
	if err != nil {
		return web.Fail(err)
	}
	badges, err := loadTable(r, "badges")
	if err != nil {
		return web.Fail(err)
	}

	payload := map[string]any{
		"hotelTypes":     hotelTypes,
		"travellerTypes": travellerTypes,
		"amenities":      amenities,
		"badges":         badges,
	}

	if wantsJSON(r) {
		return web.JSON(payload)
	}

	return inertia.Render("Admin/MasterData/Index", inertia.Props(payload))
}

func Store(r *web.Request) *web.Response {
	table, ok := kindToTable[r.PathValue("kind")]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[StoreTaxonomy]()
	if err != nil {
		return web.Fail(err)
	}

	isActive := true
	if form.IsActive != nil {
		isActive = *form.IsActive
	}

	slug := slugify(form.Name)
	item, err := db.SelectOne[models.TaxonomyItem](
		r,
		fmt.Sprintf(
			`INSERT INTO %s (name, slug, description, is_active, created_at, updated_at)
			 VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
			 RETURNING id, name, slug, description, is_active, created_at, updated_at`,
			table,
		),
		strings.TrimSpace(form.Name),
		slug,
		form.Description,
		isActive,
	)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "An item with this name already exists.")
		}
		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.Created(map[string]any{"item": item})
	}

	inertia.Flash(r, "success", "Master data item created.")

	return web.Redirect("/admin/master-data")
}

func Update(r *web.Request) *web.Response {
	table, ok := kindToTable[r.PathValue("kind")]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	existing, err := db.SelectOne[models.TaxonomyItem](
		r,
		fmt.Sprintf("SELECT id, name, slug, description, is_active, created_at, updated_at FROM %s WHERE id = ?", table),
		id,
	)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTaxonomy]()
	if err != nil {
		return web.Fail(err)
	}

	name := existing.Name
	slug := existing.Slug
	if v, ok := form.Name.Get(); ok {
		name = strings.TrimSpace(v)
		slug = slugify(name)
	}
	desc := existing.Description
	if v, ok := form.Description.Get(); ok {
		desc = v
	}
	active := existing.IsActive
	if v, ok := form.IsActive.Get(); ok {
		active = v
	}

	updated, err := db.SelectOne[models.TaxonomyItem](
		r,
		fmt.Sprintf(
			`UPDATE %s
			 SET name = ?, slug = ?, description = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP
			 WHERE id = ?
			 RETURNING id, name, slug, description, is_active, created_at, updated_at`,
			table,
		),
		name, slug, desc, active, id,
	)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "An item with this name already exists.")
		}
		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.JSON(map[string]any{"item": updated})
	}

	inertia.Flash(r, "success", "Master data item updated.")

	return web.Redirect("/admin/master-data")
}

func Destroy(r *web.Request) *web.Response {
	table, ok := kindToTable[r.PathValue("kind")]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	res, err := db.Exec(r, fmt.Sprintf("DELETE FROM %s WHERE id = ?", table), id)
	if err != nil {
		return web.Fail(err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return web.Abort(http.StatusNotFound)
	}

	if wantsJSON(r) {
		return web.NoContent()
	}

	inertia.Flash(r, "success", "Master data item deleted.")

	return web.Redirect("/admin/master-data")
}

func loadTable(r *web.Request, table string) ([]models.TaxonomyItem, error) {
	items, err := db.Select[models.TaxonomyItem](
		r,
		fmt.Sprintf("SELECT id, name, slug, description, is_active, created_at, updated_at FROM %s ORDER BY name", table),
	)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []models.TaxonomyItem{}, nil
	}

	return items, nil
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonAlnumRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func wantsJSON(r *web.Request) bool {
	return r.WantsJSON() && r.Header.Get("X-Inertia") == ""
}
