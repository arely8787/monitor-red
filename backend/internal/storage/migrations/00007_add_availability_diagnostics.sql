-- +goose Up
ALTER TABLE metric_samples
  ALTER COLUMN available DROP NOT NULL,
  ADD COLUMN diagnostic_code TEXT;

-- +goose Down
-- Fail rather than turn indeterminate observations into an invented boolean.
ALTER TABLE metric_samples
  ALTER COLUMN available SET NOT NULL,
  DROP COLUMN diagnostic_code;
