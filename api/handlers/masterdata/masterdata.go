package masterdata

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services"
)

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
	payload, err := services.From(r).Taxonomies.ListAll(r)
	if err != nil {
		return web.Fail(err)
	}
	if wantsJSON(r) {
		return web.JSON(payload)
	}
	return inertia.Render("Admin/MasterData/Index", inertia.Props(payload))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTaxonomy]()
	if err != nil {
		return web.Fail(err)
	}
	item, err := services.From(r).Taxonomies.Create(r, r.PathValue("kind"), form.Name, form.Description, form.IsActive)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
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
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateTaxonomy]()
	if err != nil {
		return web.Fail(err)
	}
	name, setName := form.Name.Get()
	desc, setDesc := form.Description.Get()
	active, setActive := form.IsActive.Get()
	updated, err := services.From(r).Taxonomies.Update(r, r.PathValue("kind"), id, setName, name, setDesc, desc, setActive, active)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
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
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := services.From(r).Taxonomies.Delete(r, r.PathValue("kind"), id); err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if wantsJSON(r) {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Master data item deleted.")
	return web.Redirect("/admin/master-data")
}

func wantsJSON(r *web.Request) bool { return r.WantsJSON() && r.Header.Get("X-Inertia") == "" }
