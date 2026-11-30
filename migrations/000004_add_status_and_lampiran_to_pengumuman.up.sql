ALTER TABLE "pengumuman"
    ADD COLUMN IF NOT EXISTS "status" VARCHAR(20) NOT NULL DEFAULT 'publish',
    ADD COLUMN IF NOT EXISTS "lampiran_url" VARCHAR(255),
    ADD COLUMN IF NOT EXISTS "lampiran_nama" VARCHAR(255);

CREATE INDEX IF NOT EXISTS "idx_pengumuman_status" ON "pengumuman" ("status");
