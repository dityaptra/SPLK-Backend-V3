-- Tambah kolom opsional komponen pada instrumen_penilaian untuk pengelompokan rumus AM & KKN
ALTER TABLE "instrumen_penilaian"
    ADD COLUMN IF NOT EXISTS "komponen" VARCHAR(50);

COMMENT ON COLUMN "instrumen_penilaian"."komponen" IS 'Opsional: komponen penilaian (AM: observasi_orientasi | mengajar_non_mengajar | pips; KKN: sikap | laporan_individu | ujian_kelompok)';
COMMENT ON COLUMN "instrumen_penilaian"."role_penilai" IS 'dosen_pembimbing | dosen_penguji | pembimbing_lapangan | teman_sejawat';
