package places

import (
	"errors"

	"github.com/nguyentanvinh/recommendations-be/backend/internal/platform/handler"
)

// ErrNotFound is returned when no gm_places row matches the requested id.
var ErrNotFound = errors.New("places: not found")

// placeErrorMappings is how the service serves each sentinel the repository
// returns.
var placeErrorMappings = []handler.ErrorMapping{
	{Sentinel: ErrNotFound, Code: handler.CodeNotFound},
}
