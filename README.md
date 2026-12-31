# SI-PESONA Backend

REST API Go untuk SI-PESONA (modular monolith) dengan PostgreSQL.

## Arsitektur

- `cmd/api`: composition root dan HTTP server.
- `cmd/seed`: seeder data awal.
- `internal/platform`: konfigurasi, database, converter Gotenberg.
- `internal/handler`, `internal/service`, `internal/repository`, `internal/entity`, `internal/dto`: pemisahan HTTP, aturan bisnis, akses data, dan kontrak.
- `internal/utils/token`: JWT access token dan refresh token opaque.
- `internal/docgen` + `internal/dokumen`: generator DOCX langsung dari kode (tanpa template Word hardcoded) dan konversi PDF.
- `migrations`: migrasi PostgreSQL (`golang-migrate`).
- `uploads`: penyimpanan logo instansi.
- `api/openapi.yaml`: kontrak API.
- Backend tidak lagi menyajikan frontend; tidak ada embed SPA.

## Autentikasi

- `POST /api/v1/auth/login` mengembalikan `access_token`, `refresh_token`, `token_type`, `expires_in`, dan `user`.
- Access token JWT berumur pendek (default 15 menit).
- Refresh token opaque 256-bit disimpan sebagai hash SHA-256 di tabel `refresh_tokens`, berotasi tiap refresh, dan mendeteksi reuse.
- `POST /api/v1/auth/refresh` merotasi token.
- `POST /api/v1/auth/logout` mencabut refresh token.
- Ganti password mencabut seluruh sesi dan menaikkan `users.token_version`.
- Tidak ada cookie. Client mengirim `Authorization: Bearer <access_token>`.
- CORS memakai allowlist `CORS_ALLOWED_ORIGINS`, tanpa credentials, dan mengekspos `Content-Disposition`.

## Dokumen Word/PDF

- `GET /api/v1/cuti/{id}/cetak-surat?format=docx|pdf`
- `GET /api/v1/cuti/{id}/cetak-formulir?format=docx|pdf`

Dokumen Word dibangun langsung dari kode (`internal/docgen` + `internal/dokumen`) — tidak memakai file template `.docx`. PDF dibuat dari DOCX yang sama melalui Gotenberg internal.

Kop surat dinamis (teks + logo) dikelola melalui:

- `GET /api/v1/pengaturan/instansi`
- `PUT /api/v1/pengaturan/instansi`
- `POST /api/v1/pengaturan/instansi/logo`
- `DELETE /api/v1/pengaturan/instansi/logo`
- `GET /api/v1/pengaturan/instansi/logo` (publik untuk tampilan gambar)

Logo disimpan di `UPLOAD_DIR` (default `uploads`).


## Cuti per Jenis & Lampiran

- Registry aturan berversi per jenis cuti ada di `internal/utils/cuti/registry.go`.
- Field khusus tiap jenis cuti disimpan di `pengajuan_cuti.data_tambahan` (JSONB).
- Durasi dihitung server-side berdasarkan `satuan_durasi`:
  - `hari_kerja` (Cuti Tahunan, Alasan Penting): memotong Sabtu/Minggu dan master `hari_libur`.
  - `hari_kalender` (Cuti Sakit): selisih hari kalender inklusif.
  - `bulan` (Cuti Besar, Melahirkan) dan `tahun` (CLTN): selisih kalender inklusif untuk kuota, nilai tampilan dalam bulan/tahun.
- Endpoint:
  - `GET /api/v1/jenis-cuti/{id}/form-schema`
  - `POST /api/v1/cuti/preview-durasi`
  - `POST /api/v1/cuti` dan `PUT /api/v1/cuti/{id}` mendukung `multipart/form-data` (field `data` JSON + file `lampiran_<kategori>`).
  - `POST/GET /api/v1/cuti/{id}/lampiran`, `GET/DELETE /api/v1/cuti/{id}/lampiran/{lampiran_id}` (terproteksi).
- Lampiran PDF/JPG/PNG maksimal 5 MB disimpan di `UPLOAD_DIR/cuti/<pengajuan_id>/`.
- Master hari libur ada di tabel `hari_libur` (tanggal, nama, jenis, sumber, is_aktif).
- Raised default `MAX_REQUEST_BYTES` menjadi 32 MB untuk mendukung multipart.

## Penomoran Surat Cuti

- Migrasi `000031_pengajuan_cuti_nomor_surat_terpisah` memisahkan nomor surat menjadi kolom `kode_klasifikasi_surat`, `nomor_surat_keluar`, `nama_instansi` (snapshot kode instansi kapital), dan `tahun_surat`; kolom lama `nomor_urut_surat` di-backfill lalu dihapus.
- Nomor lengkap dibentuk otomatis oleh backend: `{kode_klasifikasi_surat}/{nomor_surat_keluar}/{NAMA_INSTANSI}/{tahun_surat}`.
- Untuk sementara `nomor_surat_keluar` diisi manual lewat API/form (boleh kosong dan tampil sebagai placeholder saat cetak); `kode_klasifikasi_surat` default dari Pengaturan Instansi dan `tahun_surat` default tahun `tanggal_surat`.
- `nama_instansi` diambil sebagai snapshot dari `pengaturan_instansi.kode_instansi_surat` saat pengajuan dibuat dan dipertahankan saat edit/cetak ulang; cetak surat memakai komponen snapshot tersebut, bukan pengaturan instansi terkini.
- Response cuti mengembalikan keempat komponen beserta `nomor_surat_lengkap`.
- **Catatan sementara (arsitektur):** penyimpanan komponen nomor surat di `pengajuan_cuti` ini adalah jembatan sementara. Nantinya seluruh surat keluar lintas modul akan memakai satu tabel pusat `surat_keluar`; `pengajuan_cuti` akan merujuk `surat_keluar_id`, dan komponen nomor dipindahkan/dijadikan snapshot di tabel pusat tersebut. Migrasi `000031` akan dikonsolidasikan saat modul Surat Keluar dibuat.

## Pengelolaan Hari Libur

- Master hari libur dikelola lewat UI **Master Data → Hari Libur** dan API:
  - `GET /api/v1/hari-libur`, `GET /api/v1/hari-libur/status` (semua user terautentikasi)
  - `POST /api/v1/hari-libur`, `PUT/DELETE /api/v1/hari-libur/{id}`, `PATCH /api/v1/hari-libur/{id}/aktif`
  - `POST /api/v1/hari-libur/sync`, `GET /api/v1/hari-libur/template`
  - `POST /api/v1/hari-libur/import` (Excel `.xlsx`) dan `POST /api/v1/hari-libur/import-ics` (`.ics`)
  - Mutasi, sync, template, dan import hanya untuk `admin`/`operator`.
- Sinkronisasi otomatis dari feed `.ics` atau JSON array `{tanggal, nama, jenis?}`:
  - `HOLIDAY_SYNC_URL` opsional dan hanya dibaca dari environment server. Mendukung placeholder `{year}` untuk isolasi per tahun; tanpa placeholder feed diambil sekali dan hanya tahun target yang diproses.
  - `HOLIDAY_SYNC_INTERVAL` default `720h`, `HOLIDAY_SYNC_TIMEOUT` default `15s`.
  - Bila URL kosong, sync berstatus `disabled` dan server tetap berjalan normal.
  - Sinkronisasi berjalan saat startup (bila tahun berjalan/depan belum punya libur aktif) dan berkala; single-flight, transaksional per tahun berhasil, dan fail-safe saat error/timeout/HTTP non-2xx/parse gagal/feed kosong.
  - Baris bersumber `manual` tidak pernah diubah sync. Edit/toggle manual menandai baris menjadi `manual`. Baris `sync` yang hilang dari feed dinonaktifkan hanya untuk tahun yang berhasil diproses.
  - Semua perhitungan durasi dan snapshot `pengajuan_cuti_libur` hanya memakai baris `is_aktif = true`; snapshot lama tidak berubah saat master diubah.
- Import Excel/ICS/feed dibatasi maksimal 5 MB. Tanggal duplikat dalam satu file ditangani deterministik (baris terakhir menang) dan dilaporkan pada ringkasan import.
- Preview durasi jenis `hari_kerja` mengembalikan `libur_belum_tersedia` dan `tahun_tanpa_libur`; UI menampilkan peringatan dan admin/operator mendapat tombol sync serta tautan ke halaman Hari Libur.

## Papan Pengumuman & Perpustakaan

- Modul informasi terpadu dengan kategori `pengumuman` dan `perpustakaan`:
  - `GET /api/v1/informasi` — search judul/deskripsi/catatan, filter kategori, pagination;
  - `GET /api/v1/informasi/{id}`;
  - `POST/PUT/DELETE /api/v1/informasi` — khusus `admin`/`operator`;
  - `POST /api/v1/informasi/{id}/lampiran` — multi-upload lampiran;
  - `GET /api/v1/informasi/{id}/lampiran/{lampiran_id}` — unduh atau pratinjau (`?preview=1`);
  - `DELETE /api/v1/informasi/{id}/lampiran/{lampiran_id}`.
- Semua user terautentikasi dapat membaca dan mengunduh; mutasi hanya `admin`/`operator`.
- Lampiran lokal di `UPLOAD_DIR/informasi/<id>/`: PDF, DOCX, XLSX, PPTX, JPG, PNG; maks 10 MB/file, 10 file/unggahan, 20 file/dokumen.
- Validasi magic bytes termasuk struktur ZIP dokumen Office.
- Soft delete dokumen (`deleted_at`/`deleted_by`), hapus lampiran membersihkan file di disk.
- Migrasi: `000028_informasi`.

## Surat Perintah Tugas (SPT)

- Migrasi `000029_surat_tugas`: tabel `surat_tugas`, `surat_tugas_peserta`, serta field default SPT di `pengaturan_instansi` (`kode_klasifikasi_spt`, `spt_nomor_awal`, `spt_ditetapkan_di`, `spt_penandatangan_label`, `spt_penandatangan_nama`, `spt_penandatangan_pangkat`, `spt_penandatangan_nip`).
- Migrasi `000030_surat_tugas_klasifikasi_pengaju`: snapshot `kode_klasifikasi_spt`, relasi & snapshot NIP pengaju/penanggung jawab pegawai.
- Migrasi `000032_surat_tugas_untuk_items`: uraian `Untuk` mendukung banyak poin (`untuk_items` JSONB array, maks 50 poin); field legacy `untuk` tetap diisi ringkasan dan didukung sebagai fallback payload lama. Dokumen mencetak multi-poin bernomor `1.`, `2.`, `3.`, dst.
- Endpoint:
  - `GET /api/v1/surat-tugas` — filter tahun/pencarian nomor, perihal, tujuan, peserta, pengaju + pagination; role `pegawai` hanya mendapat SPT yang mencantumkan dirinya.
  - `GET /api/v1/surat-tugas/next-nomor?tanggal=YYYY-MM-DD` — preview nomor berikutnya (admin/operator).
  - `GET /api/v1/surat-tugas/defaults?pegawai_id=...` — default penandatangan dan paraf hierarki peserta pertama (admin/operator).
  - `GET /api/v1/surat-tugas/export?format=xlsx&tahun=...&q=...` — export register 12 sheet bulanan (Januari–Desember), dikelompokkan berdasarkan tanggal surat; `NO SPT` memakai `nomor_urut` tahunan kontinu.
  - `GET /api/v1/surat-tugas/{id}` dan `GET /api/v1/surat-tugas/{id}/cetak?format=docx|pdf`.
  - `POST/PUT/DELETE /api/v1/surat-tugas` — khusus `admin`/`operator` (soft delete).
- Penomoran tahunan kontinu lintas bulan (`{kode_klasifikasi_spt}/{nomor_urut}/{KODE_INSTANSI}/{tahun}`): nomor urut selalu otomatis (tidak ada input manual), kode klasifikasi dan tahun dapat diinput (default dari Pengaturan Instansi/tahun berjalan), segmen kode instansi selalu kapital; auto-generate memakai advisory lock transaksi dan `nomor_urut` unik parsial per tahun. Pada edit, nomor urut yang sudah terbit dipertahankan.
- Pengaju/penanggung jawab dipilih dari master pegawai dan disimpan sebagai snapshot nama/NIP; penandatangan & paraf hierarki dihitung otomatis (form tidak meminta input manual).
- Snapshot disimpan untuk peserta, penandatangan, penetapan, pengaju, dan paraf hierarki agar cetak ulang tidak berubah saat master berubah. Default paraf mengikuti hierarki satuan kerja peserta pertama dengan opsi override manual.
- Hak akses ditegakkan di backend: `admin`/`operator` penuh; `pegawai` hanya baca/cetak/export SPT miliknya dan seluruh mutasi ditolak `403`.
- Dokumen Word mengikuti tata letak resmi (kop dinamis, judul bergaris bawah, nomor tebal miring, Dasar, MEMERINTAHKAN, Kepada bernomor, Untuk satu paragraf atau multi-poin bernomor, paraf hierarki, blok tanda tangan) dan PDF memakai Gotenberg dari DOCX yang sama.

## Penandatangan Dokumen Cuti

- Penandatangan ditentukan dinamis oleh `ResolvePenandatangan` berdasarkan eselon dan hierarki satuan kerja pengaju:
  - Non-Eselon: Atasan 1 Kasubbag/Kasi, Atasan 2 Sekretaris/Kabid, Keputusan Pejabat Kepala Dinas.
  - Pengawas: Atasan 1 Sekretaris/Kabid, Atasan 2 kosong, Keputusan Pejabat Kepala Dinas.
  - Administrator: Atasan 1 Kepala Dinas, Atasan 2 kosong, Keputusan Pejabat Kepala Dinas.
  - JPT Pratama (Kepala Dinas): memakai konfigurasi pejabat atas/eksternal di `pengaturan_instansi` (default label `Gubernur Kalimantan Selatan / Sekretaris Daerah`, nama dan NIP dapat dikosongkan).
- Paraf hierarki di surat mengikuti hierarki satuan kerja pengaju.
- Label jabatan di surat dan formulir diambil dari data, bukan hardcode.

## Mode Seeder (White-Label)

- `SEED_MODE=minimal` (default): admin awal + master netral; `pengaturan_instansi` dinetralkan hanya jika masih persis bawaan migrasi (belum dikustomisasi). Cocok untuk instalasi instansi baru.
- `SEED_MODE=demo`: mengisi kop/logo/tujuan Dinas Pariwisata Kalsel + admin + 75 pegawai demo.
- `SEED_MODE=admin`, `pegawai`, `all`: mode lama tetap tersedia untuk kompatibilitas.

Instalasi baru tanpa logo Kalsel:
```bash
SEED_MODE=minimal BOOTSTRAP_ADMIN_NIP=... BOOTSTRAP_ADMIN_NAMA="..." BOOTSTRAP_ADMIN_PASSWORD=... go run ./cmd/seed
```
Jika logo kosong/dihapus, dokumen tampil tanpa logo (tidak fallback ke logo Kalsel). Logo Kalsel hanya dipakai bila `logo_path = default-kalsel.png` (seed demo / data lama).

## Menjalankan Lokal

```bash
cp .env.example .env
docker compose up -d --build
SEED_MODE=demo docker compose --profile tools run --rm seed
go run ./cmd/api
```

Atau tanpa Docker untuk aplikasi:

```bash
docker compose up -d postgres gotenberg
migrate -path migrations -database "$DATABASE_URL" up
SEED_MODE=demo go run ./cmd/seed
go run ./cmd/api
```

## Struktur Organisasi Seed

Seeder membentuk hierarki satuan kerja berikut:

```text
Dinas Pariwisata
└── Sekretariat
    ├── Sub Bagian Perencanaan, Keuangan, dan Aset (PKA)
    └── Sub Bagian Umum dan Kepegawaian (UMPEG)
```

- Parent PKA dan UMPEG adalah `Sekretariat`.
- Migrasi `000017_normalize_pka_umpeg` menyelaraskan data lama.
- Seeder bersifat idempoten dan menyinkronkan kembali parent/alias.

## Test

```bash
go test ./...
```

Test repository membutuhkan PostgreSQL test:

```bash
docker compose up -d postgres
migrate -path migrations -database "$TEST_DATABASE_URL" up
TEST_DATABASE_URL=postgres://sipesona_dev:sipesona04!@localhost:5432/sipesona_test?sslmode=disable go test ./internal/repository/...
```

## Environment Penting

Lihat `.env.example`. Variabel utama:

| Variabel | Keterangan |
|---|---|
| `DATABASE_URL` | Koneksi PostgreSQL |
| `JWT_SECRET` | Minimal 32 karakter |
| `JWT_ACCESS_TTL` | Umur access token, default `15m` |
| `REFRESH_TOKEN_TTL` | Umur refresh token, default `336h` |
| `CORS_ALLOWED_ORIGINS` | Daftar origin web dipisah koma |
| `GOTENBERG_URL` | URL internal Gotenberg |
| `GOTENBERG_TIMEOUT` | Timeout konversi PDF |
| `UPLOAD_DIR` | Lokasi penyimpanan logo instansi |
| `TZ` | Zona waktu server, disarankan `Asia/Makassar` (default lokal server) |
| `HOLIDAY_SYNC_URL` | URL feed `.ics`/JSON hari libur; kosong = sync nonaktif |
| `HOLIDAY_SYNC_INTERVAL` | Interval auto-sync, default `720h` |
| `HOLIDAY_SYNC_TIMEOUT` | Timeout request feed, default `15s` |

## Docker & Deploy

- Image backend: `Dockerfile` multi-stage, binary statis, user non-root.
- `deploy/gotenberg/Dockerfile`: Gotenberg + font Liberation/DejaVu.
- `docker-compose.yml`: PostgreSQL, migrasi, Gotenberg, API, dan profile `tools` untuk seeder.
- Tempatkan API di belakang reverse proxy TLS (Caddy/Nginx). Jangan buka Gotenberg ke publik.
