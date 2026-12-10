-- Tabel piagam penghargaan / sertifikat pembimbingan Asistensi Mengajar (Guru Pamong & Kepala Sekolah)
CREATE TABLE IF NOT EXISTS "piagam_am" (
    "id"                     SERIAL       PRIMARY KEY,
    "id_pembimbing_lapangan" INTEGER      REFERENCES "pembimbing_lapangan"("id") ON DELETE SET NULL,
    "id_tempat_program"      INTEGER      REFERENCES "tempat_program"("id") ON DELETE SET NULL,
    "id_periode"             INTEGER      REFERENCES "periode"("id") ON DELETE SET NULL,
    "judul"                  VARCHAR(255) NOT NULL,
    "nomor_piagam"           VARCHAR(120) NOT NULL,
    "sekolah_mitra"          VARCHAR(150),
    "nama_periode"           VARCHAR(150),
    "tanggal_terbit"         DATE,
    "status"                 VARCHAR(30)  NOT NULL DEFAULT 'menunggu_terbit',
    "file_url"               TEXT,
    "file_nama"              VARCHAR(255),
    "uploaded_by"            INTEGER      REFERENCES "users"("id") ON DELETE SET NULL,
    "created_at"             TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updated_at"             TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS "idx_piagam_am_pl" ON "piagam_am" ("id_pembimbing_lapangan");
CREATE INDEX IF NOT EXISTS "idx_piagam_am_tempat" ON "piagam_am" ("id_tempat_program");
CREATE INDEX IF NOT EXISTS "idx_piagam_am_status" ON "piagam_am" ("status");
