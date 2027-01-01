-- Penanda item rincian biaya yang masuk Daftar Pengeluaran Riil (DPR).
-- Data lama otomatis false sehingga tidak mengubah perilaku yang sudah ada.
ALTER TABLE sppd_rincian_biaya_item
    ADD COLUMN IF NOT EXISTS is_pengeluaran_riil BOOLEAN NOT NULL DEFAULT FALSE;
