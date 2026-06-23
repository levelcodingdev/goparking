package parkingsessions

import "errors"

var ErrNoActiveParkingSession = errors.New(
	"no active parking session",
)
