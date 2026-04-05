package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/snipshare/snipshare/internal/handler"
	"github.com/snipshare/snipshare/internal/service"
)

func TestGistHandler_Create_RequiresAuth(t *testing.T) {
	// Without auth middleware, handler still calls GetUserID which returns zero UUID.
	// This is a placeholder showing the httptest pattern.
	t.Skip("requires full service wiring — see integration tests")
}

func TestGistHandler_ListPublic(t *testing.T) {
	t.Skip("requires database")
}

func TestGistHandler_GetByShortCode_NotFound(t *testing.T) {
	t.Skip("requires database")
}

// exampleHTTPTest shows the httptest pattern used for handler tests.
func exampleHTTPTest(t *testing.T) {
	t.Helper()
	r := chi.NewRouter()
	_ = handler.NewGistHandler(nil)
	_ = service.ErrForbidden

	req := httptest.NewRequest(http.MethodGet, "/api/v1/gists", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		// No routes registered — 404 expected
	}

	var resp map[string]interface{}
	_ = json.NewDecoder(strings.NewReader(w.Body.String())).Decode(&resp)
}
