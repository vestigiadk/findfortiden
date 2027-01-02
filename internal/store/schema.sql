CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE IF NOT EXISTS monument (
    id              integer PRIMARY KEY,
    site_no         text NOT NULL,
    protection_id   text NOT NULL,
    name            text NOT NULL,
    museum          text NOT NULL,
    protection_zone boolean NOT NULL,
    type            text NOT NULL,
    dating          text NOT NULL,
    period          text NOT NULL,
    source_url      text NOT NULL,
    search          text NOT NULL,
    geom            geometry(Point, 4326) NOT NULL
);
CREATE INDEX IF NOT EXISTS monument_geom_idx ON monument USING gist (geom);
CREATE INDEX IF NOT EXISTS monument_search_idx ON monument USING gin (search gin_trgm_ops);
CREATE INDEX IF NOT EXISTS monument_type_idx ON monument (type);
CREATE INDEX IF NOT EXISTS monument_period_idx ON monument (period);

-- Links til artikler om fortidsmindet, i den rækkefølge de skal vises.
ALTER TABLE monument ADD COLUMN IF NOT EXISTS articles jsonb NOT NULL DEFAULT '[]';
-- Parkering, toiletter og kørestolsadgang. NULL, indtil det er importeret.
ALTER TABLE monument ADD COLUMN IF NOT EXISTS access jsonb;
-- Registerets udpegning som seværdighed (world, national, local) og skilt på stedet.
ALTER TABLE monument ADD COLUMN IF NOT EXISTS attraction text NOT NULL DEFAULT '';
ALTER TABLE monument ADD COLUMN IF NOT EXISTS sign boolean NOT NULL DEFAULT false;
-- Fortidsminder med samme navn, der ligger tæt sammen, har samme gruppe: det laveste id i den.
ALTER TABLE monument ADD COLUMN IF NOT EXISTS group_id integer;
-- Kun for fredede bygninger: om man kan besøge dem (inside) eller kun se dem udefra (outside).
ALTER TABLE monument ADD COLUMN IF NOT EXISTS visit text NOT NULL DEFAULT '';
ALTER TABLE monument ADD COLUMN IF NOT EXISTS building jsonb;
-- Kun for kirker.
ALTER TABLE monument ADD COLUMN IF NOT EXISTS church jsonb;

CREATE TABLE IF NOT EXISTS import_run (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    finished_at timestamptz NOT NULL DEFAULT now(),
    count       integer NOT NULL
);
-- Alle kortpunkter som gzippet GeoJSON. Kun den seneste import har dem.
ALTER TABLE import_run ADD COLUMN IF NOT EXISTS points bytea;
