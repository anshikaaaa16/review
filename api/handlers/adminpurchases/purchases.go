package adminpurchases

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	purchases, supplyOptions, err := services.From(r).Ops.AdminPurchasesIndex(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"purchases": purchases, "supply_options": supplyOptions})
	}
	return inertia.Render("Admin/Purchases/Index", inertia.Props{
		"purchases":     purchases,
		"supplyOptions": supplyOptions,
	})
}
