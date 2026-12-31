package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/holiday"
	"si-pesona-backend/internal/repository"
	"si-pesona-backend/internal/service/excel"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrHolidaySyncDisabled   = errors.New("sinkronisasi hari libur belum dikonfigurasi")
	ErrHolidaySyncInProgress = errors.New("sinkronisasi hari libur sedang berjalan")
)

type HariLiburService interface {
	List(ctx context.Context, filter repository.HariLiburFilter) ([]dto.HariLiburResponse, error)
	Status(ctx context.Context) (*dto.HariLiburStatusResponse, error)
	Create(ctx context.Context, req *dto.CreateHariLiburRequest, updatedBy int) (*dto.HariLiburResponse, error)
	Update(ctx context.Context, id int64, req *dto.UpdateHariLiburRequest, updatedBy int) (*dto.HariLiburResponse, error)
	SetAktif(ctx context.Context, id int64, aktif bool, updatedBy int) (*dto.HariLiburResponse, error)
	Delete(ctx context.Context, id int64) error
	Sync(ctx context.Context, years []int, triggeredBy *int) (*dto.HariLiburSyncLogResponse, error)
	Template(ctx context.Context) ([]byte, error)
	ImportExcel(ctx context.Context, r io.Reader, updatedBy int) (*dto.HariLiburImportResponse, error)
	ImportICS(ctx context.Context, r io.Reader, updatedBy int) (*dto.HariLiburImportResponse, error)
}

type hariLiburService struct {
	repo     repository.HariLiburRepository
	syncURL  string
	client   *http.Client
	syncMu   sync.Mutex
	now      func() time.Time
	location *time.Location
}

func NewHariLiburService(repo repository.HariLiburRepository, syncURL string, timeout time.Duration) HariLiburService {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &hariLiburService{
		repo:     repo,
		syncURL:  strings.TrimSpace(syncURL),
		client:   &http.Client{Timeout: timeout},
		now:      time.Now,
		location: time.Local,
	}
}

func (s *hariLiburService) loc() *time.Location {
	if s.location == nil {
		return time.Local
	}
	return s.location
}

func (s *hariLiburService) nowLocal() time.Time {
	return s.now().In(s.loc())
}

func toHariLiburResponse(h *entity.HariLibur) dto.HariLiburResponse {
	return dto.HariLiburResponse{
		ID:        h.ID,
		Tanggal:   h.Tanggal.Format("2006-01-02"),
		Nama:      h.Nama,
		Jenis:     h.Jenis,
		Sumber:    h.Sumber,
		IsAktif:   h.IsAktif,
		UpdatedBy: h.UpdatedBy,
		CreatedAt: h.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: h.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func toSyncLogResponse(l *entity.HariLiburSyncLog) *dto.HariLiburSyncLogResponse {
	if l == nil {
		return nil
	}
	finished := ""
	if l.FinishedAt != nil {
		finished = l.FinishedAt.Format("2006-01-02 15:04:05")
	}
	years := l.TahunTarget
	if years == nil {
		years = []int{}
	}
	return &dto.HariLiburSyncLogResponse{
		ID:                   l.ID,
		Status:               l.Status,
		SumberURL:            l.SumberURL,
		TahunTarget:          years,
		JumlahBaru:           l.JumlahBaru,
		JumlahDiperbarui:     l.JumlahDiperbarui,
		JumlahDinonaktifkan:  l.JumlahDinonaktifkan,
		JumlahDilewatiManual: l.JumlahDilewatiManual,
		PesanError:           l.PesanError,
		DijalankanOleh:       l.DijalankanOleh,
		StartedAt:            l.StartedAt.Format("2006-01-02 15:04:05"),
		FinishedAt:           finished,
	}
}

func mapHariLiburError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return apperror.NewConflict("tanggal hari libur sudah terdaftar")
		case "23503":
			return apperror.ErrInvalidInput
		case "23514":
			return apperror.ErrInvalidInput
		}
	}
	return err
}

func (s *hariLiburService) List(ctx context.Context, filter repository.HariLiburFilter) ([]dto.HariLiburResponse, error) {
	list, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, mapHariLiburError(err)
	}
	out := make([]dto.HariLiburResponse, 0, len(list))
	for _, h := range list {
		out = append(out, toHariLiburResponse(h))
	}
	return out, nil
}

func (s *hariLiburService) Status(ctx context.Context) (*dto.HariLiburStatusResponse, error) {
	now := s.nowLocal()
	current := now.Year()
	next := current + 1
	counts, err := s.repo.CountAktifByYears(ctx, []int{current, next})
	if err != nil {
		return nil, mapHariLiburError(err)
	}
	configured := strings.TrimSpace(s.syncURL) != ""
	latest, err := s.repo.LatestSyncLog(ctx)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, mapHariLiburError(err)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		latest = nil
	}
	statusSync := "disabled"
	if configured {
		if latest != nil {
			statusSync = latest.Status
		} else {
			statusSync = "never"
		}
	}
	return &dto.HariLiburStatusResponse{
		SyncConfigured:           configured,
		TahunBerjalan:            current,
		TahunDepan:               next,
		JumlahAktifTahunBerjalan: counts[current],
		JumlahAktifTahunDepan:    counts[next],
		StatusSync:               statusSync,
		LastSync:                 toSyncLogResponse(latest),
	}, nil
}

func (s *hariLiburService) Create(ctx context.Context, req *dto.CreateHariLiburRequest, updatedBy int) (*dto.HariLiburResponse, error) {
	tgl, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(req.Tanggal), s.loc())
	if err != nil {
		return nil, apperror.NewBadRequest("tanggal tidak valid (format YYYY-MM-DD)")
	}
	jenis, err := holiday.NormalizeJenis(req.Jenis, req.Nama)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	uid := updatedBy
	h := &entity.HariLibur{
		Tanggal:   time.Date(tgl.Year(), tgl.Month(), tgl.Day(), 0, 0, 0, 0, s.loc()),
		Nama:      strings.TrimSpace(req.Nama),
		Jenis:     jenis,
		Sumber:    "manual",
		IsAktif:   true,
		UpdatedBy: &uid,
	}
	if err := s.repo.Create(ctx, h); err != nil {
		return nil, mapHariLiburError(err)
	}
	res := toHariLiburResponse(h)
	return &res, nil
}

func (s *hariLiburService) Update(ctx context.Context, id int64, req *dto.UpdateHariLiburRequest, updatedBy int) (*dto.HariLiburResponse, error) {
	h, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapHariLiburError(err)
	}
	tgl, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(req.Tanggal), s.loc())
	if err != nil {
		return nil, apperror.NewBadRequest("tanggal tidak valid (format YYYY-MM-DD)")
	}
	jenis, err := holiday.NormalizeJenis(req.Jenis, req.Nama)
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	uid := updatedBy
	h.Tanggal = time.Date(tgl.Year(), tgl.Month(), tgl.Day(), 0, 0, 0, 0, s.loc())
	h.Nama = strings.TrimSpace(req.Nama)
	h.Jenis = jenis
	if req.IsAktif != nil {
		h.IsAktif = *req.IsAktif
	}
	h.Sumber = "manual"
	h.UpdatedBy = &uid
	if err := s.repo.Update(ctx, h); err != nil {
		return nil, mapHariLiburError(err)
	}
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapHariLiburError(err)
	}
	res := toHariLiburResponse(updated)
	return &res, nil
}

func (s *hariLiburService) SetAktif(ctx context.Context, id int64, aktif bool, updatedBy int) (*dto.HariLiburResponse, error) {
	h, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapHariLiburError(err)
	}
	uid := updatedBy
	h.IsAktif = aktif
	h.Sumber = "manual"
	h.UpdatedBy = &uid
	if err := s.repo.Update(ctx, h); err != nil {
		return nil, mapHariLiburError(err)
	}
	updated, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapHariLiburError(err)
	}
	res := toHariLiburResponse(updated)
	return &res, nil
}

func (s *hariLiburService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapHariLiburError(err)
	}
	return nil
}

func readLimitedFile(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, holiday.MaxImportBytes+1))
	if err != nil {
		return nil, apperror.NewBadRequest("gagal membaca file")
	}
	if len(data) > holiday.MaxImportBytes {
		return nil, apperror.NewBadRequest("ukuran file maksimal 5 MB")
	}
	if len(data) == 0 {
		return nil, apperror.NewBadRequest("file kosong")
	}
	return data, nil
}

func (s *hariLiburService) Template(ctx context.Context) ([]byte, error) {
	f, err := excel.BuildHariLiburTemplate()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *hariLiburService) ImportExcel(ctx context.Context, r io.Reader, updatedBy int) (*dto.HariLiburImportResponse, error) {
	data, err := readLimitedFile(r)
	if err != nil {
		return nil, err
	}
	rows, err := excel.ParseHariLiburFile(bytes.NewReader(data))
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	if len(rows) == 0 {
		return nil, apperror.NewBadRequest("file Excel tidak memiliki baris data hari libur")
	}
	entries := make([]holiday.Entry, 0, len(rows))
	errs := make([]string, 0)
	for _, row := range rows {
		tgl, tErr := time.ParseInLocation("2006-01-02", row.Tanggal, s.loc())
		if tErr != nil {
			errs = append(errs, fmt.Sprintf("baris %d: tanggal %q tidak valid", row.Baris, row.Tanggal))
			continue
		}
		nama := strings.TrimSpace(row.Nama)
		if nama == "" {
			errs = append(errs, fmt.Sprintf("baris %d: nama wajib diisi", row.Baris))
			continue
		}
		jenisRaw := strings.TrimSpace(row.Jenis)
		if jenisRaw == "" {
			errs = append(errs, fmt.Sprintf("baris %d: jenis wajib diisi (nasional/cuti_bersama)", row.Baris))
			continue
		}
		jenis, jErr := holiday.NormalizeJenis(jenisRaw, nama)
		if jErr != nil {
			errs = append(errs, fmt.Sprintf("baris %d: %v", row.Baris, jErr))
			continue
		}
		entries = append(entries, holiday.Entry{
			Tanggal: time.Date(tgl.Year(), tgl.Month(), tgl.Day(), 0, 0, 0, 0, s.loc()),
			Nama:    nama,
			Jenis:   jenis,
		})
	}
	deduped, duplicates := holiday.Dedupe(entries)
	if len(deduped) == 0 {
		return nil, apperror.NewBadRequest("tidak ada baris valid: " + strings.Join(errs, "; "))
	}
	res, err := s.upsertManual(ctx, deduped, duplicates, errs, updatedBy)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *hariLiburService) upsertManual(ctx context.Context, entries []holiday.Entry, duplicates int, errs []string, updatedBy int) (*dto.HariLiburImportResponse, error) {
	entityEntries := make([]entity.HariLiburEntry, 0, len(entries))
	for _, e := range entries {
		entityEntries = append(entityEntries, entity.HariLiburEntry{
			Tanggal: e.Tanggal,
			Nama:    e.Nama,
			Jenis:   e.Jenis,
		})
	}
	uid := updatedBy
	inserted, updated, err := s.repo.UpsertManualBatch(ctx, entityEntries, &uid)
	if err != nil {
		return nil, mapHariLiburError(err)
	}
	if errs == nil {
		errs = []string{}
	}
	return &dto.HariLiburImportResponse{
		JumlahBaru:       inserted,
		JumlahDiperbarui: updated,
		JumlahDuplikat:   duplicates,
		JumlahDiproses:   len(entries),
		Errors:           errs,
	}, nil
}

func (s *hariLiburService) ImportICS(ctx context.Context, r io.Reader, updatedBy int) (*dto.HariLiburImportResponse, error) {
	data, err := readLimitedFile(r)
	if err != nil {
		return nil, err
	}
	entries, err := holiday.ParseICS(data, s.loc())
	if err != nil {
		return nil, apperror.NewBadRequest(err.Error())
	}
	if len(entries) == 0 {
		return nil, apperror.NewBadRequest("file .ics tidak memiliki event hari libur yang valid")
	}
	deduped, duplicates := holiday.Dedupe(entries)
	return s.upsertManual(ctx, deduped, duplicates, []string{}, updatedBy)
}

func normalizeSyncYears(years []int, now time.Time) []int {
	if len(years) == 0 {
		return []int{now.Year(), now.Year() + 1}
	}
	seen := make(map[int]bool, len(years))
	out := make([]int, 0, len(years))
	for _, y := range years {
		if !seen[y] {
			seen[y] = true
			out = append(out, y)
		}
	}
	sort.Ints(out)
	return out
}

func (s *hariLiburService) fetchFeed(ctx context.Context, rawURL string) ([]holiday.Entry, error) {
	if err := holiday.ValidateFeedURL(rawURL); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, errors.New("gagal membuat request sinkronisasi")
	}
	req.Header.Set("Accept", "application/json, text/calendar, */*")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, sanitizeFeedError(err, rawURL)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > holiday.MaxImportBytes {
		return nil, errors.New("ukuran feed melebihi 5 MB")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, holiday.MaxImportBytes+1))
	if err != nil {
		return nil, sanitizeFeedError(err, rawURL)
	}
	if len(data) > holiday.MaxImportBytes {
		return nil, errors.New("ukuran feed melebihi 5 MB")
	}
	entries, err := holiday.ParseFeed(data, s.loc())
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func sanitizeFeedError(err error, rawURL string) error {
	msg := err.Error()
	if rawURL != "" {
		msg = strings.ReplaceAll(msg, rawURL, holiday.SanitizeURL(rawURL))
	}
	return errors.New(msg)
}

func groupEntries(entries []holiday.Entry, allowedYears map[int]bool) map[int][]entity.HariLiburEntry {
	deduped, _ := holiday.Dedupe(entries)
	out := make(map[int][]entity.HariLiburEntry)
	for _, e := range deduped {
		y := e.Tanggal.Year()
		if len(allowedYears) > 0 && !allowedYears[y] {
			continue
		}
		out[y] = append(out[y], entity.HariLiburEntry{Tanggal: e.Tanggal, Nama: e.Nama, Jenis: e.Jenis})
	}
	return out
}

func (s *hariLiburService) Sync(ctx context.Context, years []int, triggeredBy *int) (*dto.HariLiburSyncLogResponse, error) {
	if !s.syncMu.TryLock() {
		return nil, ErrHolidaySyncInProgress
	}
	defer s.syncMu.Unlock()

	started := s.now()
	nowLocal := started.In(s.loc())
	targetYears := normalizeSyncYears(years, nowLocal)
	log := &entity.HariLiburSyncLog{
		Status:         "failed",
		SumberURL:      holiday.SanitizeURL(s.syncURL),
		TahunTarget:    targetYears,
		DijalankanOleh: triggeredBy,
		StartedAt:      started,
	}
	finish := func(status, msg string) (*dto.HariLiburSyncLogResponse, error) {
		finished := s.now()
		log.Status = status
		log.PesanError = msg
		log.FinishedAt = &finished
		if err := s.repo.CreateSyncLog(ctx, log); err != nil {
			return nil, err
		}
		return toSyncLogResponse(log), nil
	}

	if strings.TrimSpace(s.syncURL) == "" {
		func() {
			finished := s.now()
			log.Status = "disabled"
			log.PesanError = "HOLIDAY_SYNC_URL belum dikonfigurasi"
			log.FinishedAt = &finished
			_ = s.repo.CreateSyncLog(ctx, log)
		}()
		return nil, ErrHolidaySyncDisabled
	}
	if err := holiday.ValidateFeedURL(s.syncURL); err != nil {
		_, _ = finish("failed", err.Error())
		return nil, apperror.NewBadRequest(err.Error())
	}

	type yearSuccess struct {
		year    int
		entries []entity.HariLiburEntry
	}
	var successes []yearSuccess
	var yearErrors []string
	hasPlaceholder := holiday.HasYearPlaceholder(s.syncURL)

	if hasPlaceholder {
		for _, year := range targetYears {
			rawURL := holiday.ReplaceYear(s.syncURL, year)
			parsed, err := s.fetchFeed(ctx, rawURL)
			if err != nil {
				yearErrors = append(yearErrors, fmt.Sprintf("tahun %d: %s", year, err.Error()))
				continue
			}
			grouped := groupEntries(parsed, map[int]bool{year: true})
			if len(grouped[year]) == 0 {
				yearErrors = append(yearErrors, fmt.Sprintf("tahun %d: tidak ada data libur valid", year))
				continue
			}
			successes = append(successes, yearSuccess{year: year, entries: grouped[year]})
		}
	} else {
		parsed, err := s.fetchFeed(ctx, s.syncURL)
		if err != nil {
			return finish("failed", sanitizeFeedError(err, s.syncURL).Error())
		}
		allowed := make(map[int]bool, len(targetYears))
		for _, y := range targetYears {
			allowed[y] = true
		}
		grouped := groupEntries(parsed, allowed)
		total := 0
		for _, y := range targetYears {
			if len(grouped[y]) > 0 {
				successes = append(successes, yearSuccess{year: y, entries: grouped[y]})
				total += len(grouped[y])
			}
		}
		if total == 0 {
			return finish("failed", "tidak ada data libur valid untuk tahun target")
		}
	}

	if len(successes) > 0 {
		var allEntries []entity.HariLiburEntry
		var appliedYears []int
		for _, succ := range successes {
			allEntries = append(allEntries, succ.entries...)
			appliedYears = append(appliedYears, succ.year)
		}
		stats, err := s.repo.ApplySync(ctx, allEntries, appliedYears, triggeredBy)
		if err != nil {
			_, _ = finish("failed", "gagal menyimpan hasil sinkronisasi: "+err.Error())
			return nil, err
		}
		log.JumlahBaru = stats.Baru
		log.JumlahDiperbarui = stats.Diperbarui
		log.JumlahDinonaktifkan = stats.Dinonaktifkan
		log.JumlahDilewatiManual = stats.DilewatiManual
	}

	if len(yearErrors) > 0 {
		return finish("failed", strings.Join(yearErrors, "; "))
	}
	if len(successes) == 0 {
		return finish("failed", "tidak ada tahun yang berhasil disinkronkan")
	}
	return finish("success", "")
}

// StartHolidayScheduler menjalankan auto-sync startup dan scheduler berkala.
func StartHolidayScheduler(ctx context.Context, svc HariLiburService, configured bool, interval time.Duration) {
	if !configured || interval <= 0 {
		return
	}
	go func() {
		runOnce := func() {
			status, err := svc.Status(ctx)
			if err != nil {
				slog.Warn("holiday sync: gagal memeriksa status", "error", err)
				return
			}
			if status.JumlahAktifTahunBerjalan == 0 || status.JumlahAktifTahunDepan == 0 {
				res, err := svc.Sync(ctx, nil, nil)
				if err != nil {
					if !errors.Is(err, ErrHolidaySyncInProgress) {
						slog.Warn("holiday sync startup gagal", "error", err)
					}
					return
				}
				slog.Info("holiday sync startup selesai", "status", res.Status, "baru", res.JumlahBaru)
			}
		}
		runOnce()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				res, err := svc.Sync(ctx, nil, nil)
				if err != nil {
					if !errors.Is(err, ErrHolidaySyncInProgress) {
						slog.Warn("holiday sync berkala gagal", "error", err)
					}
					continue
				}
				slog.Info("holiday sync berkala selesai", "status", res.Status, "baru", res.JumlahBaru)
			}
		}
	}()
}
