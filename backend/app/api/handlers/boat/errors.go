package boat

import (
	"errors"
	"net/http"

	boatservice "github.com/sysadminsmedia/homebox/backend/internal/boat/service"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/validate"
)

// mapDomainError translates Boatbox domain errors into HTTP responses.
//
// The domain layer returns plain sentinel errors so it stays free of HTTP
// concerns; this is the one place that decides what status each means. Note
// that upstream's *validate.RequestError has no Unwrap method, so wrapping must
// happen here at the edge — wrap earlier and errors.Is stops working for
// everyone downstream.
func mapDomainError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, boatservice.ErrCircularDependency),
		errors.Is(err, boatservice.ErrSelfReference):
		// Well-formed request, impossible graph.
		return validate.NewRequestError(err, http.StatusUnprocessableEntity)
	case errors.Is(err, boatservice.ErrNotQualified):
		// 422 rather than 400: the request is well-formed, but the boat's rules
		// forbid it.
		return validate.NewRequestError(err, http.StatusUnprocessableEntity)
	default:
		return err
	}
}
