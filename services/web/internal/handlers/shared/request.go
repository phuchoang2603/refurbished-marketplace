package shared

import (
	"net/http"
	"net/url"
	"strings"

	webAuth "github.com/phuchoang2603/refurbished-marketplace/services/web/internal/auth"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"
)

func RequirePathValue(w http.ResponseWriter, r *http.Request, key, errorMessage string) (string, bool) {
	value := strings.TrimSpace(chi.URLParam(r, key))
	if value == "" {
		WriteBadRequest(w, r, errorMessage)
		return "", false
	}
	return value, true
}

func RequireUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID, ok := webAuth.UserIDFromContext(r.Context())
	if !ok || userID == "" {
		WriteUnauthorized(w, r)
		return "", false
	}
	return userID, true
}

func NextTargetFromRequest(r *http.Request, fallback string) string {
	if r == nil {
		return fallback
	}
	return sanitizeRedirectTarget(r.URL.Query().Get("next"), fallback)
}

func Redirect(w http.ResponseWriter, r *http.Request, location string, status int) {
	if r != nil && acceptsDatastar(r) {
		sse := datastar.NewSSE(w, r)
		_ = sse.Redirect(location)
		return
	}
	http.Redirect(w, r, location, status)
}

func sanitizeRedirectTarget(raw, fallback string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return fallback
	}
	if !strings.HasPrefix(parsed.Path, "/") {
		return fallback
	}
	if strings.HasPrefix(parsed.Path, "//") {
		return fallback
	}
	return parsed.RequestURI()
}
