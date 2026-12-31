package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/utils/cuti"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

type fakeHolidayRepo struct {
	mu        sync.Mutex
	rows      map[string]*entity.HariLibur
	logs      []*entity.HariLiburSyncLog
	nextID    int64
	nextLogID int64
}

func newFakeHolidayRepo() *fakeHolidayRepo {
	return &fakeHolidayRepo{rows: map[string]*entity.HariLibur{}}
}

func (f *fakeHolidayRepo) FindByRentang(_ context.Context, mulai, selesai time.Time) ([]*entity.HariLibur, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*entity.HariLibur, 0)
	for _, h := range f.rows {
		if h.IsAktif && !h.Tanggal.Before(mulai) && !h.Tanggal.After(selesai) {
			cp := *h
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (f *fakeHolidayRepo) FindAll(_ context.Context, filter repository.HariLiburFilter) ([]*entity.HariLibur, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*entity.HariLibur, 0)
	for _, h := range f.rows {
		if filter.Tahun > 0 && h.Tanggal.Year() != filter.Tahun {
			continue
		}
		if filter.Jenis != "" && h.Jenis != filter.Jenis {
			continue
		}
		if filter.Sumber != "" && h.Sumber != filter.Sumber {
			continue
		}
		if filter.IsAktif != nil && h.IsAktif != *filter.IsAktif {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(h.Nama), strings.ToLower(filter.Search)) {
			continue
		}
		cp := *h
		out = append(out, &cp)
	}
	return out, nil
}

func (f *fakeHolidayRepo) FindByID(_ context.Context, id int64) (*entity.HariLibur, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, h := range f.rows {
		if h.ID == id {
			cp := *h
			return &cp, nil
		}
	}
	return nil, errors.New("not found")
}

func (f *fakeHolidayRepo) Create(_ context.Context, h *entity.HariLibur) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := h.Tanggal.Format("2006-01-02")
	if _, ok := f.rows[key]; ok {
		return fmt.Errorf("duplicate %s", key)
	}
	f.nextID++
	h.ID = f.nextID
	h.CreatedAt = time.Now()
	h.UpdatedAt = time.Now()
	cp := *h
	f.rows[key] = &cp
	return nil
}

func (f *fakeHolidayRepo) Update(_ context.Context, h *entity.HariLibur) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for oldKey, old := range f.rows {
		if old.ID == h.ID {
			delete(f.rows, oldKey)
			h.UpdatedAt = time.Now()
			cp := *h
			f.rows[h.Tanggal.Format("2006-01-02")] = &cp
			return nil
		}
	}
	return errors.New("not found")
}

func (f *fakeHolidayRepo) Delete(_ context.Context, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for k, h := range f.rows {
		if h.ID == id {
			delete(f.rows, k)
			return nil
		}
	}
	return errors.New("not found")
}

func (f *fakeHolidayRepo) CountAktifByYears(_ context.Context, years []int) (map[int]int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[int]int, len(years))
	for _, y := range years {
		out[y] = 0
	}
	for _, h := range f.rows {
		if !h.IsAktif {
			continue
		}
		y := h.Tanggal.Year()
		if _, wanted := out[y]; wanted {
			out[y]++
		}
	}
	return out, nil
}

func (f *fakeHolidayRepo) UpsertManualBatch(_ context.Context, entries []entity.HariLiburEntry, updatedBy *int) (int, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	inserted, updated := 0, 0
	for _, e := range entries {
		key := e.Tanggal.Format("2006-01-02")
		if h, ok := f.rows[key]; ok {
			h.Nama = e.Nama
			h.Jenis = e.Jenis
			h.Sumber = "manual"
			h.IsAktif = true
			h.UpdatedBy = updatedBy
			h.UpdatedAt = time.Now()
			updated++
			continue
		}
		f.nextID++
		f.rows[key] = &entity.HariLibur{
			ID: f.nextID, Tanggal: e.Tanggal, Nama: e.Nama, Jenis: e.Jenis,
			Sumber: "manual", IsAktif: true, UpdatedBy: updatedBy, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}
		inserted++
	}
	return inserted, updated, nil
}

func (f *fakeHolidayRepo) ApplySync(_ context.Context, entries []entity.HariLiburEntry, targetYears []int, updatedBy *int) (repository.HariLiburSyncStats, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var stats repository.HariLiburSyncStats
	entryDates := map[string]bool{}
	for _, e := range entries {
		key := e.Tanggal.Format("2006-01-02")
		entryDates[key] = true
		if existing, ok := f.rows[key]; ok {
			if existing.Sumber == "manual" {
				stats.DilewatiManual++
				continue
			}
			if existing.Nama != e.Nama || existing.Jenis != e.Jenis || !existing.IsAktif {
				existing.Nama = e.Nama
				existing.Jenis = e.Jenis
				existing.IsAktif = true
				existing.UpdatedBy = updatedBy
				existing.UpdatedAt = time.Now()
				stats.Diperbarui++
			}
			continue
		}
		f.nextID++
		f.rows[key] = &entity.HariLibur{
			ID: f.nextID, Tanggal: e.Tanggal, Nama: e.Nama, Jenis: e.Jenis,
			Sumber: "sync", IsAktif: true, UpdatedBy: updatedBy, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		}
		stats.Baru++
	}
	for _, y := range targetYears {
		for _, h := range f.rows {
			if h.Sumber == "sync" && h.IsAktif && h.Tanggal.Year() == y && !entryDates[h.Tanggal.Format("2006-01-02")] {
				h.IsAktif = false
				h.UpdatedBy = updatedBy
				h.UpdatedAt = time.Now()
				stats.Dinonaktifkan++
			}
		}
	}
	return stats, nil
}

func (f *fakeHolidayRepo) CreateSyncLog(_ context.Context, log *entity.HariLiburSyncLog) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextLogID++
	log.ID = f.nextLogID
	cp := *log
	cp.TahunTarget = append([]int{}, log.TahunTarget...)
	f.logs = append(f.logs, &cp)
	return nil
}

func (f *fakeHolidayRepo) LatestSyncLog(_ context.Context) (*entity.HariLiburSyncLog, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.logs) == 0 {
		return nil, pgx.ErrNoRows
	}
	cp := *f.logs[len(f.logs)-1]
	return &cp, nil
}

func newHolidayTestService(repo repository.HariLiburRepository, url string, timeout time.Duration) *hariLiburService {
	loc := time.FixedZone("WITA", 8*3600)
	svcIface := NewHariLiburService(repo, url, timeout)
	svc := svcIface.(*hariLiburService)
	svc.location = loc
	svc.now = func() time.Time { return time.Date(2026, 12, 31, 10, 0, 0, 0, loc) }
	return svc
}

func seedHolidayRow(repo *fakeHolidayRepo, id int64, tanggal, nama, jenis, sumber string, aktif bool) {
	loc := time.FixedZone("WITA", 8*3600)
	t, _ := time.ParseInLocation("2006-01-02", tanggal, loc)
	repo.rows[tanggal] = &entity.HariLibur{
		ID: id, Tanggal: t, Nama: nama, Jenis: jenis, Sumber: sumber, IsAktif: aktif,
	}
	if id > repo.nextID {
		repo.nextID = id
	}
}

func TestHolidaySyncUpsertProtectManualAndFailSafe(t *testing.T) {
	ctx := context.Background()
	feedMode := "initial"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch feedMode {
		case "initial":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"tanggal":"2027-01-01","nama":"Tahun Baru"},
				{"tanggal":"2027-01-02","nama":"Bentrok Manual"},
				{"tanggal":"2027-01-03","nama":"Revisi Nama","jenis":"cuti_bersama"}
			]`))
		case "revise":
			_, _ = w.Write([]byte(`[{"tanggal":"2027-01-01","nama":"Tahun Baru"},{"tanggal":"2027-01-03","nama":"Revisi Nama","jenis":"cuti_bersama"}]`))
		case "500":
			http.Error(w, "boom", http.StatusInternalServerError)
		case "empty":
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer server.Close()

	repo := newFakeHolidayRepo()
	seedHolidayRow(repo, 1, "2027-01-02", "Manual Tetap", "nasional", "manual", false)
	seedHolidayRow(repo, 2, "2027-01-03", "Lama", "nasional", "sync", true)
	seedHolidayRow(repo, 3, "2027-01-04", "Akan Hilang", "nasional", "sync", true)
	seedHolidayRow(repo, 4, "2026-12-25", "Natal Lama", "nasional", "sync", true)
	svc := newHolidayTestService(repo, server.URL, time.Second)
	svc.client = server.Client()

	uid := 77
	res, err := svc.Sync(ctx, nil, &uid)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "success" || res.JumlahBaru != 1 || res.JumlahDiperbarui != 1 || res.JumlahDinonaktifkan != 1 || res.JumlahDilewatiManual != 1 {
		t.Fatalf("hasil sync tidak sesuai: %+v", res)
	}
	manual := repo.rows["2027-01-02"]
	if manual.Sumber != "manual" || manual.Nama != "Manual Tetap" || manual.IsAktif {
		t.Fatalf("manual termodifikasi: %+v", manual)
	}
	if repo.rows["2027-01-03"].Nama != "Revisi Nama" || repo.rows["2027-01-03"].Jenis != "cuti_bersama" {
		t.Fatalf("sync tidak diperbarui: %+v", repo.rows["2027-01-03"])
	}
	if repo.rows["2027-01-04"].IsAktif {
		t.Fatal("sync yang hilang harus dinonaktifkan")
	}
	if !repo.rows["2026-12-25"].IsAktif {
		t.Fatal("tahun tanpa data feed tidak boleh disentuh")
	}

	// Revisi valid: tanggal 2027-01-03 masih ada, baru tetap.
	feedMode = "revise"
	res, err = svc.Sync(ctx, []int{2027}, nil)
	if err != nil || res.Status != "success" {
		t.Fatalf("revisi sync gagal: res=%+v err=%v", res, err)
	}

	// Fail-safe HTTP 500, data tetap.
	before := repo.rows["2027-01-03"].Nama
	feedMode = "500"
	res, err = svc.Sync(ctx, []int{2027}, nil)
	if err != nil || res.Status != "failed" || res.PesanError == "" {
		t.Fatalf("HTTP 500 harus failed: res=%+v err=%v", res, err)
	}
	if repo.rows["2027-01-03"].Nama != before || !repo.rows["2027-01-03"].IsAktif {
		t.Fatal("data berubah saat HTTP 500")
	}

	// Fail-safe hasil kosong.
	feedMode = "empty"
	res, err = svc.Sync(ctx, []int{2027}, nil)
	if err != nil || res.Status != "failed" {
		t.Fatalf("feed kosong harus failed: res=%+v err=%v", res, err)
	}
	if !repo.rows["2027-01-03"].IsAktif {
		t.Fatal("data berubah saat feed kosong")
	}
}

func TestHolidaySyncPlaceholderIsolationAndDisabled(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/2026") {
			http.Error(w, "gagal 2026", http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`[{"tanggal":"2027-01-01","nama":"Tahun Baru 2027"}]`))
	}))
	defer server.Close()

	repo := newFakeHolidayRepo()
	seedHolidayRow(repo, 1, "2026-12-25", "Natal Lama", "nasional", "sync", true)
	seedHolidayRow(repo, 2, "2027-01-02", "Lama 2027", "nasional", "sync", true)
	svc := newHolidayTestService(repo, server.URL+"/feed/{year}", time.Second)
	svc.client = server.Client()
	res, err := svc.Sync(ctx, []int{2026, 2027}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "failed" || !strings.Contains(res.PesanError, "2026") {
		t.Fatalf("status harus failed dengan error tahun 2026: %+v", res)
	}
	if !repo.rows["2026-12-25"].IsAktif {
		t.Fatal("data tahun gagal tidak boleh diubah")
	}
	if repo.rows["2027-01-01"] == nil {
		t.Fatal("tahun berhasil harus tetap disimpan")
	}
	if repo.rows["2027-01-02"].IsAktif {
		t.Fatal("sync 2027 yang hilang harus dinonaktifkan")
	}

	svcDisabled := newHolidayTestService(repo, "", time.Second)
	if _, err := svcDisabled.Sync(ctx, nil, nil); !errors.Is(err, ErrHolidaySyncDisabled) {
		t.Fatalf("harus disabled, got %v", err)
	}
	status, err := svcDisabled.Status(ctx)
	if err != nil || status.SyncConfigured || status.StatusSync != "disabled" {
		t.Fatalf("status disabled salah: %+v err=%v", status, err)
	}
}

func TestHolidaySyncSingleFlight(t *testing.T) {
	ctx := context.Background()
	started := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		_, _ = w.Write([]byte(`[{"tanggal":"2027-01-01","nama":"Tahun Baru"}]`))
	}))
	defer server.Close()
	repo := newFakeHolidayRepo()
	svc := newHolidayTestService(repo, server.URL, 2*time.Second)
	svc.client = server.Client()

	done := make(chan error, 1)
	go func() {
		_, err := svc.Sync(ctx, []int{2027}, nil)
		done <- err
	}()
	<-started
	if _, err := svc.Sync(ctx, []int{2027}, nil); !errors.Is(err, ErrHolidaySyncInProgress) {
		t.Fatalf("sync kedua harus ErrHolidaySyncInProgress, got %v", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("sync pertama gagal: %v", err)
	}
}

type fakeJenisRepoForHoliday struct {
	repository.JenisCutiRepository
	jenis *entity.JenisCuti
}

func (f *fakeJenisRepoForHoliday) FindByID(context.Context, int) (*entity.JenisCuti, error) {
	return f.jenis, nil
}

func TestHolidayWarningInPreviewDurasi(t *testing.T) {
	ctx := context.Background()
	repo := newFakeHolidayRepo()
	seedHolidayRow(repo, 1, "2027-01-01", "Tahun Baru", "nasional", "manual", true)
	svc := &cutiAturanService{
		jenisCutiRepo: &fakeJenisRepoForHoliday{jenis: &entity.JenisCuti{ID: 1, Kode: "TAHUNAN", Nama: "Cuti Tahunan"}},
		hariLiburRepo: repo,
	}
	req := &dto.PreviewDurasiRequest{JenisCutiID: 1, TanggalMulai: "2027-02-01", TanggalSelesai: "2027-02-03"}
	res, err := svc.PreviewDurasi(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Valid && res.LiburBelumTersedia {
		t.Fatalf("harus ada libur 2027: %+v", res)
	}

	// Nonaktifkan semua libur 2027 -> warning muncul.
	repo.rows["2027-01-01"].IsAktif = false
	res, err = svc.PreviewDurasi(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if !res.LiburBelumTersedia || len(res.TahunTanpaLibur) != 1 || res.TahunTanpaLibur[0] != 2027 {
		t.Fatalf("warning 2027 tidak muncul: %+v", res)
	}

	// Cuti sakit (hari_kalender) tidak perlu warning.
	svc.jenisCutiRepo = &fakeJenisRepoForHoliday{jenis: &entity.JenisCuti{ID: 2, Kode: "SAKIT", Nama: "Cuti Sakit"}}
	res, err = svc.PreviewDurasi(ctx, &dto.PreviewDurasiRequest{JenisCutiID: 2, TanggalMulai: "2027-02-01", TanggalSelesai: "2027-02-14"})
	if err != nil {
		t.Fatal(err)
	}
	if res.LiburBelumTersedia || len(res.TahunTanpaLibur) != 0 {
		t.Fatalf("cuti sakit tidak boleh warning libur: %+v", res)
	}
}

func TestHolidayImportExcelAndICS(t *testing.T) {
	ctx := context.Background()
	repo := newFakeHolidayRepo()
	svc := newHolidayTestService(repo, "", time.Second)

	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	_ = f.SetSheetName(sheet, "Hari Libur")
	rows := [][]any{
		{"tanggal", "nama", "jenis"},
		{"2027-01-01", "Tahun Baru", "nasional"},
		{"2027-01-01", "Tahun Baru Revisi", "cuti_bersama"},
		{"2027-02-30", "Tanggal Salah", "nasional"},
		{"2027-01-02", "", "nasional"},
		{"2027-01-03", "Libur Tiga", "nasional"},
	}
	for r, row := range rows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
			_ = f.SetCellValue("Hari Libur", cell, v)
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	res, err := svc.ImportExcel(ctx, bytes.NewReader(buf.Bytes()), 9)
	if err != nil {
		t.Fatal(err)
	}
	if res.JumlahBaru != 2 || res.JumlahDuplikat != 1 || len(res.Errors) != 2 || res.JumlahDiproses != 2 {
		t.Fatalf("hasil import excel salah: %+v", res)
	}
	if repo.rows["2027-01-01"].Nama != "Tahun Baru Revisi" || repo.rows["2027-01-01"].Sumber != "manual" {
		t.Fatalf("dedupe last-wins/manual salah: %+v", repo.rows["2027-01-01"])
	}

	ics := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nDTSTART;VALUE=DATE:20270817\nSUMMARY:HUT RI\nEND:VEVENT\nBEGIN:VEVENT\nDTSTART;VALUE=DATE:20270817\nSUMMARY:HUT RI Revisi\nEND:VEVENT\nEND:VCALENDAR\n"
	resICS, err := svc.ImportICS(ctx, strings.NewReader(ics), 9)
	if err != nil {
		t.Fatal(err)
	}
	if resICS.JumlahBaru != 1 || resICS.JumlahDuplikat != 1 {
		t.Fatalf("hasil import ICS salah: %+v", resICS)
	}
	if repo.rows["2027-08-17"].Nama != "HUT RI Revisi" || repo.rows["2027-08-17"].Sumber != "manual" {
		t.Fatalf("data ICS salah: %+v", repo.rows["2027-08-17"])
	}

	tpl, err := svc.Template(ctx)
	if err != nil || len(tpl) < 4 || string(tpl[:2]) != "PK" {
		t.Fatalf("template xlsx tidak valid: err=%v len=%d", err, len(tpl))
	}
}

func TestPengajuanCutiPakaiLiburAktifDanSnapshotTidakBerubah(t *testing.T) {
	ctx := context.Background()
	repo := newFakeHolidayRepo()
	seedHolidayRow(repo, 1, "2027-02-02", "Libur Februari", "nasional", "manual", true)
	svc := &pengajuanCutiService{hariLiburRepo: repo}
	rule := cuti.CariRule("TAHUNAN")
	mulai, _ := time.Parse("2006-01-02", "2027-02-01")
	selesai, _ := time.Parse("2006-01-02", "2027-02-03")

	liburPertama, hasilPertama, err := svc.hitungDurasiPengajuan(ctx, rule, mulai, selesai, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasilPertama.JumlahHari != 2 || len(liburPertama) != 1 || liburPertama[0].Keterangan != "Libur Februari" {
		t.Fatalf("durasi/snapshot awal salah: hasil=%+v libur=%+v", hasilPertama, liburPertama)
	}

	// Master dinonaktifkan: perhitungan baru berubah, snapshot lama tetap.
	repo.rows["2027-02-02"].IsAktif = false
	_, hasilKedua, err := svc.hitungDurasiPengajuan(ctx, rule, mulai, selesai, nil)
	if err != nil {
		t.Fatal(err)
	}
	if hasilKedua.JumlahHari != 3 {
		t.Fatalf("libur nonaktif tidak boleh memotong durasi baru: %+v", hasilKedua)
	}
	if len(liburPertama) != 1 || liburPertama[0].Keterangan != "Libur Februari" || liburPertama[0].Tanggal.Format("2006-01-02") != "2027-02-02" {
		t.Fatalf("snapshot lama berubah: %+v", liburPertama)
	}
}

func TestHolidayStatusUsesServerLocalYear(t *testing.T) {
	repo := newFakeHolidayRepo()
	loc := time.FixedZone("WITA", 8*3600)
	svc := NewHariLiburService(repo, "", time.Second).(*hariLiburService)
	svc.location = loc
	// 31 Des 2026 16:30 UTC sudah 1 Jan 2027 00:30 WITA.
	svc.now = func() time.Time { return time.Date(2026, 12, 31, 16, 30, 0, 0, time.UTC) }
	status, err := svc.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if status.TahunBerjalan != 2027 || status.TahunDepan != 2028 {
		t.Fatalf("tahun harus mengikuti zona lokal WITA: %+v", status)
	}
	if status.SyncConfigured || status.StatusSync != "disabled" {
		t.Fatalf("status disabled salah: %+v", status)
	}
}
