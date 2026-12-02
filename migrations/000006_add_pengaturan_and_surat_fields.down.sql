DROP INDEX IF EXISTS "idx_spd_jenis_surat";
ALTER TABLE "surat_perjalanan_dinas"
    DROP COLUMN IF EXISTS "jenis_surat",
    DROP COLUMN IF EXISTS "nomor_surat",
    DROP COLUMN IF EXISTS "tahun_semester",
    DROP COLUMN IF EXISTS "uraian",
    DROP COLUMN IF EXISTS "tanggal_surat";

DROP TABLE IF EXISTS "pengaturan_sistem";
