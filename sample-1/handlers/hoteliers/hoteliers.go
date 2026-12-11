package hoteliers

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/rbac"
)

type StoreHotelier struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *StoreHotelier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

type UpdateHotelier struct {
	Name     validation.Sometimes[string] `json:"name"`
	Email    validation.Sometimes[string] `json:"email" transform:"lowercase"`
	Password validation.Sometimes[string] `json:"password"`

	target models.User
}

func (f *UpdateHotelier) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Bail, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.target)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	roleID, err := rbac.RoleIDByName(r, models.RoleHotelier)
	if err != nil {
		return web.Fail(err)
	}

	restrictedHoteliers, allowedHotelierIDs, err := rbac.AllowedHotelierIDs(r, user)
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.User]().WhereEq("role_id", roleID).OrderBy("id")
	if restrictedHoteliers {
		if len(allowedHotelierIDs) == 0 {
			query = query.WhereEq("id", -1)
		} else {
			query = query.WhereIn("id", allowedHotelierIDs)
		}
	}
	users, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.JSON(map[string]any{
			"hoteliers": users,
		})
	}

	type countRow struct {
		HotelierID int64 `db:"hotelier_id"`
		Total      int64 `db:"total"`
	}
	restrictedHotels, allowedHotelIDs, err := rbac.AdminHotelScope(r, user)
	if err != nil {
		return web.Fail(err)
	}
	var rows []countRow
	if restrictedHotels && len(allowedHotelIDs) == 0 {
		rows = []countRow{}
	} else if restrictedHotels {
		rows, err = db.Select[countRow](r, "SELECT hotelier_id, COUNT(*) AS total FROM hotels WHERE id IN (?) GROUP BY hotelier_id", db.In(allowedHotelIDs))
	} else {
		rows, err = db.Select[countRow](r, "SELECT hotelier_id, COUNT(*) AS total FROM hotels GROUP BY hotelier_id")
	}
	if err != nil {
		return web.Fail(err)
	}
	hotelCounts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		hotelCounts[row.HotelierID] = row.Total
	}

	return inertia.Render("Admin/Hoteliers/Index", inertia.Props{
		"hoteliers":   users,
		"hotelCounts": hotelCounts,
	})
}

func Show(r *web.Request) *web.Response {
	hotelier, err := findHotelierFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotelier(r, models.CurrentUser(r), hotelier.ID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}

	return web.JSON(map[string]any{
		"hotelier": hotelier,
	})
}

func Store(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[StoreHotelier]()
	if err != nil {
		return web.Fail(err)
	}

	roleID, err := rbac.RoleIDByName(r, models.RoleHotelier)
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	hotelier := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashed,
		RoleID:   &roleID,
	}
	if err := model.Create(r, &hotelier); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "The email has already been taken.")
		}

		return web.Fail(err)
	}
	if actor != nil {
		_, _ = db.Exec(r, "UPDATE users SET created_by = ? WHERE id = ?", actor.ID, hotelier.ID)
	}

	audit.Record(r, audit.Entry{
		EntityType: "hotelier",
		EntityID:   audit.Int64Ptr(hotelier.ID),
		Action:     "hotelier.created",
		Summary:    "Created hotelier account " + hotelier.Name + " (" + hotelier.Email + ")",
	})

	if wantsJSON(r) {
		return web.Created(map[string]any{
			"hotelier": hotelier,
		})
	}

	inertia.Flash(r, "success", "Hotelier account created.")

	return web.Redirect("/admin/hoteliers")
}

func Update(r *web.Request) *web.Response {
	hotelier, err := findHotelierFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotelier(r, models.CurrentUser(r), hotelier.ID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}

	form := UpdateHotelier{target: hotelier}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":  form.Name,
		"email": form.Email,
	}

	if password, present := form.Password.Get(); present {
		hashed, err := hash.Make(r, password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
	}

	if err := model.Update(r, &hotelier, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "The email has already been taken.")
		}

		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.JSON(map[string]any{
			"hotelier": hotelier,
		})
	}

	inertia.Flash(r, "success", "Hotelier updated.")

	return web.Redirect("/admin/hoteliers")
}

func Destroy(r *web.Request) *web.Response {
	hotelier, err := findHotelierFromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	if ok, err := rbac.CanAdminAccessHotelier(r, models.CurrentUser(r), hotelier.ID); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Abort(404)
	}

	if err := model.Delete(r, &hotelier); err != nil {
		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.NoContent()
	}

	inertia.Flash(r, "success", "Hotelier deleted.")

	return web.Redirect("/admin/hoteliers")
}

func findHotelierFromRoute(r *web.Request) (models.User, error) {
	roleID, err := rbac.RoleIDByName(r, models.RoleHotelier)
	if err != nil {
		return models.User{}, err
	}

	return model.Query[models.User]().
		WhereEq("role_id", roleID).
		FromRoute(r, "hotelier")
}

func wantsJSON(r *web.Request) bool {
	return r.WantsJSON() && r.Header.Get("X-Inertia") == ""
}

