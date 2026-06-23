CREATE TABLE parking_sessions (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL
        REFERENCES users(id),

    spot_id BIGINT NOT NULL
        REFERENCES parking_spots(id),

    reservation_id BIGINT
        REFERENCES reservations(id),

    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    ended_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_active_session_spot
ON parking_sessions(spot_id)
WHERE ended_at IS NULL;

CREATE UNIQUE INDEX idx_active_session_user
ON parking_sessions(user_id)
WHERE ended_at IS NULL;