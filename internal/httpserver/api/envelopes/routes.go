package envelopes

import (
	_ "embed"

	"github.com/go-chi/chi/v5"

	"savvy-go/internal/httpserver/httpx/routing"
	"savvy-go/internal/httpserver/ui"
)

//go:embed openapi.yaml
var spec []byte

func init() {
	ui.AddSpec(spec)
	routing.Register(func(d *routing.Deps) []routing.Mount {
		return []routing.Mount{
			routing.SpaceWrite(Routes),
		}
	})
}

// Routes registers the envelope routes.
func Routes(r chi.Router) {
	r.Post("/envelopes/reorder", reorder)
	r.Get("/envelopes", index)
	r.Post("/envelopes", store)
	r.Get("/envelopes/{id}", show)
	r.Put("/envelopes/{id}", update)
	r.Patch("/envelopes/{id}", update)
	r.Delete("/envelopes/{id}", destroy)
}
