package hoteliers

import (
	"errors"
	"strconv"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/services"
)

type StoreHotelier struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *StoreHotelier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

type UpdateHotelier struct {
	Name     validation.Sometimes[string] `json:"name"`
	Email    validation.Sometimes[string] `json:"email" transform:"lowercase"`
	Password validation.Sometimes[string] `json:"password"`
}

func (f *UpdateHotelier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Index(r *web.Request) *web.Response {
	users, counts, err := services.From(r).Hoteliers.List(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if wantsJSON(r) {
		return web.JSON(map[string]any{"hoteliers": users})
	}
	return inertia.Render("Admin/Hoteliers/Index", inertia.Props{"hoteliers": users, "hotelCounts": counts})
}

func Show(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("hotelier"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	h, err := services.From(r).Hoteliers.FindScoped(r, models.CurrentUser(r), id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"hotelier": h})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreHotelier]()
	if err != nil {
		return web.Fail(err)
	}
	h, err := services.From(r).Hoteliers.Create(r, models.CurrentUser(r), form.Name, form.Email, form.Password)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		EntityType: "hotelier", EntityID: audit.Int64Ptr(h.ID), Action: "hotelier.created",
		Summary: "Created hotelier account " + h.Name + " (" + h.Email + ")",
	})
	if wantsJSON(r) {
		return web.Created(map[string]any{"hotelier": h})
	}
	inertia.Flash(r, "success", "Hotelier account created.")
	return web.Redirect("/admin/hoteliers")
}

func Update(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("hotelier"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	h, err := services.From(r).Hoteliers.FindScoped(r, models.CurrentUser(r), id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateHotelier]()
	if err != nil {
		return web.Fail(err)
	}
	var rawPw *string
	if pw, ok := form.Password.Get(); ok {
		rawPw = &pw
	}
	if err := services.From(r).Hoteliers.Update(r, h, map[string]any{"name": form.Name, "email": form.Email}, rawPw); err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			return web.Invalid(ve.Field, ve.Message)
		}
		return web.Fail(err)
	}
	if wantsJSON(r) {
		return web.JSON(map[string]any{"hotelier": h})
	}
	inertia.Flash(r, "success", "Hotelier updated.")
	return web.Redirect("/admin/hoteliers")
}

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("hotelier"), 10, 64)
	if err != nil || id <= 0 {
		return web.Abort(404)
	}
	if err := services.From(r).Hoteliers.Delete(r, models.CurrentUser(r), id); err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if wantsJSON(r) {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Hotelier deleted.")
	return web.Redirect("/admin/hoteliers")
}

func wantsJSON(r *web.Request) bool { return r.WantsJSON() && r.Header.Get("X-Inertia") == "" }
