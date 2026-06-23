package reservations

import "errors"

var (
	ErrSpotNotFound = errors.New(
		"spot not found",
	)

	ErrSpotAlreadyReserved = errors.New(
		"spot already reserved",
	)

	ErrSpotOccupied = errors.New(
		"spot is occupied",
	)

	ErrUserAlreadyReserved = errors.New(
		"user already has an active reservation",
	)

	ErrUserAlreadyParked = errors.New(
		"user already has an active parking session",
	)

	ErrSpotDisabled = errors.New(
		"spot is disabled",
	)

	ErrReservationNotFound = errors.New(
		"reservation not found",
	)

	ErrReservationExpired = errors.New(
		"reservation expired",
	)

	ErrReservationCancelled = errors.New(
		"reservation cancelled",
	)

	ErrReservationAlreadyConfirmed = errors.New(
		"reservation already confirmed",
	)

	ErrReservationNotOwned = errors.New(
		"reservation does not belong to user",
	)

	ErrReservationNotActive = errors.New(
		"reservation is not active",
	)
)
