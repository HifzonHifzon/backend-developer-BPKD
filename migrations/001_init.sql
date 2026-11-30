-- 001_init.sql — initial schema.
-- Money columns are whole Rupiah (BIGINT). Date columns hold WIB calendar dates.

CREATE TABLE tagihan (
    kode_bayar   TEXT PRIMARY KEY,
    nop          TEXT        NOT NULL,
    npwpd        TEXT        NOT NULL,
    nama_wp      TEXT        NOT NULL,
    tahun_pajak  INTEGER     NOT NULL,
    pokok        BIGINT      NOT NULL CHECK (pokok > 0),
    jatuh_tempo  DATE        NOT NULL,
    status       TEXT        NOT NULL DEFAULT 'BELUM_BAYAR'
                 CHECK (status IN ('BELUM_BAYAR', 'LUNAS')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX tagihan_npwpd_idx ON tagihan (npwpd);

CREATE TABLE program_insentif (
    kode            TEXT PRIMARY KEY,
    nama            TEXT    NOT NULL,
    jenis           TEXT    NOT NULL CHECK (jenis IN ('PERSEN', 'NOMINAL')),
    nilai           BIGINT  NOT NULL CHECK (nilai > 0),
    maks_potongan   BIGINT  NULL,
    min_pokok       BIGINT  NOT NULL DEFAULT 0,
    kuota           INTEGER NOT NULL CHECK (kuota >= 0),
    berlaku_mulai   DATE    NOT NULL,
    berlaku_sampai  DATE    NOT NULL,
    CHECK (berlaku_sampai >= berlaku_mulai)
);
