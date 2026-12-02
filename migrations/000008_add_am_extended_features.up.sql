-- Migrasi 000008: Fitur Asistensi Mengajar (Flag Jenis, Pengaturan Jurnal/Proker, Jenis & Prasyarat Berkas, Kuota Prodi, Monev, Vicon, Ruang Kolaboratif, Dokumen Instrumen)

-- 1. Flag Jenis AM
CREATE TABLE IF NOT EXISTS "flag_jenis_am" (
    "id"         SERIAL       NOT NULL,
    "jenis"      VARCHAR(100) NOT NULL,
    "flag"       VARCHAR(50)  NOT NULL,
    "keterangan" TEXT,
    "is_aktif"   BOOLEAN      NOT NULL DEFAULT true,
    "created_at" TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at" TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 2 & 3. Pengaturan Jurnal AM & Pengaturan Proker AM
CREATE TABLE IF NOT EXISTS "pengaturan_am" (
    "id"               SERIAL      NOT NULL,
    "id_periode"       INTEGER     UNIQUE REFERENCES "periode"("id") ON DELETE CASCADE,
    "ketentuan_jurnal" TEXT        NOT NULL DEFAULT '',
    "batas_jurnal"     VARCHAR(30) NOT NULL DEFAULT 'Harian',
    "ketentuan_proker" TEXT        NOT NULL DEFAULT '',
    "is_aktif"         BOOLEAN     NOT NULL DEFAULT true,
    "updated_by"       INTEGER     REFERENCES "users"("id") ON DELETE SET NULL,
    "updated_at"       TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 6. Jenis Berkas AM
CREATE TABLE IF NOT EXISTS "jenis_berkas_am" (
    "id"         SERIAL       NOT NULL,
    "kode"       VARCHAR(50)  NOT NULL UNIQUE,
    "nama"       VARCHAR(120) NOT NULL,
    "keterangan" TEXT,
    "is_aktif"   BOOLEAN      NOT NULL DEFAULT true,
    "created_at" TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 4. Prasyarat Berkas AM
CREATE TABLE IF NOT EXISTS "prasyarat_berkas_am" (
    "id"              SERIAL    NOT NULL,
    "id_periode"      INTEGER   REFERENCES "periode"("id") ON DELETE CASCADE,
    "id_jenis_berkas" INTEGER   NOT NULL REFERENCES "jenis_berkas_am"("id") ON DELETE CASCADE,
    "wajib"           BOOLEAN   NOT NULL DEFAULT true,
    "keterangan"      TEXT,
    "created_at"      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id"),
    UNIQUE ("id_periode", "id_jenis_berkas")
);

-- 7. Kuota Prodi AM pada sekolah penempatan
CREATE TABLE IF NOT EXISTS "kuota_prodi_am" (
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

-- 8. Monev AM
CREATE TABLE IF NOT EXISTS "monev_am" (
    "id"                 SERIAL       NOT NULL,
    "id_periode"         INTEGER      NOT NULL REFERENCES "periode"("id") ON DELETE CASCADE,
    "id_peserta_program" INTEGER      NOT NULL REFERENCES "peserta_program"("id") ON DELETE CASCADE,
    "id_dosen"           INTEGER      NOT NULL REFERENCES "dosen"("id") ON DELETE CASCADE,
    "tanggal_monev"      DATE         NOT NULL,
    "catatan"            TEXT,
    "skor"               DECIMAL(5,2),
    "status"             VARCHAR(30)  NOT NULL DEFAULT 'terjadwal',
    "created_at"         TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"         TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 9. Vicon AM
CREATE TABLE IF NOT EXISTS "vicon_am" (
    "id"             SERIAL       NOT NULL,
    "id_periode"     INTEGER      REFERENCES "periode"("id") ON DELETE SET NULL,
    "nama"           VARCHAR(200) NOT NULL,
    "tanggal_jadwal" VARCHAR(100) NOT NULL,
    "link_vicon"     TEXT         NOT NULL,
    "link_recording" TEXT,
    "created_by"     INTEGER      REFERENCES "users"("id") ON DELETE SET NULL,
    "created_at"     TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"     TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 10. Ruang Kolaboratif AM (Percakapan, Pesan, & Lampiran)
CREATE TABLE IF NOT EXISTS "ruang_kolaboratif_am" (
    "id"                 SERIAL       NOT NULL,
    "id_peserta_program" INTEGER      REFERENCES "peserta_program"("id") ON DELETE CASCADE,
    "judul"              VARCHAR(150) NOT NULL,
    "created_by"         INTEGER      NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "created_at"         TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

CREATE TABLE IF NOT EXISTS "pesan_kolaboratif_am" (
    "id"            SERIAL       NOT NULL,
    "id_ruang"      INTEGER      NOT NULL REFERENCES "ruang_kolaboratif_am"("id") ON DELETE CASCADE,
    "id_pengirim"   INTEGER      NOT NULL REFERENCES "users"("id") ON DELETE CASCADE,
    "isi_pesan"     TEXT         NOT NULL DEFAULT '',
    "lampiran_url"  VARCHAR(255),
    "lampiran_nama" VARCHAR(255),
    "created_at"    TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

-- 11. Dokumen Instrumen AM per Periode
CREATE TABLE IF NOT EXISTS "dokumen_instrumen_am" (
    "id"          SERIAL       NOT NULL,
    "id_periode"  INTEGER      REFERENCES "periode"("id") ON DELETE SET NULL,
    "nama"        VARCHAR(200) NOT NULL,
    "deskripsi"   TEXT,
    "tipe"        VARCHAR(20)  NOT NULL DEFAULT 'PDF',
    "status"      VARCHAR(30)  NOT NULL DEFAULT 'Tersedia',
    "file_url"    VARCHAR(255),
    "file_nama"   VARCHAR(255),
    "uploaded_by" INTEGER      REFERENCES "users"("id") ON DELETE SET NULL,
    "created_at"  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"  TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

CREATE INDEX IF NOT EXISTS "idx_kuota_prodi_am"    ON "kuota_prodi_am" ("id_periode", "id_tempat_program");
CREATE INDEX IF NOT EXISTS "idx_monev_am_peserta"  ON "monev_am" ("id_peserta_program");
CREATE INDEX IF NOT EXISTS "idx_pesan_kolab_ruang" ON "pesan_kolaboratif_am" ("id_ruang");
CREATE INDEX IF NOT EXISTS "idx_dok_instrumen_am"  ON "dokumen_instrumen_am" ("id_periode");
