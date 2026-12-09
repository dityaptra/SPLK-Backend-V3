# Panduan Role & Hak Akses Pengguna (SPLK Backend)

Dokumen ini menjelaskan secara komprehensif seluruh peranan (*role*), kewenangan (*permissions*), batasan (*restrictions*), serta matriks hak akses pada **Sistem Pembelajaran Luar Kampus (SPLK)** Universitas Pendidikan Ganesha (Undiksha).

---

## 1. Konsep Dasar Otorisasi SPLK

Sistem SPLK menerapkan arsitektur otorisasi berlapis untuk menjamin keamanan dan integritas data kegiatan akademik:

1. **Role-Based Access Control (RBAC):**
   * Pengguna dikelompokkan ke dalam peran sistem (`admin`, `pegawai`, `mahasiswa`, `dosen`, `pembimbing_lapangan`).
   * Sistem mendukung **multi-role** melalui tabel `user_roles` (misalnya seorang pengguna dapat berstatus sebagai `pegawai` sekaligus `dosen`).
   * Setiap endpoint diverifikasi menggunakan middleware otorisasi:
     * `middleware.RequireRoles("admin")`
     * `middleware.RequireRoles("admin", "pegawai")`
     * `middleware.RequireRoles("dosen")`
     * dsb.

2. **Attribute & Relation-Based Access Control (ABAC):**
   * Diatur melalui `AccessService` (`internal/pendaftaran/access.go`).
   * Pengecekan tidak hanya melihat role, melainkan hubungan kepemilikan data nyata:
     * Apakah mahasiswa tersebut adalah **pemilik sah** dari berkas pendaftaran?
     * Apakah dosen tersebut memang **dosen pembimbing atau dosen penguji yang ditugaskan** untuk mahasiswa bersangkutan?
     * Apakah mentor/guru pamong/kades tersebut terhubung ke **tempat penempatan** mahasiswa terkait?
   * Jika pengguna tidak memiliki relasi yang sah terhadap data pendaftaran, sistem mengembalikan kode **`404 Not Found`** (bukan 403) untuk mencegah *information leakage* / pengintaian data peserta lain.

---

## 2. Penjelasan Rinci Setiap Role

---

### A. Role `admin` (Administrator Sistem)

Administrator adalah penanggung jawab operasional sistem dengan wewenang tertinggi (*Superuser*).

#### Wewenang & Hak Akses:
1. **Master Data Akademik Kampus:**
   * Menambah, memperbarui, dan menghapus data Fakultas (`/admin/fakultas`).
   * Menambah, memperbarui, dan menghapus data Jurusan (`/admin/jurusan`).
   * Menambah, memperbarui, dan menghapus data Program Studi (`/admin/program-studi`).
2. **Master Tempat Program (Mitra/Sekolah/Desa):**
   * Menambah dan mengelola master Tempat Program untuk ketiga cabang MBKM (`POST /admin/tempat-program`).
   * Menambahkan kontak pembimbing lapangan ke tempat program.
3. **Manajemen Akun Pengguna:**
   * Mendaftarkan akun baru untuk seluruh role (`POST /admin/users`).
   * Mengatur profil awal pengguna (NIM, NIP, NIDN, Program Studi, Instansi, Jabatan).
   * Mengaktifkan atau menonaktifkan (*suspend*) akun pengguna.
4. **Manajemen Periode Kegiatan:**
   * Membuat draf periode program baru (`POST /admin/periode`).
   * Mengubah jadwal tanggal buka/tutup pendaftaran dan pelaksanaan (`PUT /admin/periode/:id`).
   * Mengaktifkan periode agar mahasiswa dapat mulai mendaftar (`POST /admin/periode/:id/aktifkan`).
   * Menyelesaikan periode secara resmi (`POST /admin/periode/:id/selesaikan`), yang otomatis memfinalisasi status peserta pendaftaran.
5. **Penempatan & Penugasan Peserta:**
   * Memetakan penempatan sekolah dan guru pamong pada program Asistensi Mengajar (`PUT /admin/pendaftaran/:id/penempatan`).
   * Membentuk kelompok KKN, menetapkan ketua kelompok, serta menambahkan anggota (`/admin/kkn/kelompok`).
   * Menetapkan Dosen Penguji bagi mahasiswa (`PUT /admin/pendaftaran/:id/dosen-penguji`).
6. **Konfigurasi Penilaian:**
   * Menentukan instrumen penilaian, aspek rubrik, butir kriteria, dan persentase bobot nilai akhir.
7. **Modul Operasional:**
   * Menerbitkan dan mengelola Surat Perjalanan Dinas (SPD/SPPD) bagi dosen dan mahasiswa.
   * Mempublikasikan Pengumuman terarah atau pengumuman publik.

#### Batasan:
* Admin tidak bertindak sebagai penilai teknis kinerja mahasiswa di lapangan (nilai harus diisi oleh Dosen/Mitra resmi).

---

### B. Role `pegawai` (Kejur / PIC / Koordinator Program)

Pegawai merepresentasikan Koordinator Program Studi, Pengelola Jurusan, atau Person-in-Charge (PIC) program MBKM di tingkat operasional jurusan.

#### Wewenang & Hak Akses:
1. **Penetapan Dosen Pembimbing:**
   * Menugaskan Dosen Pembimbing untuk mahasiswa peserta program (termasuk penugasan lintas jurusan pada Magang MBKM) melalui endpoint `PUT /pendaftaran/:id/dosen-pembimbing`.
2. **Monitoring Kesiapan Berkas:**
   * Memantau daftar seluruh pendaftaran mahasiswa.
   * Meninjau kelengkapan berkas pendaftaran (MoU, surat ijin orang tua, dokumen proposal proker) sebelum mahasiswa diterjunkan ke lapangan.
3. **Surat Perjalanan Dinas (SPD):**
   * Menerbitkan dan memproses pengajuan SPD/SPPD bagi dosen pembimbing yang melaksanakan monitoring lapangan ke instansi mitra / sekolah / desa.
4. **Pengumuman Program:**
   * Membuat dan mempublikasikan pengumuman terkait jadwal pembekalan, teknis pelaksanaan, dan penarikan mahasiswa.

#### Batasan:
* Tidak dapat mengubah struktur master akademik tingkat universitas (Fakultas / Jurusan).
* Tidak dapat membuka atau menutup periode program tanpa persetujuan Admin.

---

### C. Role `mahasiswa` (Peserta Program MBKM)

Mahasiswa adalah peserta yang melaksanakan kegiatan pembelajaran luar kampus (Magang, AM, atau KKN).

#### Wewenang & Hak Akses:
1. **Pendaftaran Program:**
   * Mendaftar ke periode kegiatan yang berstatus `aktif` (`POST /pendaftaran`).
2. **Pendaftaran Tempat Magang Mandiri *(Fitur Spesial)*:**
   * Menambahkan mitra magang mandiri baru beserta identitas calon mentor lapangannya secara mandiri (`POST /tempat-program` & `POST /tempat-program/:id/pembimbing-lapangan`), serta melihat daftar pembimbing lapangan (`GET /pembimbing-lapangan`).
   * Memilih tempat magang mandiri untuk pendaftaran pribadinya (`PUT /pendaftaran/:id/penempatan-magang`).
3. **Unggah Dokumen Wajib:**
   * Mengunggah dokumen persyaratan kesiapan:
     * **Magang MBKM:** Dokumen MoU dan Dokumen Surat Ijin Orang Tua.
     * **Asistensi Mengajar:** Dokumen Program Kerja (Proker) Mengajar.
     * **KKN:** Dokumen Program Kerja Kelompok Desa.
4. **Pelaksanaan Kegiatan (Jurnal Harian):**
   * Mengisi dan memperbarui **Jurnal Harian Kegiatan** selama status pendaftaran sudah beralih otomatis ke `berjalan` (`POST /jurnal`).
5. **Melihat Rekapitulasi Nilai & Kelulusan:**
   * Melihat rincian nilai akhir akumulasi, grade huruf kelulusan (A, B, C, D, E), serta catatan kelulusan penguji secara transparan (`GET /pendaftaran/:id/nilai`).
6. **Penilaian Teman Sejawat *(Khusus KKN)*:**
   * Memberikan penilaian aspek sikap terhadap rekan satu kelompok KKN (`GET /pendaftaran/:id/form-penilaian` dan `POST /pendaftaran/:id/penilaian`).
7. **Pengajuan Ulang Pendaftaran:**
   * Mengajukan ulang pendaftaran jika sebelumnya berstatus `ditolak`, selama masa periode pendaftaran masih aktif.

#### Batasan & Keamanan:
* **Hanya Data Pribadi:** Mahasiswa hanya diizinkan melihat dan mengelola data pendaftarannya sendiri (dan sesama anggota kelompok pada program KKN).
* **Restriksi Periode:** Mahasiswa dilarang melihat periode berstatus `draft`.
* **Restriksi Jurnal:** Mahasiswa dilarang mengisi jurnal pada tanggal masa depan (*future date*) atau saat status pendaftaran belum `berjalan`.

---

### D. Role `dosen` (Dosen Pembimbing & Dosen Penguji)

Dosen bertugas melakukan pembimbingan berkala dan evaluasi akademik capaian kompetensi mahasiswa. Satu akun dosen dapat mengemban dua peran kontekstual:

#### 1. Sebagai Dosen Pembimbing:
* Memantau daftar mahasiswa yang berada di bawah bimbingannya.
* Mengisi **Logbook Bimbingan Dosen** secara berkala (mencatat progres mingguan, kendala yang dihadapi mahasiswa, dan rekomendasi solusi) (`POST /logbook`).
* Memberikan **Penilaian Pembimbing**:
  * Pada **Magang MBKM:** Mengisi nilai akademik pembimbingan (berbobot **60%** dari total nilai akhir yang mencakup aspek Pembimbingan, Blog, Kelengkapan Dokumen, dan Ujian/Laporan Akhir).
  * Pada **AM:** Mengisi instrumen penilaian per komponen (`observasi_orientasi`, `mengajar_non_mengajar`, dan `pips`).
  * Pada **KKN:** Mengisi penilaian laporan individu (`komponen: laporan_individu`).

#### 2. Sebagai Dosen Penguji:
* Menguji laporan akhir atau seminar hasil kegiatan mahasiswa.
* Memberikan nilai penguji pada ujian akhir.
* **Khusus Program Magang MBKM (Verifikasi Kelulusan):**
  * Membuka form verifikasi kelulusan penguji (`GET /pendaftaran/:id/verifikasi-penguji`).
  * Menentukan status kelulusan mahasiswa melalui radio button: **`Lulus`** atau **`Tidak Lulus`**.
  * Memberikan catatan/evaluasi kelulusan (`POST /pendaftaran/:id/verifikasi-penguji`).

#### Aturan Perangkapan Dosen:
* **Pada Magang MBKM:** Dosen Pembimbing **diperbolehkan merangkap** sebagai Dosen Penguji untuk mahasiswa yang sama.
* **Pada Asistensi Mengajar & KKN:** Dosen Pembimbing **wajib berbeda** dengan Dosen Penguji (penegakan integritas aturan BR-07).

---

### E. Role `pembimbing_lapangan` (Mitra Lapangan Eksternal)

Aktor eksternal dari lokasi penempatan yang bertindak sebagai pembimbing praktis di lapangan:

#### 1. Mentor Industri / Perusahaan *(Magang MBKM)*:
* Membimbing mahasiswa selama jam kerja di kantor/perusahaan.
* Memberikan **Penilaian Mentor Lapangan** (berbobot **40%** dari nilai akhir) berdasarkan 14 butir kriteria evaluasi kinerja industri skala 1–4.

#### 2. Guru Pamong & Kepala Sekolah *(Asistensi Mengajar)*:
* Mendampingi dan mengawasi mahasiswa saat praktik mengajar di kelas/sekolah mitra (`guru_pamong` maupun `kepala_sekolah`).
* Memberikan nilai kinerja komponen AM (`observasi_orientasi`, `mengajar_non_mengajar`, dan `pips`) pada instrumen penilaian AM.

#### 3. Kepala Desa *(KKN)*:
* Memantau pelaksanaan program kerja mahasiswa di desa pengabdian.
* Memberikan penilaian komponen sikap (`sikap`) bersama penilaian teman sejawat kelompok KKN.

#### Batasan:
* Hanya dapat melihat data mahasiswa yang ditempatkan di perusahaannya/sekolahnya/desanya sendiri.
* Tidak memiliki akses ke modul internal kampus (master akademik, periode, logbook bimbingan dosen).

---

## 3. Matriks Hak Akses Modul Lengkap

Tabel berikut merangkum hak akses setiap role terhadap seluruh modul sistem:

| Modul / Fungsi Sistem | Admin | Pegawai | Mahasiswa | Dosen | Pembimbing Lapangan |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Kelola Master Fakultas / Jurusan / Prodi** | CRUD Penuh | ❌ | ❌ | ❌ | ❌ |
| **Kelola Master Tempat (Mitra/Sekolah/Desa)** | CRUD Penuh | ❌ | Tambah Magang Mandiri | ❌ | ❌ |
| **Kelola Akun Seluruh Pengguna (Users)** | CRUD Penuh | ❌ | ❌ | ❌ | ❌ |
| **Buat, Aktifkan, & Selesaikan Periode** | CRUD Penuh | ❌ | ❌ | ❌ | ❌ |
| **Mendaftar Program MBKM** | ❌ | ❌ | ✅ | ❌ | ❌ |
| **Unggah Dokumen (MoU / Ijin Ortu / Proker)** | ❌ | ❌ | ✅ | ❌ | ❌ |
| **Petakan Penempatan & Guru Pamong AM** | ✅ | ✅ | ❌ | ❌ | ❌ |
| **Kelola Kelompok KKN & Anggota** | ✅ | ✅ | ❌ | ❌ | ❌ |
| **Tetapkan Dosen Pembimbing** | ✅ | ✅ | ❌ | ❌ | ❌ |
| **Tetapkan Dosen Penguji** | ✅ | ❌ | ❌ | ❌ | ❌ |
| **Isi Jurnal Harian Mahasiswa** | ❌ | ❌ | ✅ (Pribadi) | ❌ | ❌ |
| **Isi Logbook Bimbingan Dosen** | ❌ | ❌ | ❌ | ✅ (Bimbingannya) | ❌ |
| **Input Nilai Kinerja Lapangan (Mentor/Pamong/Kades)**| ❌ | ❌ | ❌ | ❌ | ✅ (Mahasiswanya) |
| **Input Nilai Akademik Pembimbing** | ❌ | ❌ | ❌ | ✅ (Bimbingannya) | ❌ |
| **Input Nilai Ujian & Verifikasi Kelulusan Penguji** | ❌ | ❌ | ❌ | ✅ (Ujiannya) | ❌ |
| **Lihat Rekap Nilai Akhir & Grade Huruf** | ✅ | ✅ | ✅ (Pribadi) | ✅ (Bimbingannya) | ❌ |
| **Penerbitan Surat Perjalanan Dinas (SPD)** | CRUD Penuh | CRUD Penuh | Lihat milik sendiri | Lihat milik sendiri | ❌ |
| **Publikasi Pengumuman** | CRUD Penuh | CRUD Penuh | Baca pengumuman | Baca pengumuman | Baca pengumuman |

---

## 4. Kredensial Akun Standar untuk Pengujian

Untuk keperluan pengujian API di lingkungan pengembangan (*Development / Postman*), berikut daftar kredensial standar:

| Role | Username | Email | Password |
| :--- | :--- | :--- | :--- |
| **Admin** | `admin` | `admin@splk.undiksha.ac.id` | `AdminPass123!` |
| **Pegawai** | `pegawai1` | `pegawai1@splk.undiksha.ac.id` | `PegawaiPass123!` |
| **Dosen** | `dosen1` | `dosen1@splk.undiksha.ac.id` | `DosenPass123!` |
| **Mahasiswa** | `mahasiswa1` | `mahasiswa1@splk.undiksha.ac.id` | `MhsPass123!` |
| **Mentor Magang** | `mentor1` | `mentor1@inovasitek.co.id` | `MentorPass123!` |
| **Guru Pamong** | `guru_pamong1` | `guru_pamong1@sekolah.sch.id` | `GuruPass123!` |
| **Kepala Desa** | `kades1` | `kades1@desa.go.id` | `KadesPass123!` |

*(Endpoint login `POST /auth/login` mendukung login menggunakan **Email** maupun **Username**).*
