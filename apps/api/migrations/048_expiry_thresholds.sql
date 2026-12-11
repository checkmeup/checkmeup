-- +goose Up

-- PRD expiry-thresholds: the days before expiry an SSL or domain monitor warns
-- at, highest first, picked from presets the API checks. Existing monitors
-- keep the 30, 14 and 7 days they warned at before; the API picks a new
-- monitor's default. alerted_30d, alerted_14d and alerted_7d keep their names
-- but now mark the first, second and third threshold warned, so the old
-- container reads them right during a deploy (ADR infrastructure).
ALTER TABLE ssl_monitors ADD COLUMN expiry_thresholds INTEGER[] NOT NULL DEFAULT '{30,14,7}'
    CHECK (cardinality(expiry_thresholds) = 3);
ALTER TABLE domain_monitors ADD COLUMN expiry_thresholds INTEGER[] NOT NULL DEFAULT '{30,14,7}'
    CHECK (cardinality(expiry_thresholds) = 3);

-- +goose Down
ALTER TABLE domain_monitors DROP COLUMN expiry_thresholds;
ALTER TABLE ssl_monitors DROP COLUMN expiry_thresholds;
