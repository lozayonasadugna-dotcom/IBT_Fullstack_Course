package main

import (
	"errors"
	"net/http"

	"github.com/lozayonasadugna-dotcoms/addis-eats-api/day_56/internal/menu"
)

func (app *application) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, envelope{"status": "ok"})
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	fasting, ok := readBool(qs, "fasting")
	if qs.Has("fasting") && !ok {
		app.badRequest(w, "fasting must be true or false")
		return
	}

	sortBy, ok := readSort(qs, menu.SortFields, "name")
	if !ok {
		app.badRequest(w, "unknown sort: "+sortBy)
		return
	}

	q := menu.Query{Sort: sortBy}
	filters := map[string]any{}
	if qs.Has("fasting") {
		q.Fasting = &fasting
		filters["fasting"] = fasting
	}

	dishes, err := app.dishes.Filter(q)
	if err != nil {
		app.serverError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, envelope{
		"data": dishes,
		"meta": map[string]any{
			"count":   len(dishes),
			"sort":    sortBy,
			"filters": filters,
		},
	})
}

func (app *application) showDish(w http.ResponseWriter, r *http.Request) {
	id, err := readID(r)
	if err != nil {
		app.notFound(w, "dish not found")
		return
	}

	dish, err := app.dishes.ByID(id)
	switch {
	case errors.Is(err, menu.ErrNotFound):
		app.notFound(w, "dish not found")
	case err != nil:
		app.serverError(w, err)
	default:
		writeJSON(w, http.StatusOK, envelope{"data": dish})
	}
}
