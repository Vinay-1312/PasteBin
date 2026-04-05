package handler

import (
	"net/http"

	"github.com/snipshare/snipshare/internal/search"
	"github.com/snipshare/snipshare/pkg/response"
)

type SearchHandler struct {
	searchClient *search.Client
}

func NewSearchHandler(searchClient *search.Client) *SearchHandler {
	return &SearchHandler{searchClient: searchClient}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	language := r.URL.Query().Get("language")
	page := queryInt(r, "page", 1)
	limit := queryInt(r, "limit", 20)
	if limit > 100 {
		limit = 100
	}

	result, err := h.searchClient.SearchGists(r.Context(), q, language, page, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "search_error", "Search failed")
		return
	}
	response.JSONWithMeta(w, http.StatusOK, result.Hits, response.Meta{
		Page:  page,
		Limit: limit,
		Total: result.Total,
	})
}
