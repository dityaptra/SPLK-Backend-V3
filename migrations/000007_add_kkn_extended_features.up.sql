-- Migrasi 000007: Master Wilayah, Blog, Pemonev, Running Text, Kuota Prodi, dan Bukti Kunjungan KKN

-- 1. Master Wilayah KKN (Kabupaten -> Kecamatan -> Desa)
CREATE TABLE IF NOT EXISTS "kabupaten" (
    "id"   SERIAL       NOT NULL,
    "nama" VARCHAR(100) NOT NULL,
    "kode" VARCHAR(20)  UNIQUE,
    PRIMARY KEY ("id")
);

CREATE TABLE IF NOT EXISTS "kecamatan" (
    "id"           SERIAL       NOT NULL,
    "id_kabupaten" INTEGER      NOT NULL REFERENCES "kabupaten"("id") ON DELETE CASCADE,
    "nama"         VARCHAR(100) NOT NULL,
    "kode"         VARCHAR(20),
    PRIMARY KEY ("id")
);

CREATE TABLE IF NOT EXISTS "desa" (
    "id"           SERIAL       NOT NULL,
    "id_kecamatan" INTEGER      NOT NULL REFERENCES "kecamatan"("id") ON DELETE CASCADE,
    "nama"         VARCHAR(100) NOT NULL,
    "kode"         VARCHAR(20),
    PRIMARY KEY ("id")
);

ALTER TABLE "tempat_program"
    ADD COLUMN IF NOT EXISTS "id_desa" INTEGER REFERENCES "desa"("id") ON DELETE SET NULL;

-- 2. Blog KKN
CREATE TABLE IF NOT EXISTS "blog_kkn" (
    "id"                SERIAL       NOT NULL,
    "id_kelompok_kkn"   INTEGER      REFERENCES "kelompok_kkn"("id") ON DELETE SET NULL,
    "id_tempat_program" INTEGER      REFERENCES "tempat_program"("id") ON DELETE SET NULL,
    "id_user"           INTEGER      NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "judul"             VARCHAR(200) NOT NULL,
    "isi"               TEXT         NOT NULL,
    "lokasi"            VARCHAR(150),
    "foto_url"          VARCHAR(255),
    "foto_nama"         VARCHAR(255),
    "created_at"        TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"        TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 3. Pemonev KKN (penugasan dosen pemonev per kelompok KKN)
CREATE TABLE IF NOT EXISTS "pemonev_kkn" (
    "id"              SERIAL    NOT NULL,
    "id_periode"      INTEGER   NOT NULL REFERENCES "periode"("id") ON DELETE CASCADE,
    "id_kelompok_kkn" INTEGER   NOT NULL REFERENCES "kelompok_kkn"("id") ON DELETE CASCADE,
    "id_dosen"        INTEGER   NOT NULL REFERENCES "dosen"("id") ON DELETE CASCADE,
    "catatan"         TEXT,
    "created_at"      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    UNIQUE ("id_kelompok_kkn", "id_dosen")
);

-- 4. Running Text KKN
CREATE TABLE IF NOT EXISTS "running_text_kkn" (
    "id"         SERIAL    NOT NULL,
    "teks"       TEXT      NOT NULL,
    "is_aktif"   BOOLEAN   NOT NULL DEFAULT true,
    "urutan"     INTEGER   NOT NULL DEFAULT 0,
    "created_by" INTEGER   REFERENCES "users"("id") ON DELETE SET NULL,
    "created_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 5. Kuota Prodi KKN per desa/lokasi & periode
CREATE TABLE IF NOT EXISTS "kuota_prodi_kkn" (
    "id"                SERIAL    NOT NULL,
    "id_periode"        INTEGER   NOT NULL REFERENCES "periode"("id") ON DELETE CASCADE,
    "id_tempat_program" INTEGER   NOT NULL REFERENCES "tempat_program"("id") ON DELETE CASCADE,
    "id_prodi"          INTEGER   NOT NULL REFERENCES "program_studi"("id") ON DELETE CASCADE,
    "kuota"             INTEGER   NOT NULL CHECK ("kuota" >= 0),
    "created_at"        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"        TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    UNIQUE ("id_periode", "id_tempat_program", "id_prodi")
);

-- 6. Perluasan jenis dokumen untuk bukti kunjungan dosen KKN
COMMENT ON COLUMN "dokumen"."jenis_dokumen" IS 'mou | proposal | surat_ijin_ortu | proker | laporan_akhir | bukti_kunjungan | lainnya';

CREATE INDEX IF NOT EXISTS "idx_kecamatan_kabupaten" ON "kecamatan" ("id_kabupaten");
CREATE INDEX IF NOT EXISTS "idx_desa_kecamatan"      ON "desa" ("id_kecamatan");
CREATE INDEX IF NOT EXISTS "idx_blog_kkn_kelompok"   ON "blog_kkn" ("id_kelompok_kkn");
CREATE INDEX IF NOT EXISTS "idx_pemonev_kkn_dosen"   ON "pemonev_kkn" ("id_dosen");
CREATE INDEX IF NOT EXISTS "idx_kuota_prodi_kkn"     ON "kuota_prodi_kkn" ("id_periode", "id_tempat_program");
