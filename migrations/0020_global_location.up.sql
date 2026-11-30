ALTER TABLE users ADD COLUMN country_code char(2) NULL;
ALTER TABLE users ADD COLUMN region varchar(120) NULL;
ALTER TABLE users ADD COLUMN city varchar(120) NULL;
ALTER TABLE users ADD COLUMN city_key varchar(191) NULL;
ALTER TABLE users ADD COLUMN location_visible boolean NOT NULL DEFAULT true;

ALTER TABLE users ADD CONSTRAINT chk_users_country_code CHECK (country_code IS NULL OR REGEXP_LIKE(country_code, '^[A-Z]{2}$', 'c'));

CREATE INDEX users_country_code_idx ON users (country_code);
CREATE INDEX users_country_region_idx ON users (country_code, region);
CREATE INDEX users_country_region_city_key_idx ON users (country_code, region, city_key);

