-- 002_pembayaran.sql — payments and idempotency keys.
-- Money columns are whole Rupiah (BIGINT). dibayar_pada is an absolute instant.

-- ntpd numbers come from one global sequence. Gaps (rolled back payments)
-- are fine; uniqueness is what matters.
CREATE SEQUENCE ntpd_seq;

CREATE TABLE pembayaran (
    ntpd           TEXT PRIMARY KEY,
    kode_bayar     TEXT        NOT NULL UNIQUE REFERENCES tagihan (kode_bayar),
    npwpd          TEXT        NOT NULL,
    kode_insentif  TEXT        NULL REFERENCES program_insentif (kode),
    pokok          BIGINT      NOT NULL CHECK (pokok > 0),
    potongan       BIGINT      NOT NULL CHECK (potongan >= 0),
    denda          BIGINT      NOT NULL CHECK (denda >= 0),
    total_bayar    BIGINT      NOT NULL CHECK (total_bayar >= 0),
    dibayar_pada   TIMESTAMPTZ NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (total_bayar = pokok - potongan + denda)
);

-- Safety net for "one use per WP per program": the application checks this
-- under a lock, the index makes a violation impossible even if a check is
-- ever missed.
CREATE UNIQUE INDEX pembayaran_npwpd_insentif_uidx
    ON pembayaran (npwpd, kode_insentif)
    WHERE kode_insentif IS NOT NULL;

CREATE INDEX pembayaran_kode_insentif_idx ON pembayaran (kode_insentif);

-- Only successful responses are stored (the row is written in the same
-- transaction as the payment). request_hash fingerprints the request so the
-- same key cannot be reused for another bill or body.
CREATE TABLE idempotency_key (
    key            TEXT PRIMARY KEY,
    kode_bayar     TEXT        NOT NULL,
    request_hash   TEXT        NOT NULL,
    status_code    INTEGER     NOT NULL,
    response_body  TEXT        NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
