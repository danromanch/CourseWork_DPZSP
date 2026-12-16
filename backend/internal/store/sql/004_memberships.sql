-- Every hall and section sells its own membership plans (different price, duration and discount).
CREATE TABLE membership_plans (
    id               BIGSERIAL PRIMARY KEY,
    hall_id          BIGINT REFERENCES halls(id) ON DELETE CASCADE,
    section_id       BIGINT REFERENCES sections(id) ON DELETE CASCADE,
    name             TEXT NOT NULL,
    kind             TEXT NOT NULL CHECK (kind IN ('monthly', 'corporate')),
    price            NUMERIC(10,2) NOT NULL CHECK (price >= 0),
    days             INT NOT NULL CHECK (days > 0),
    discount_percent INT NOT NULL CHECK (discount_percent BETWEEN 1 AND 100),
    CHECK ((hall_id IS NULL) <> (section_id IS NULL))
);
CREATE INDEX membership_plans_hall_idx ON membership_plans(hall_id);
CREATE INDEX membership_plans_section_idx ON membership_plans(section_id);

CREATE TABLE user_memberships (
    id          BIGSERIAL PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id     BIGINT NOT NULL REFERENCES membership_plans(id) ON DELETE CASCADE,
    price       NUMERIC(10,2) NOT NULL,
    valid_until TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX user_memberships_user_idx ON user_memberships(user_id, valid_until);
