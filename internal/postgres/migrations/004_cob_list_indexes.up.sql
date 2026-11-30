CREATE INDEX cob_created_at_txid_idx ON cob (created_at, txid);
CREATE INDEX cob_devedor_cpf_idx ON cob ((response #>> '{devedor,cpf}')) WHERE response #>> '{devedor,cpf}' IS NOT NULL;
CREATE INDEX cob_devedor_cnpj_idx ON cob ((response #>> '{devedor,cnpj}')) WHERE response #>> '{devedor,cnpj}' IS NOT NULL;
CREATE INDEX cob_location_present_idx ON cob ((response ? 'loc'));
CREATE INDEX cob_status_idx ON cob ((response ->> 'status'));
