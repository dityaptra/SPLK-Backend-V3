-- Migrasi 000006: Pengaturan sistem (Magang) dan perluasan jenis surat pada SPD
CREATE TABLE IF NOT EXISTS "pengaturan_sistem" (
    "id"                 SERIAL       NOT NULL,
    "jenis_program"      VARCHAR(20)  NOT NULL UNIQUE,
    "username_email"     VARCHAR(150) NOT NULL DEFAULT '',
    "password_email"     VARCHAR(255) NOT NULL DEFAULT '',
    "isi_pesan_email"    TEXT         NOT NULL DEFAULT '',
    "batas_input_jurnal" VARCHAR(20)  NOT NULL DEFAULT 'Harian',
    "updated_by"         INTEGER      REFERENCES "users"("id"),
    "updated_at"         TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY ("id")
);

INSERT INTO "pengaturan_sistem" ("jenis_program", "username_email", "isi_pesan_email", "batas_input_jurnal")
VALUES (
    'magang',
    'noreply.magang@undiksha.ac.id',
    E'Yth. Bapak/Ibu {nama_supervisor},\n\nBerikut kami sampaikan informasi akun akses pembimbing lapangan untuk memonitor pelaksanaan kegiatan magang mahasiswa Universitas Pendidikan Ganesha di {nama_tempat_pkl}.\n\nDetail Akun Akses Portal:\nUsername : {username}\nPassword Sementara : {password}\n\nSilakan masuk ke Portal Sistem Pembelajaran Luar Kampus Undiksha dan segera lakukan pembaruan kata sandi saat pertama kali masuk demi menjaga keamanan akun Anda.\n\nTerima kasih atas kerja sama dan bimbingan yang Bapak/Ibu berikan kepada mahasiswa kami.\n\nHormat kami,\nPengelola Program Magang - UPA TIK Undiksha\nUniversitas Pendidikan Ganesha',
    'Harian'
)
ON CONFLICT ("jenis_program") DO NOTHING;

ALTER TABLE "surat_perjalanan_dinas"
    ADD COLUMN IF NOT EXISTS "jenis_surat"    VARCHAR(30)  NOT NULL DEFAULT 'spd',
    ADD COLUMN IF NOT EXISTS "nomor_surat"    VARCHAR(100),
    ADD COLUMN IF NOT EXISTS "tahun_semester" VARCHAR(30),
    ADD COLUMN IF NOT EXISTS "uraian"         TEXT,
    ADD COLUMN IF NOT EXISTS "tanggal_surat"  DATE;

COMMENT ON COLUMN "surat_perjalanan_dinas"."jenis_surat" IS 'spd | surat_pengantar | surat_penerimaan | surat_tugas | lainnya';

CREATE INDEX IF NOT EXISTS "idx_spd_jenis_surat" ON "surat_perjalanan_dinas" ("jenis_surat");
