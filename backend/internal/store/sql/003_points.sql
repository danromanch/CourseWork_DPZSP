-- Bonus points can pay for a booking: 1 point = 1 UAH.
ALTER TABLE bookings ADD COLUMN points_used INT NOT NULL DEFAULT 0 CHECK (points_used >= 0);
