package adminagents

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Index(r *web.Request) *web.Response {
	agents, err := services.From(r).Agents.List(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.WantsJSON() && r.Header.Get("X-Inertia") == "" {
		return web.JSON(map[string]any{"agents": agents})
	}
	return inertia.Render("Admin/Agents/Index", inertia.Props{"agents": agents})
}
