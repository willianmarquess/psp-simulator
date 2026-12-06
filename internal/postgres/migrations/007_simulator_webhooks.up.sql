CREATE TABLE scenario (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    receiver_id text NOT NULL,
    amount_cents bigint NOT NULL CHECK(amount_cents>0),
    config jsonb NOT NULL,
    UNIQUE(receiver_id,amount_cents)
);
ALTER TABLE cob ADD COLUMN scenario jsonb;
ALTER TABLE pix ADD COLUMN scenario jsonb;
CREATE TABLE webhook (
    receiver_id text NOT NULL,
    key text NOT NULL,
    url text NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY(receiver_id,key)
);
CREATE TABLE simulator_job (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    receiver_id text NOT NULL,
    kind text NOT NULL CHECK(kind IN ('PAY','REFUND','SPONTANEOUS','WEBHOOK')),
    dedupe_key text NOT NULL,
    payload jsonb NOT NULL,
    due_at timestamptz NOT NULL,
    locked_until timestamptz,
    attempts integer NOT NULL DEFAULT 0,
    status text NOT NULL DEFAULT 'PENDING' CHECK(status IN ('PENDING','DONE','FAILED')),
    last_error text NOT NULL DEFAULT '',
    UNIQUE(receiver_id,kind,dedupe_key)
);
CREATE INDEX simulator_job_due_idx ON simulator_job(due_at,id) WHERE status='PENDING';
CREATE INDEX simulator_job_receiver_idx ON simulator_job(receiver_id,id DESC);
