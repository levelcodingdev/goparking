CREATE TYPE reservation_status AS ENUM (
    'active',
    'confirmed',
    'cancelled',
    'expired'
);

CREATE TABLE reservations (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL
        REFERENCES users(id),

    spot_id BIGINT NOT NULL
        REFERENCES parking_spots(id),

    status reservation_status NOT NULL DEFAULT 'active',

    expires_at TIMESTAMPTZ NOT NULL,

    confirmed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_active_reservation_spot
ON reservations(spot_id)
WHERE status = 'active';

CREATE UNIQUE INDEX idx_active_reservation_user
ON reservations(user_id)
WHERE status = 'active';