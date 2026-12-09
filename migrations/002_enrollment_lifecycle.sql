ALTER TABLE enrollments
    ADD COLUMN suspension_reason VARCHAR(500) NULL,
    ADD COLUMN suspended_at TIMESTAMPTZ NULL;