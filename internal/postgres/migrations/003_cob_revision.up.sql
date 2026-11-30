CREATE TABLE cob_revision (
    txid varchar(35) NOT NULL REFERENCES cob (txid) ON DELETE CASCADE,
    revision integer NOT NULL CHECK (revision >= 0),
    response jsonb NOT NULL,
    revised_at timestamptz NOT NULL,
    PRIMARY KEY (txid, revision)
);

INSERT INTO cob_revision (txid, revision, response, revised_at)
SELECT txid, 0, response, created_at
FROM cob;
