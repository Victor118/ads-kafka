-- ads_app is the role ads-api connects with. Unlike ads, the superuser created by the postgres image, it only reads
-- and writes the tables of the public schema: it has no right on the schema of another service, such as users.
CREATE ROLE ads_app LOGIN PASSWORD 'ads_app';

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ads_app;
-- The BIGSERIAL id of ads draws its values from a sequence.
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ads_app;

-- The same rights on the tables and sequences that later migrations create.
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ads_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO ads_app;
