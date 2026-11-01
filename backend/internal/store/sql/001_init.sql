CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    phone         TEXT NOT NULL DEFAULT '',
    photo_url     TEXT NOT NULL DEFAULT '',
    preferences   TEXT NOT NULL DEFAULT '',
    role          TEXT NOT NULL DEFAULT 'client' CHECK (role IN ('client', 'admin')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE halls (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    address     TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    capacity    INT NOT NULL CHECK (capacity > 0)
);

CREATE TABLE trainers (
    id   BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    bio  TEXT NOT NULL DEFAULT ''
);

CREATE TABLE sections (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    sport       TEXT NOT NULL,
    level       TEXT NOT NULL DEFAULT 'beginner',
    age_group   TEXT NOT NULL DEFAULT 'adults',
    description TEXT NOT NULL DEFAULT '',
    hall_id     BIGINT NOT NULL REFERENCES halls(id) ON DELETE CASCADE,
    trainer_id  BIGINT REFERENCES trainers(id) ON DELETE SET NULL,
    price       NUMERIC(10,2) NOT NULL CHECK (price >= 0)
);

CREATE TABLE sessions (
    id         BIGSERIAL PRIMARY KEY,
    kind       TEXT NOT NULL CHECK (kind IN ('section', 'hall')),
    section_id BIGINT REFERENCES sections(id) ON DELETE CASCADE,
    hall_id    BIGINT NOT NULL REFERENCES halls(id) ON DELETE CASCADE,
    title      TEXT NOT NULL,
    starts_at  TIMESTAMPTZ NOT NULL,
    ends_at    TIMESTAMPTZ NOT NULL,
    capacity   INT NOT NULL CHECK (capacity > 0),
    price      NUMERIC(10,2) NOT NULL CHECK (price >= 0),
    is_pool    BOOLEAN NOT NULL DEFAULT FALSE
);
CREATE INDEX sessions_starts_at_idx ON sessions (starts_at);

CREATE TABLE bookings (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id    BIGINT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    status        TEXT NOT NULL DEFAULT 'pending',
    price         NUMERIC(10,2) NOT NULL DEFAULT 0,
    points_earned INT NOT NULL DEFAULT 0,
    payment_ref   TEXT NOT NULL DEFAULT '',
    reminded      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX bookings_user_idx ON bookings (user_id);
CREATE INDEX bookings_session_idx ON bookings (session_id);

CREATE TABLE memberships (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type        TEXT NOT NULL CHECK (type IN ('monthly', 'corporate')),
    valid_until TIMESTAMPTZ NOT NULL,
    price       NUMERIC(10,2) NOT NULL
);

CREATE TABLE loyalty_cards (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    tier    TEXT NOT NULL DEFAULT 'standard',
    points  INT NOT NULL DEFAULT 0
);

CREATE TABLE promotions (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    percent    NUMERIC(5,2) NOT NULL CHECK (percent > 0 AND percent <= 100),
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE notifications (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      TEXT NOT NULL,
    body       TEXT NOT NULL,
    read       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user_idx ON notifications (user_id, created_at DESC);
