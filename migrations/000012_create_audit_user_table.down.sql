-- ==========================================
-- Rollback: Hapus tabel audit_user
-- ==========================================
-- ⚠️ PENTING: Semua data audit log akan HILANG.
-- Pastikan sudah backup kalau perlu.

-- Drop index dulu (opsional — DROP TABLE otomatis hapus index)
DROP INDEX IF EXISTS idx_audit_user_action;
DROP INDEX IF EXISTS idx_audit_user_changed_by;
DROP INDEX IF EXISTS idx_audit_user_changed_at;
DROP INDEX IF EXISTS idx_audit_user_user_id;

-- Drop tabel
DROP TABLE IF EXISTS audit_user;