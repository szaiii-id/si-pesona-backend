# Rencana Implementasi: Cuti per Jenis, Form Dinamis, Lampiran, dan Dokumen Khusus

Tanggal: 2026-12-30
Status: Implemented (2026-12-31)
Branch: `feat/cuti-per-jenis`

## 1. Tujuan

Mendukung pengajuan cuti yang menyesuaikan jenis cuti yang dipilih:

1. User memilih jenis cuti.
2. Form menampilkan field umum dan field khusus jenis cuti secara dinamis.
3. Backend memvalidasi aturan, kelengkapan field, lampiran, masa kerja, dan durasi.
4. Durasi dihitung server-side berdasarkan satuan durasi jenis cuti dan master `hari_libur`.
5. Setelah pengajuan tersimpan, user dapat langsung mencetak Surat Izin Cuti dan Formulir Permintaan Cuti dalam DOCX/PDF.
6. Layout dokumen tetap mengikuti layout rapi 1 halaman A4 yang sudah ada.

## 2. Keputusan yang Disepakati

- Lampiran file disimpan di `UPLOAD_DIR` dan metadata di tabel `pengajuan_cuti_lampiran`; tipe PDF/JPG/PNG, maksimal 5 MB; download terproteksi.
- Cuti Sakit dan Cuti Melahirkan: nomor surat dokter/bidan, tanggal surat, dan lampiran surat keterangan wajib saat pengajuan.
- Cuti Karena Alasan Penting: kategori alasan dan alasan detail wajib; bukti pendukung opsional.
- CLTN: nomor SK PPK/Gubernur dan nomor Pertek BKN opsional saat pengajuan awal, dapat dilengkapi lewat edit, dan tercetak bila sudah diisi.
- Aturan form dan dokumen memakai registry berversi di kode Go untuk enam jenis cuti standar; tidak ada halaman admin untuk mengubah schema pada tahap ini.
- Alur status tetap: ajukan -> simpan -> langsung bisa cetak Word/PDF. Persetujuan dan tanda tangan tetap basah.
- `satuan_durasi` menjadi bagian registry:
  - `hari_kerja`: Cuti Tahunan, Cuti Karena Alasan Penting. Sabtu, Minggu, dan `hari_libur` tidak dihitung.
  - `hari_kalender`: Cuti Sakit. Selisih kalender inklusif, tanpa memotong libur/weekend.
  - `bulan`: Cuti Besar, Cuti Melahirkan. Selisih kalender inklusif, tanpa memotong libur/weekend.
  - `tahun`: Cuti Di Luar Tanggungan Negara. Selisih kalender inklusif, tanpa memotong libur/weekend.

## 3. Perubahan Database

### 3.1 Tabel `hari_libur`

Tabel master libur nasional/cuti bersama baru:

- `id` BIGSERIAL PRIMARY KEY
- `tanggal` DATE NOT NULL UNIQUE
- `nama` VARCHAR(150) NOT NULL
- `jenis` VARCHAR(30) NOT NULL DEFAULT 'nasional' (mis. `nasional`, `cuti_bersama`)
- `created_at`, `updated_at`

Seed data libur awal dapat diisi melalui migrasi/seeder. Perhitungan cuti memakai data pada rentang tanggal pengajuan.

### 3.2 Perubahan `pengajuan_cuti`

Tambahan kolom:

- `data_tambahan JSONB NOT NULL DEFAULT '{}'::jsonb`
- `form_schema_version INT NOT NULL DEFAULT 1`
- `durasi_nilai INT NOT NULL DEFAULT 0`
- `satuan_durasi VARCHAR(20) NOT NULL DEFAULT ''`

Catatan semantik:

- `jumlah_hari_kerja` tetap dipertahankan untuk kompatibilitas dan perhitungan kuota; nilainya adalah jumlah hari hasil perhitungan sesuai `satuan_durasi` (hari kerja untuk `hari_kerja`, hari kalender inklusif untuk `hari_kalender`/`bulan`/`tahun`).
- `durasi_nilai` adalah nilai tampilan durasi (mis. 3 untuk 3 bulan, 14 untuk 14 hari).
- `satuan_durasi` adalah snapshot satuan saat pengajuan dibuat.

### 3.3 Tabel `pengajuan_cuti_lampiran`

- `id` BIGSERIAL PRIMARY KEY
- `pengajuan_cuti_id` INT NOT NULL REFERENCES `pengajuan_cuti(id)` ON DELETE CASCADE
- `kategori` VARCHAR(40) NOT NULL (mis. `surat_keterangan`, `bukti_pendukung`, `sk_ppk`, `pertek_bkn`, `lainnya`)
- `nama_asli` VARCHAR(255) NOT NULL
- `path` TEXT NOT NULL (relatif terhadap `UPLOAD_DIR`)
- `mime_type` VARCHAR(100) NOT NULL
- `ukuran` BIGINT NOT NULL
- `created_by` INT REFERENCES `users(id)` ON DELETE SET NULL
- `created_at` TIMESTAMPTZ NOT NULL DEFAULT NOW()

Index: `pengajuan_cuti_id`, `kategori`.

File disimpan di `UPLOAD_DIR/cuti/<pengajuan_id>/<random>.<ext>`; nama file asli hanya untuk metadata. Validasi tipe berdasarkan MIME + magic bytes dan ekstensi; maksimal 5 MB per file.

## 4. Registry Aturan Berversi

Lokasi yang diusulkan: `internal/cuti/registry.go` (atau paket khusus `internal/cutiregistry` bila lebih rapi). Registry memakai kode `jenis_cuti.kode` dan versi schema (`AppliesFromSchemaVersion`).

Setiap entry berisi:

- `Kode`, `Nama`, `Versi`
- `SatuanDurasi` (`hari_kerja` | `hari_kalender` | `bulan` | `tahun`)
- `FormFields`: daftar field dengan `key`, `label`, `tipe`, `wajib`, `opsi`, `help`, `kategoriLampiran`, `validasi`
- `LampiranWajib`: daftar kategori lampiran wajib
- `Validasi`: masa kerja minimal, batas durasi, validasi tanggal, dsb.
- `Dokumen`: konfigurasi judul surat, kalimat pembuka, daftar poin ketentuan, catatan formulir, lampiran wajib, dan mapping data tambahan.

### Pemetaan Awal 6 Jenis

| Kode | Judul Surat | Satuan Durasi | Field Tambahan | Wajib |
|---|---|---|---|---|
| `TAHUNAN` | `SURAT IZIN CUTI TAHUNAN` | `hari_kerja` | - | - |
| `BESAR` | `SURAT IZIN CUTI BESAR` | `bulan` | - | Validasi masa kerja >= 5 tahun; catatan tidak berhak cuti tahunan |
| `SAKIT` | `SURAT IZIN CUTI SAKIT` | `hari_kalender` | `nomor_surat_dokter`, `tanggal_surat_dokter`, `nama_dokter`, `faskes` | nomor + tanggal + lampiran `surat_keterangan` wajib |
| `MELAHIRKAN` | `SURAT IZIN CUTI MELAHIRKAN` | `bulan` | `nomor_surat_bidan`, `tanggal_surat_bidan`, `anak_ke`, `nama_pemberi_keterangan` | nomor + tanggal + lampiran `surat_keterangan` wajib |
| `ALASAN_PENTING` | `SURAT IZIN CUTI KARENA ALASAN PENTING` | `hari_kerja` | `kategori_alasan` (select wajib) | kategori + `alasan` detail wajib; bukti pendukung opsional |
| `LUAR_TANGGUNGAN` | `SURAT IZIN CUTI DI LUAR TANGGUNGAN NEGARA` | `tahun` | `nomor_sk_ppk`, `tanggal_sk_ppk`, `nomor_pertek_bkn`, `tanggal_pertek_bkn` | opsional saat awal; dapat dilengkapi saat edit |

Field khusus disimpan di `pengajuan_cuti.data_tambahan` sesuai key registry. `alasan` tetap menjadi kolom detail alasan yang sudah ada.

## 5. Perhitungan Durasi & Hari Libur

Package: `internal/utils/cuti` (perluas fungsi yang ada).

- `HitungHariKerja(mulai, selesai, liburSet)` yang sudah ada dipertahankan: loop tanggal inklusif, skip weekend dan `liburSet`.
- Tambah `HitungHariKalender(mulai, selesai)`: `selesai.Sub(mulai)` dalam hari + 1, tanpa memotong libur/weekend.
- Tambah `HitungDurasi(satuan, mulai, selesai, liburSet) (jumlahHari int, durasiNilai int, label string, err error)`:
  - `hari_kerja`: `jumlahHari = durasiNilai = HitungHariKerja`
  - `hari_kalender`: `jumlahHari = durasiNilai = HitungHariKalender`
  - `bulan`: `jumlahHari = HitungHariKalender`; `durasiNilai` dihitung dari selisih bulan kalender inklusif (mis. 1 Feb-30 Apr 2027 = 3 bulan) dengan aturan pembulatan/validasi yang didokumentasikan dan diuji.
  - `tahun`: `jumlahHari = HitungHariKalender`; `durasiNilai` dihitung dari selisih tahun kalender inklusif (mis. 1 Feb 2027-31 Jan 2028 = 1 tahun).
- Perluas `AngkaKeHuruf` agar aman untuk nilai > 100 (minimal ratusan/ribuan, fallback angka jika di luar batas).
- Service mengambil daftar `hari_libur` pada rentang tanggal melalui repository. Nilai `tanggal_libur` dari request tidak lagi menjadi sumber utama; jika tetap ada untuk kompatibilitas, backend mengabaikan/menimpa dengan data master.
- Perhitungan dilakukan di backend dan disimpan snapshot pada `pengajuan_cuti` (`jumlah_hari_kerja`, `durasi_nilai`, `satuan_durasi`, dan `pengajuan_cuti_libur` untuk snapshot tanggal libur).

## 6. Kontrak API

### 6.1 Schema Form

- `GET /api/v1/jenis-cuti/{id}/form-schema`
  - Response berisi `jenis_cuti_id`, `kode`, `nama`, `schema_version`, `satuan_durasi`, `fields[]`, `lampiran_wajib[]`.
  - Dapat diakses semua user terautentikasi (read-only master).

### 6.2 Preview Durasi

- `POST /api/v1/cuti/preview-durasi`
  - Body: `jenis_cuti_id`, `tanggal_mulai`, `tanggal_selesai`
  - Response: `jumlah_hari_kerja`, `durasi_nilai`, `satuan_durasi`, `label` (mis. `3 (TIGA) BULAN`), `valid`, `errors[]`.
  - Dipakai frontend untuk preview sebelum submit; backend tetap menghitung ulang saat create/update.

### 6.3 Create/Update Pengajuan

- `POST /api/v1/cuti`
- `PUT /api/v1/cuti/{id}`
- Mendukung `multipart/form-data`:
  - part `data`: JSON payload berisi field umum + `data_tambahan` + `tanggal_libur` (client boleh mengirim kosong)
  - part file lampiran (`lampiran` / kategori) untuk pengajuan yang mensyaratkan lampiran
- Tetap kompatibel dengan `application/json` untuk jenis yang tidak membutuhkan file; jika jenis mewajibkan lampiran maka request JSON tanpa file ditolak dengan pesan validasi yang jelas.
- Validasi:
  - validasi umum (tanggal, field wajib, alasan)
  - validasi schema jenis cuti (field wajib/kondisional, opsi, format)
  - validasi masa kerja (BESAR & LUAR_TANGGUNGAN >= 5 tahun)
  - validasi lampiran wajib
  - hitung durasi & snapshot
  - transaksi kuota-cuti tetap atomik
- Response pengajuan menyertakan `schema_version`, `data_tambahan`, `durasi_nilai`, `satuan_durasi`, `lampiran[]`.

### 6.4 Lampiran

- `POST /api/v1/cuti/{id}/lampiran` (multipart, field file + kategori)
- `GET /api/v1/cuti/{id}/lampiran` (daftar metadata)
- `GET /api/v1/cuti/{id}/lampiran/{lampiran_id}` (download)
- `DELETE /api/v1/cuti/{id}/lampiran/{lampiran_id}`
- Semua endpoint lampiran memakai aturan akses kepemilikan cuti yang sama dengan endpoint cuti; role berwenang mengikuti `isCutiPrivileged` yang ada.
- Nama file respons memakai `Content-Disposition` aman; file tidak dapat diakses tanpa token yang valid.

## 7. Frontend (Repo Web)

- Tambah service API:
  - `getFormSchema(jenisCutiId)`
  - `previewDurasi(payload)`
  - `createPengajuanCuti` / `updatePengajuanCuti` mendukung multipart
  - `uploadLampiran`, `listLampiran`, `downloadLampiran`, `deleteLampiran`
- Komponen `DynamicCutiForm`:
  - memuat schema saat jenis cuti dipilih
  - field umum selalu tampil; field khusus dirender dari schema
  - dukungan tipe: text, textarea, number, date, select, radio, checkbox, file
  - validasi per field dan pesan error backend
  - preview durasi otomatis dari endpoint preview
  - upload file PDF/JPG/PNG maks 5 MB; tampilkan progres/error
- Halaman tambah/edit cuti memakai komponen ini; halaman detail menampilkan data tambahan, lampiran, durasi, dan tombol cetak Word/PDF.
- Setelah submit berhasil, user tetap langsung dapat mengakses tombol cetak (alur status tidak berubah).

## 8. Generator Dokumen

Lokasi: `internal/docgen`, `internal/dokumen`, `internal/service/cuti_cetak_service.go`.

- `RenderSurat` dan `RenderFormulir` membaca registry jenis cuti + `data_tambahan`.
- Surat:
  - judul sesuai jenis
  - kalimat pembuka khusus (termasuk kalimat berdasarkan surat keterangan dokter/bidan untuk Sakit/Melahirkan; memuat nomor & tanggal surat)
  - daftar poin ketentuan sesuai jenis (contoh Cuti Besar/CLTN memiliki poin tambahan)
  - kalimat penutup sesuai jenis
  - satuan durasi tampil benar (HARI KERJA/HARI KALENDER/BULAN/TAHUN)
  - kop dinamis, logo default Kalsel, nomor surat rata tengah, tanda tangan dan paraf hierarki dipertahankan rapi
- Formulir:
  - pilihan jenis cuti tercentang tepat
  - bagian III alasan
  - bagian IV durasi sesuai satuan
  - bagian V catatan/sisa kuota/keterangan/lampiran wajib sesuai jenis
  - layout rapi 1 halaman A4, jarak antar bagian dan ruang tanda tangan dipertahankan
- Semua jenis cuti wajib diuji tetap 1 halaman; jika ada jenis yang kepanjangan, sesuaikan ukuran/spacing tanpa mengubah layout dasar.

## 9. Pengujian & Definisi Selesai

Backend:
- Unit test untuk registry 6 jenis, validasi field wajib/kondisional, validasi masa kerja, durasi `hari_kerja`/`hari_kalender`/`bulan`/`tahun`, `AngkaKeHuruf` > 100.
- Unit test `HitungDurasi`: weekend, libur nasional, libur di dalam rentang, tanggal mulai = selesai, lintas tahun.
- Test service create/update: snapshot durasi, transaksi kuota, penolakan input tidak valid.
- Test handler: schema endpoint, preview, create/update multipart & JSON, upload/download/delete lampiran, otorisasi kepemilikan/role.
- Test generator DOCX untuk 6 jenis (isi judul, poin, satuan, data dokter/CLTN, catatan formulir) dan verifikasi PDF 1 halaman via Gotenberg bila tersedia.
- `go test ./...`, `go vet ./...`, build lulus.

Frontend:
- Unit test service API baru dan komponen `DynamicCutiForm`.
- `svelte-check`, lint, unit test, build lulus.
- E2E: pilih jenis -> field khusus muncul -> validasi wajib -> upload lampiran -> submit -> detail menampilkan data + tombol cetak.

Dokumen contoh:
- Perbarui `contoh-dokumen/` untuk keenam jenis (surat + formulir DOCX/PDF) setelah implementasi selesai.

## 10. Alur Kerja Git

- Backend dan web masing-masing bekerja pada branch `feat/cuti-per-jenis` (bukan `main`).
- Commit kecil dan terfokus: migrasi, registry/validasi, API/lampiran, frontend, generator, test.
- Setelah semua tes lokal lulus, push branch masing-masing.
- Buat PR terpisah di `si-pesona-backend` dan `si-pesona-web`, cek CI hijau, review, lalu merge ke `main`.

## 11. Referensi Contoh

Contoh format dari user (belum rapi, hanya acuan konten):

- `/home/z-code/project/surat_izin_cuti_besar.docx` + formulir
- `/home/z-code/project/surat_izin_cuti_sakit.docx` + formulir
- `/home/z-code/project/surat_izin_cuti_melahirkan.docx` + formulir
- `/home/z-code/project/surat_izin_cuti_alasan_penting.docx` + formulir
- `/home/z-code/project/surat_izin_cuti_cltn.docx` + formulir
