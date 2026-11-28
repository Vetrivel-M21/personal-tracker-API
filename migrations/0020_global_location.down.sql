DROP INDEX users_country_region_city_key_idx ON users;
DROP INDEX users_country_region_idx ON users;
DROP INDEX users_country_code_idx ON users;

ALTER TABLE users DROP CHECK chk_users_country_code;

ALTER TABLE users DROP COLUMN location_visible;
ALTER TABLE users DROP COLUMN city_key;
ALTER TABLE users DROP COLUMN city;
ALTER TABLE users DROP COLUMN region;
ALTER TABLE users DROP COLUMN country_code;

