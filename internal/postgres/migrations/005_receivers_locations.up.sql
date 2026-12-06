-- Existing data remains assigned to the original local receiver.
ALTER TABLE cob ADD COLUMN receiver_id text NOT NULL DEFAULT 'default';
ALTER TABLE cob_revision ADD COLUMN receiver_id text NOT NULL DEFAULT 'default';
ALTER TABLE cob_revision DROP CONSTRAINT cob_revision_txid_fkey;
ALTER TABLE cob_revision DROP CONSTRAINT cob_revision_pkey;
ALTER TABLE cob DROP CONSTRAINT cob_pkey;
ALTER TABLE cob ADD PRIMARY KEY (receiver_id, txid);
ALTER TABLE cob_revision ADD PRIMARY KEY (receiver_id, txid, revision);
ALTER TABLE cob_revision ADD FOREIGN KEY (receiver_id, txid) REFERENCES cob(receiver_id, txid);
CREATE INDEX cob_receiver_created_idx ON cob(receiver_id, created_at, txid);

CREATE TABLE location (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    receiver_id text NOT NULL,
    token text NOT NULL UNIQUE,
    txid varchar(35),
    created_at timestamptz NOT NULL,
    UNIQUE (receiver_id, txid),
    FOREIGN KEY (receiver_id, txid) REFERENCES cob(receiver_id, txid) DEFERRABLE INITIALLY DEFERRED
);
