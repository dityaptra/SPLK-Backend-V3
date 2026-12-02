DROP INDEX IF EXISTS "idx_kuota_prodi_kkn";
DROP INDEX IF EXISTS "idx_pemonev_kkn_dosen";
DROP INDEX IF EXISTS "idx_blog_kkn_kelompok";
DROP INDEX IF EXISTS "idx_desa_kecamatan";
DROP INDEX IF EXISTS "idx_kecamatan_kabupaten";

DROP TABLE IF EXISTS "kuota_prodi_kkn";
DROP TABLE IF EXISTS "running_text_kkn";
DROP TABLE IF EXISTS "pemonev_kkn";
DROP TABLE IF EXISTS "blog_kkn";

ALTER TABLE "tempat_program"
    DROP COLUMN IF EXISTS "id_desa";

DROP TABLE IF EXISTS "desa";
DROP TABLE IF EXISTS "kecamatan";
DROP TABLE IF EXISTS "kabupaten";
