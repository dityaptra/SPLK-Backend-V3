# Penjelasan Lengkap Proyek SPLK Backend (Dari Nol Hingga Mahir)

Dokumen ini ditulis secara khusus dengan bahasa yang runtut, komunikatif, dan mudah dipahami untuk membantu Anda memahami **apa**, **mengapa**, dan **bagaimana** sistem backend **SPLK (Sistem Pembelajaran Luar Kampus)** ini bekerja secara menyeluruh.

---

## Daftar Isi
1. [Apa itu SPLK? (Gambaran Besar)](#1-apa-itu-splk-gambaran-besar)
2. [Aktor di Dunia Nyata vs di Dalam Sistem](#2-aktor-di-dunia-nyata-vs-di-dalam-sistem)
3. [Alur Perjalanan Mahasiswa dari Awal Sampai Lulus (Lifecycle)](#3-alur-perjalanan-mahasiswa-dari-awal-sampai-lulus-lifecycle)
4. [Perbedaan 3 Program: Magang, AM, dan KKN](#4-perbedaan-3-program-magang-am-dan-kkn)
5. [Bagaimana Kodingan Backend Disusun? (Arsitektur Go)](#5-bagaimana-kodingan-backend-disusun-arsitektur-go)
6. [Bagaimana Data Disimpan di Database?](#6-bagaimana-data-disimpan-di-database)
7. [Fitur-Fitur Pendukung (SPD & Pengumuman)](#7-fitur-fitur-pendukung-spd--pengumuman)
8. [FAQ: Hal-Hal yang Sering Membingungkan](#8-faq-hal-hal-yang-sering-membingungkan)

---

## 1. Apa itu SPLK? (Gambaran Besar)

### Masalah Nyata di Kampus:
Di kampus Undiksha, mahasiswa wajib melaksanakan kegiatan pembelajaran di luar kampus, seperti:
1. **Magang Industri (MBKM)** di perusahaan startup/BUMN/swasta.
2. **Asistensi Mengajar (AM)** mengajar langsung di sekolah-sekolah (SD/SMP/SMA).
3. **Kuliah Kerja Nyata (KKN)** mengabdi di desa-desa bersama kelompok.

Sebelum adanya SPLK, ketiga program ini sering kali dikelola secara terpisah, manual, atau dengan spreadsheet yang rawan tercecer. 

### Solusi SPLK Backend:
**SPLK Backend** adalah "otak" (*server & database*) yang menyatukan ketiga program tersebut ke dalam satu pintu sistem terintegrasi. Backend ini bertugas:
* Membuka dan menutup jadwal pendaftaran.
* Menerima pendaftaran mahasiswa dan memverifikasi berkasnya secara otomatis.
* Menampung laporan kegiatan harian (**Jurnal Harian**) mahasiswa.
* Menampung catatan dosen pembimbing (**Logbook Bimbingan**).
* Mengelola penilaian multi-penilai dan **menghitung nilai akhir + grade kelulusan secara otomatis**.

---

## 2. Aktor di Dunia Nyata vs di Dalam Sistem

Agar tidak bingung, mari kita lihat peran setiap orang di dunia nyata dan bagaimana sistem mengenali mereka:

```mermaid
graph TD
    User["Pengguna (Tabel users)"] --> Admin["1. Admin (Superuser Pengelola)"]
    User --> Pegawai["2. Pegawai (Koordinator Kejur / PIC Prodi)"]
    User --> Mahasiswa["3. Mahasiswa (Peserta Kegiatan)"]
    User --> Dosen["4. Dosen (Bisa jadi Pembimbing / Penguji)"]
    User --> Lapangan["5. Pembimbing Lapangan (Mentor / Guru Pamong / Kades)"]
```

### 1. `admin` (Administrator Sistem)
* **Siapa mereka?** Staf IT / UPA TIK pengelola sistem.
* **Tugasnya:** Menyiapkan master data (Fakultas, Prodi), membuat periode baru, mengaktifkan pendaftaran, membuat akun, dan menyusun rubrik instrumen penilaian.

### 2. `pegawai` (Pegawai / Kejur / PIC)
* **Siapa mereka?** Dosen atau staf pengelola jurusan (Ketua Jurusan / Koordinator MBKM prodi).
* **Tugasnya:** Menentukan siapa Dosen Pembimbing untuk mahasiswa magang, memantau berkas pendaftaran mahasiswa dari jurusannya, dan mengurus administrasi Surat Perjalanan Dinas (SPD).

### 3. `mahasiswa` (Mahasiswa Peserta)
* **Siapa mereka?** Mahasiswa yang ingin ikut Magang, AM, atau KKN.
* **Tugasnya:** Mendaftar program, menginput tempat magang mandiri, mengunggah berkas syarat (MoU, Surat Ijin Ortu, Proker), mengisi jurnal kegiatan setiap hari, dan melihat nilai akhir.

### 4. `dosen` (Dosen Pembimbing & Dosen Penguji)
* **Siapa mereka?** Dosen pengajar di kampus.
* **Tugasnya di sistem:**
  * **Bila ditugaskan sebagai Pembimbing:** Membimbing mahasiswa, mengisi **Logbook Bimbingan**, dan memberi **Nilai Pembimbing** (pada magang berbobot 60%).
  * **Bila ditugaskan sebagai Penguji:** Menilai ujian laporan/seminar, dan khusus Magang melakukan **Verifikasi Kelulusan** (klik tombol Lulus / Tidak Lulus + catatan).
* *Catatan Penting:* Di sistem, "Pembimbing" dan "Penguji" **bukan role terpisah**, melainkan hubungan penugasan (*relasi*). Seorang dosen bisa membimbing mahasiswa A, sekaligus menguji mahasiswa B.

### 5. `pembimbing_lapangan` (Mitra Lapangan)
* **Siapa mereka?** Orang luar kampus yang mendampingi mahasiswa di lokasi:
  * Di Magang: **Mentor Industri / Supervisor Kantor**.
  * Di AM: **Guru Pamong** di sekolah.
  * Di KKN: **Kepala Desa** di lokasi pengabdian.
* **Tugasnya:** Menilai kinerja langsung mahasiswa di lapangan (pada magang berbobot 40%).

---

## 3. Alur Perjalanan Mahasiswa dari Awal Sampai Lulus (Lifecycle)

Siklus hidup mahasiswa di SPLK dibagi menjadi **5 Tahap Berurutan**:

```mermaid
flowchart TD
    A["1. Periode Dibuka oleh Admin (status: aktif)"] --> B["2. Mahasiswa Mendaftar (status: diajukan)"]
    B --> C["3. Penempatan & Upload Berkas (MoU, Ijin Ortu, Proker)"]
    C --> D{"Mesin Kesiapan Sistem: Apakah Tempat + Dosen + Dokumen Lengkap?"}
    D -- "Ya (Otomatis)" --> E["4. Pelaksanaan Kegiatan (status: berjalan)<br>- Mahasiswa isi Jurnal Harian<br>- Dosen isi Logbook Bimbingan"]
    D -- "Belum" --> C
    E --> F["5. Admin Selesaikan Periode (status: selesai)"]
    F --> G["6. Fase Penilaian & Verifikasi Kelulusan<br>- Pembimbing, Penguji & Lapangan menilai"]
    G --> H["7. Sistem Otomatis Menghitung Nilai Akhir & Grade (A/B/C/D/E)"]
```

### Tahap 1: Pembukaan Periode
Admin membuat periode semester baru (misal: "Magang MBKM Ganjil 2026/2027") dengan status awal `draft`. Setelah jadwal pendaftaran siap, Admin mengklik **Aktifkan Periode** (`status: aktif`). Pendaftaran resmi dibuka.

### Tahap 2: Mahasiswa Mendaftar
Mahasiswa login ke sistem dan memilih periode aktif. Begitu mendaftar, status pendaftaran mahasiswa tercatat sebagai **`diajukan`**.

### Tahap 3: Pemenuhan Syarat Penempatan & Dokumen
Di tahap ini, data dilengkapi sesuai jenis program:
* Pada **Magang**: Mahasiswa mendaftarkan tempat magang & mentornya (atau memilih dari mitra yang ada), mengunggah berkas **MoU** dan **Surat Ijin Orang Tua**, lalu Pegawai/Admin menetapkan Dosen Pembimbing.
* Pada **AM**: Admin memetakan sekolah & guru pamong, menetapkan dosen, dan mahasiswa mengunggah dokumen Program Kerja (Proker).
* Pada **KKN**: Admin memasukkan mahasiswa ke kelompok desa, menetapkan ketua & dosen, dan mahasiswa mengunggah Proker Kelompok.

### Tahap 4: Transisi Otomatis ke Status `berjalan` (*Readiness Machine*)
Ini adalah salah satu fitur paling cerdas di SPLK. **Tidak ada tombol "Approve Pendaftaran" manual oleh admin**.
Sistem memiliki mesin otomatis (*readiness state machine*): setiap kali ada dokumen baru diunggah atau dosen ditetapkan, sistem mengecek:
> *"Apakah tempat sudah ada? Apakah pembimbing lapangan ada? Apakah dosen pembimbing ada? Apakah dokumen wajib sudah diunggah?"*

Jika semua syarat terpenuhi, sistem **secara otomatis langsung mengubah status mahasiswa dari `diajukan` menjadi `berjalan`**.

### Tahap 5: Pelaksanaan Kegiatan
Selama statusnya `berjalan`:
* Mahasiswa wajib mengisi **Jurnal Harian** (aktivitas apa yang dikerjakan hari ini, kendala, dan rencana esok hari). Tanggal tidak boleh mendahului hari ini (*future date*).
* Dosen Pembimbing memantau dan mengisi **Logbook Bimbingan** berkala.

### Tahap 6: Penutupan Periode & Penilaian
1. Masa kegiatan selesai. Admin menyelesaikan periode program (`status: selesai`). Semua mahasiswa yang berstatus `berjalan` otomatis menjadi `selesai`.
2. Para penilai membuka form penilaian:
   * **Dosen Pembimbing** memberi nilai aspek bimbingan (atau laporan individu pada KKN).
   * **Pembimbing Lapangan (Mentor/Guru Pamong/Kepala Sekolah/Kepala Desa)** memberi nilai aspek kinerja lapangan.
   * **Teman Sejawat KKN** (sesama anggota kelompok KKN) memberi nilai aspek sikap untuk rekan satu kelompoknya.
   * **Dosen Penguji** memberi nilai ujian/seminar akhir, dan khusus Magang menentukan verifikasi status kelulusan (**`Lulus`** / **`Tidak Lulus`**).
3. Begitu seluruh nilai masuk, sistem otomatis menghitung **Nilai Akhir (0–100)** dan menentukan **Grade Huruf (A, B, C, D, E)**. Mahasiswa dapat melihat rekap nilainya di akun mereka.

---

## 4. Perbedaan 3 Program: Magang, AM, dan KKN

Tabel perbandingan ini memudahkan Anda memahami perbedaan aturan bisnis ketiganya:

| Fitur / Aturan | Magang MBKM | Asistensi Mengajar (AM) | KKN |
|---|---|---|---|
| **Lokasi Kegiatan** | Perusahaan / Industri / BUMN | Sekolah (SD / SMP / SMA) | Desa Pengabdian |
| **Siapa Pembimbing Lapangannya?** | Mentor Industri | Guru Pamong & Kepala Sekolah | Kepala Desa |
| **Input Tempat Baru?** | **Bisa oleh Mahasiswa** (Magang Mandiri via `POST /tempat-program`) | Hanya oleh Admin | Hanya oleh Admin |
| **Dokumen Wajib Kesiapan** | **MoU** + **Surat Ijin Orang Tua** | **Program Kerja (Proker)** | **Proker Kelompok** |
| **Sifat Kepesertaan** | Individu | Individu (ditempatkan ke sekolah) | **Berkelompok** (Ketua & Anggota) |
| **Aturan Pembimbing vs Penguji** | **Boleh Merangkap** (1 Dosen bisa jadi Pembimbing sekaligus Penguji) | **Wajib Beda Dosen** (Aturan BR-07) | **Wajib Beda Dosen** (Aturan BR-07) |
| **Formula Nilai Akhir** | **60% Pembimbing + 40% Mentor** | **(Observasi & Orientasi + Mengajar & Non-Mengajar + PIPS) / 3** | **(Sikap [Teman Sejawat & Kades] × 1 + Laporan Individu × 2 + Ujian Kelompok × 4) / 7** |
| **Verifikasi Kelulusan Penguji** | **Ada form khusus** (`Lulus` / `Tidak Lulus` + Catatan) | Melalui nilai ujian | Melalui nilai ujian |

---

## 5. Bagaimana Kodingan Backend Disusun? (Arsitektur Go)

Backend SPLK dibangun menggunakan bahasa pemrograman **Go (Golang)** dengan framework HTTP **Gin**. Kodingannya menggunakan pola **Clean Architecture / Layered Architecture**.

### Struktur Folder `internal/`:
Di dalam folder `internal/`, setiap modul (seperti `auth`, `periode`, `pendaftaran`, `jurnal`, dll) memiliki struktur file yang seragam dan konsisten:

```text
internal/pendaftaran/
├── routes.go      --> (1) Pintu Jalan: Menentukan alamat URL (misal: POST /pendaftaran)
├── handler.go     --> (2) Pelayan Restoran: Menerima request JSON dari user, validasi format, kirim response
├── service.go     --> (3) Koki / Dapur: Otak logika bisnis (cek syarat kesiapan, validasi aturan)
├── repository.go  --> (4) Gudang Bahan: Eksekusi SQL query langsung ke database PostgreSQL
├── model.go       --> Struktur tabel database asli (struct Go)
└── dto.go         --> Struktur data input/output JSON (Data Transfer Object)
```

### Mengapa struktur ini dibuat?
* **Sangat Rapi & Terisolasi (*Separation of Concerns*):** Jika ingin mengubah aturan bisnis, Anda cukup mengedit `service.go`. Jika ingin mengubah query database, cukup buka `repository.go`.
* **Aman & Mudah Dites:** Setiap modul memiliki file `service_test.go` sehingga seluruh aturan dapat diuji secara otomatis dalam hitungan detik.

---

## 6. Bagaimana Data Disimpan di Database?

Pusat dari seluruh data SPLK berada pada tabel **`peserta_program`**. Semua tabel lain berputar mengelilingi tabel ini:

```mermaid
erDiagram
    users ||--o{ user_roles : "memiliki role"
    periode ||--o{ peserta_program : "menaungi pendaftaran"
    users ||--o{ peserta_program : "mahasiswa mendaftar"
    tempat_program ||--o{ peserta_program : "lokasi penempatan"
    
    peserta_program ||--o{ dokumen : "unggah MoU / Ijin Ortu / Proker"
    peserta_program ||--o{ jurnal_harian : "mahasiswa isi harian"
    peserta_program ||--o{ logbook_bimbingan : "dosen isi bimbingan"
    peserta_program ||--o{ penilaian : "nilai dari para penilai"
    peserta_program ||--o| kelulusan_penguji : "status lulus / tidak lulus magang"
```

1. **`users` & `roles`:** Menyimpan username, email, password hash (bcrypt), dan peranan user.
2. **`periode`:** Menyimpan tanggal mulai, selesai, dan jenis program semester tersebut.
3. **`peserta_program`:** Tabel paling penting! Menyimpan pendaftaran mahasiswa, status (`diajukan`, `berjalan`, `selesai`, `ditolak`), ID dosen pembimbing, ID penguji, dan nilai akhir.
4. **`dokumen`:** Menyimpan file fisik (MoU, Surat Ijin Ortu, Proker) yang tersimpan aman di folder lokal server `./uploads`.
5. **`jurnal_harian` & `logbook_bimbingan`:** Menyimpan rekam jejak pelaksanaan selama masa aktif.
6. **`penilaian` & `kelulusan_penguji`:** Menyimpan skor angka tiap instrumen dan keputusan kelulusan penguji.

---

## 7. Fitur-Fitur Pendukung (SPD & Pengumuman)

Selain alur inti pendaftaran dan penilaian, backend SPLK dilengkapi 2 modul operasional kampus:

1. **Modul Pengumuman (`/pengumuman` & `/admin/pengumuman`):**
   * Admin dan Pegawai dapat menerbitkan pengumuman resmi kampus.
   * Pengumuman bisa ditujukan spesifik ke peran tertentu (misal: hanya untuk mahasiswa, atau hanya untuk dosen) maupun untuk umum (*publik*).
   * Mendukung lampiran berkas dokumen dan pencarian kata kunci.

2. **Modul Surat Perjalanan Dinas / SPD (`/spd`):**
   * Mengakomodasi kebutuhan dinas dosen pembimbing/penguji yang melakukan supervisi atau monitoring langsung ke mitra perusahaan, sekolah, atau desa penempatan.
   * Menyimpan data nomor surat, kota asal, kota tujuan, tanggal dinas, keperluan, beban anggaran DIPA, serta upload berkas fisik surat tugas.

---

## 8. FAQ: Hal-Hal yang Sering Membingungkan

### Q1: Mengapa Dosen Pembimbing dan Dosen Penguji bukan role yang berbeda?
> **Jawaban:** Karena di dunia nyata, seorang dosen bernama "Dr. Made" bisa menjadi **Dosen Pembimbing** untuk mahasiswa Magang bernama Putu, tetapi di saat yang sama menjadi **Dosen Penguji** untuk mahasiswa Asistensi Mengajar bernama Wayan. Jadi, "pembimbing" dan "penguji" adalah **relasi penugasan**, sedangkan rolenya tetap satu: `dosen`.

### Q2: Bagaimana sistem mencegah mahasiswa mengintip nilai atau jurnal mahasiswa lain?
> **Jawaban:** Sistem menggunakan mekanisme **ABAC** (*Attribute-Based Access Control*) pada file `internal/pendaftaran/access.go`. Setiap kali ada request data pendaftaran, sistem memeriksa: jika yang login adalah mahasiswa, sistem memastikan `id_mahasiswa`-nya cocok. Jika tidak cocok, sistem mengembalikan error **`404 Not Found`** sehingga mahasiswa lain bahkan tidak tahu data itu ada.

### Q3: Kenapa pendaftaran magang mandiri bisa diinput mahasiswa langsung?
> **Jawaban:** Banyak mahasiswa magang MBKM mencari tempat magang sendiri (*magang mandiri*) ke startup atau perusahaan baru yang belum terdaftar di database kampus. Oleh karena itu, backend mengizinkan mahasiswa mendaftarkan tempat magang baru beserta data mentor lapangannya melalui `POST /tempat-program`.

### Q4: Kapan nilai akhir dihitung oleh sistem?
> **Jawaban:** Nilai akhir dihitung secara otomatis menggunakan transaksi database aman (`SELECT ... FOR UPDATE`) tepat saat **seluruh instrumen penilai sah telah menginputkan nilainya**. Begitu nilai lengkap, sistem langsung mengalikan dengan bobotnya (misal 60% pembimbing + 40% mentor pada magang) dan langsung mengonversi ke grade huruf A/B/C/D/E.

---

## Ringkasan 1 Kalimat
> **SPLK Backend adalah sistem otomasi akademik yang memandu mahasiswa dari saat mendaftar program luar kampus (Magang, AM, KKN), memeriksa kelengkapan berkas secara otomatis, menampung jurnal dan logbook selama di lapangan, hingga mengkalkulasi nilai akhir dan kelulusan secara terpadu.**
