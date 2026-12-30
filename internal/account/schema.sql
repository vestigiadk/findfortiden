-- Ligger i sin egen database, så importen af fortidsminder aldrig kan røre brugernes data.
CREATE TABLE IF NOT EXISTS account (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email      text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Et forsøg på at logge ind. Det bliver liggende et døgn, så antallet af mails kan begrænses.
CREATE TABLE IF NOT EXISTS login (
    token_hash bytea PRIMARY KEY,
    code_hash  bytea NOT NULL,
    email      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    attempts   integer NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS login_created_idx ON login (created_at);

CREATE TABLE IF NOT EXISTS session (
    token_hash bytea PRIMARY KEY,
    account_id bigint NOT NULL REFERENCES account ON DELETE CASCADE,
    used_at    timestamptz NOT NULL DEFAULT now()
);
-- Om brugeren har bedt om at blive husket, efter at browseren er lukket.
ALTER TABLE session ADD COLUMN IF NOT EXISTS remember boolean NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS session_account_idx ON session (account_id);

CREATE TABLE IF NOT EXISTS mark (
    account_id  bigint NOT NULL REFERENCES account ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('saved', 'visited')),
    monument_id integer NOT NULL CHECK (monument_id > 0),
    marked_at   timestamptz NOT NULL,
    PRIMARY KEY (account_id, kind, monument_id)
);
