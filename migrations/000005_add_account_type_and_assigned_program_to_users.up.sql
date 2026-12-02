ALTER TABLE "users"
    ADD COLUMN IF NOT EXISTS "account_type" VARCHAR(30),
    ADD COLUMN IF NOT EXISTS "assigned_program" VARCHAR(20);

COMMENT ON COLUMN "users"."account_type" IS 'admin_utama | operator | pic (nullable untuk non-pengelola)';
COMMENT ON COLUMN "users"."assigned_program" IS 'magang | kkn | am (nullable untuk admin_utama atau non-pengelola)';

UPDATE "users" u
SET "account_type" = 'admin_utama'
WHERE u."account_type" IS NULL
  AND EXISTS (
      SELECT 1
      FROM "user_roles" ur
      JOIN "roles" r ON r."id" = ur."id_role"
      WHERE ur."id_user" = u."id" AND r."nama" = 'admin'
  );
