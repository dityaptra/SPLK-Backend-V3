DROP INDEX IF EXISTS "idx_pengumuman_status";
ALTER TABLE "pengumuman"
    DROP COLUMN IF EXISTS "status",
    DROP COLUMN IF EXISTS "lampiran_url",
    DROP COLUMN IF EXISTS "lampiran_nama";
