-- Tiers (booking packages) belong to a hall or to a section.
CREATE TABLE tiers (
    id          BIGSERIAL PRIMARY KEY,
    hall_id     BIGINT REFERENCES halls(id) ON DELETE CASCADE,
    section_id  BIGINT REFERENCES sections(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    perks       TEXT NOT NULL DEFAULT '',
    price       NUMERIC(10,2) NOT NULL CHECK (price >= 0),
    position    INT NOT NULL DEFAULT 0,
    CHECK ((hall_id IS NULL) <> (section_id IS NULL))
);
CREATE INDEX tiers_hall_idx ON tiers (hall_id);
CREATE INDEX tiers_section_idx ON tiers (section_id);

-- Loyalty cards apply only where the owner enables them.
ALTER TABLE halls    ADD COLUMN loyalty_enabled BOOLEAN NOT NULL DEFAULT TRUE;
ALTER TABLE sections ADD COLUMN loyalty_enabled BOOLEAN NOT NULL DEFAULT TRUE;

-- Price now comes from the chosen tier.
ALTER TABLE sections DROP COLUMN price;
ALTER TABLE sessions DROP COLUMN price;
DROP TABLE memberships;

ALTER TABLE bookings ADD COLUMN tier_id BIGINT REFERENCES tiers(id) ON DELETE SET NULL;
ALTER TABLE bookings ADD COLUMN tier_name TEXT NOT NULL DEFAULT '';
