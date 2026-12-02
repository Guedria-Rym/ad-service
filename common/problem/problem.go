// Package problem writes HTTP error responses in the "Problem Details for HTTP APIs" format (RFC 9457).
package problem

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ContentType is the media type of a problem details response.
const ContentType = "application/problem+json"

// Type describes a kind of problem: every response of that kind shares its URI, title and status.
type Type struct {
	// URI identifies the problem type. "about:blank" means the problem has no meaning beyond its HTTP status.
	URI string
	// Title is a short, human-readable summary of the problem type. It does not change between occurrences.
	Title string
	// Status is the HTTP status code of the response.
	Status int
}

// Details is the JSON body of a problem details response.
type Details struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

var (
	// Unauthorized is returned when the request does not identify the caller.
	Unauthorized = Type{URI: "about:blank", Title: http.StatusText(http.StatusUnauthorized), Status: http.StatusUnauthorized}
	// Internal is returned when the server failed to handle a valid request.
	Internal = Type{URI: "about:blank", Title: http.StatusText(http.StatusInternalServerError), Status: http.StatusInternalServerError}
)

// Write sends a problem of the given type. Detail explains this occurrence to the client: it must never carry
// internal information such as SQL errors.
func Write(rw http.ResponseWriter, r *http.Request, t Type, detail string) {
	rw.Header().Set("Content-Type", ContentType)
	rw.WriteHeader(t.Status)
	_ = json.NewEncoder(rw).Encode(Details{
		Type:     t.URI,
		Title:    t.Title,
		Status:   t.Status,
		Detail:   detail,
		Instance: r.URL.Path,
	})
}

// WriteInternal logs err and sends an Internal problem that does not reveal it to the client.
func WriteInternal(rw http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "unable to handle request",
		"method", r.Method, "path", r.URL.Path, "error", err)

	Write(rw, r, Internal, "")
}
