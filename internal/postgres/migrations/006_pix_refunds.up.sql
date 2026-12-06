CREATE TABLE pix (
    e2eid varchar(32) PRIMARY KEY,
    receiver_id text NOT NULL,
    txid varchar(35),
    request_hash bytea NOT NULL CHECK(octet_length(request_hash)=32),
    response jsonb NOT NULL,
    received_at timestamptz NOT NULL,
    payer_cpf varchar(11),
    payer_cnpj varchar(14),
    purchase_cents bigint NOT NULL CHECK(purchase_cents>=0),
    cash_cents bigint NOT NULL CHECK(cash_cents>=0),
    CHECK(purchase_cents+cash_cents>0),
    CHECK(payer_cpf IS NULL OR payer_cnpj IS NULL),
    UNIQUE(receiver_id,e2eid),
    FOREIGN KEY(receiver_id,txid) REFERENCES cob(receiver_id,txid)
);
CREATE INDEX pix_receiver_received_idx ON pix(receiver_id,received_at,e2eid);
CREATE INDEX pix_receiver_txid_idx ON pix(receiver_id,txid);
CREATE INDEX pix_receiver_cpf_idx ON pix(receiver_id,payer_cpf,received_at) WHERE payer_cpf IS NOT NULL;
CREATE INDEX pix_receiver_cnpj_idx ON pix(receiver_id,payer_cnpj,received_at) WHERE payer_cnpj IS NOT NULL;
CREATE TABLE refund (
    receiver_id text NOT NULL,
    e2eid varchar(32) NOT NULL,
    id varchar(35) NOT NULL,
    request jsonb NOT NULL,
    response jsonb NOT NULL,
    nature text NOT NULL CHECK(nature IN ('ORIGINAL','RETIRADA')),
    amount_cents bigint NOT NULL CHECK(amount_cents>0),
    status text NOT NULL CHECK(status IN ('EM_PROCESSAMENTO','DEVOLVIDO','NAO_REALIZADO')),
    PRIMARY KEY(receiver_id,e2eid,id),
    FOREIGN KEY(receiver_id,e2eid) REFERENCES pix(receiver_id,e2eid)
);
