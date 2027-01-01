package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dokumen"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/platform/converter"
	"si-pesona-backend/internal/repository"
	excelutil "si-pesona-backend/internal/service/excel"
	"si-pesona-backend/internal/utils/nomorurut"
	"si-pesona-backend/internal/utils/tanggalwita"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/xuri/excelize/v2"
)

type SuratTugasActor struct {
	UserID    int
	PegawaiID int
	Role      string
}

func (a SuratTugasActor) CanManage() bool {
	return a.Role == "admin" || a.Role == "operator"
}

func (a SuratTugasActor) CanRead() bool {
	return a.CanManage() || a.Role == "pimpinan"
}

func (a SuratTugasActor) CanCreateDraft() bool {
	return a.CanManage() || a.Role == "pegawai"
}

type SuratTugasService interface {
	List(ctx context.Context, filter repository.SuratTugasFilter, page, limit int, actor SuratTugasActor) (*dto.SuratTugasListResponse, error)
	GetByID(ctx context.Context, id int64, actor SuratTugasActor) (*dto.SuratTugasResponse, error)
	Create(ctx context.Context, req *dto.SuratTugasRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error)
	Update(ctx context.Context, id int64, req *dto.SuratTugasRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error)
	Delete(ctx context.Context, id int64, actor SuratTugasActor) error
	Submit(ctx context.Context, id int64, req *dto.SubmitDokumenRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error)
	ReturnToDraft(ctx context.Context, id int64, req *dto.ReturnDokumenRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error)
	Publish(ctx context.Context, id int64, req *dto.PublishNomorSuratRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error)
	Cancel(ctx context.Context, id int64, req *dto.BatalDokumenRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error)
	NextNomor(ctx context.Context, tanggal time.Time, tahun int) (*dto.NextNomorSuratTugasResponse, error)
	Defaults(ctx context.Context, pegawaiID int) (*dto.SuratTugasDefaultsResponse, error)
	Cetak(ctx context.Context, id int64, format string, actor SuratTugasActor) (*bytes.Buffer, string, error)
	Export(ctx context.Context, filter repository.SuratTugasFilter, actor SuratTugasActor) (*excelize.File, string, error)
}

type suratTugasService struct {
	repo        repository.SuratTugasRepository
	pegawaiRepo repository.PegawaiRepository
	instansi    InstansiProvider
	converter   converter.Converter
}

type SuratTugasOption func(*suratTugasService)

func WithSuratTugasConverter(c converter.Converter) SuratTugasOption {
	return func(s *suratTugasService) { s.converter = c }
}

func NewSuratTugasService(
	repo repository.SuratTugasRepository,
	pegawaiRepo repository.PegawaiRepository,
	instansi InstansiProvider,
	opts ...SuratTugasOption,
) SuratTugasService {
	s := &suratTugasService{repo: repo, pegawaiRepo: pegawaiRepo, instansi: instansi}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func mapSuratTugasError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.ErrNotFound
	}
	if errors.Is(err, repository.ErrInvalidNomorSuratState) {
		return apperror.NewConflict("status surat tugas tidak mengizinkan aksi ini")
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return apperror.NewConflict("nomor surat atau nomor urut sudah digunakan pada tahun tersebut")
		case "23514":
			return apperror.NewBadRequest("tanggal selesai tidak boleh lebih awal dari tanggal mulai")
		case "23503":
			return apperror.NewBadRequest("data referensi tidak valid")
		}
	}
	return err
}

func suratTugasDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func suratTugasDateTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func toSuratTugasResponse(st *entity.SuratTugas) *dto.SuratTugasResponse {
	peserta := make([]dto.SuratTugasPesertaResponse, 0, len(st.Peserta))
	for _, p := range st.Peserta {
		peserta = append(peserta, dto.SuratTugasPesertaResponse{
			ID:               p.ID,
			PegawaiID:        p.PegawaiID,
			Nama:             p.Nama,
			NamaPanggilan:    p.NamaPanggilan,
			SatuanKerjaAlias: p.SatuanKerjaAlias,
			SatuanKerjaNama:  p.SatuanKerjaNama,
			NIP:              p.NIP,
			Jabatan:          p.Jabatan,
			PangkatGolongan:  p.PangkatGolongan,
			Urutan:           p.Urutan,
		})
	}
	nomor := ""
	if st.NomorSurat != nil {
		nomor = normalizeNomorSPT(*st.NomorSurat)
	}
	pengaju := ""
	if st.PengajuNama != nil {
		pengaju = *st.PengajuNama
	}
	pangkat := ""
	if st.PenandatanganPangkat != nil {
		pangkat = *st.PenandatanganPangkat
	}
	dasar := append([]string{}, st.Dasar...)
	untukItems := append([]string{}, st.UntukItems...)
	if len(untukItems) == 0 && strings.TrimSpace(st.Untuk) != "" {
		untukItems = []string{strings.TrimSpace(st.Untuk)}
	}
	untuk := st.Untuk
	if strings.TrimSpace(untuk) == "" && len(untukItems) > 0 {
		untuk = strings.Join(untukItems, "; ")
	}
	paraf := append([]string{}, st.ParafHierarki...)
	formatted := ""
	if st.NomorUrut != nil {
		formatted = nomorurut.Format(*st.NomorUrut)
	}
	return &dto.SuratTugasResponse{
		ID:                   st.ID,
		NomorSuratID:         st.NomorSuratID,
		Status:               st.Status,
		AlasanBatal:          st.AlasanBatal,
		AlasanAudit:          st.AlasanAudit,
		SubmittedAt:          formatOptionalTime(st.SubmittedAt),
		SubmittedBy:          st.SubmittedBy,
		CatatanRevisi:        st.CatatanRevisi,
		PublishedAt:          formatOptionalTime(st.PublishedAt),
		PublishedBy:          st.PublishedBy,
		NomorUrutFormatted:   formatted,
		TahunSurat:           st.TahunSurat,
		KodeKlasifikasiSPT:   st.KodeKlasifikasiSPT,
		NomorUrut:            st.NomorUrut,
		NomorSurat:           nomor,
		TanggalSurat:         suratTugasDate(st.TanggalSurat),
		Perihal:              st.Perihal,
		Dasar:                dasar,
		Untuk:                untuk,
		UntukItems:           untukItems,
		TujuanDaerah:         st.TujuanDaerah,
		TempatTujuan:         st.TempatTujuan,
		TanggalMulai:         suratTugasDate(st.TanggalMulai),
		TanggalSelesai:       suratTugasDate(st.TanggalSelesai),
		PengajuPegawaiID:     st.PengajuPegawaiID,
		PengajuNama:          pengaju,
		PengajuNIP:           st.PengajuNIP,
		DitetapkanDi:         st.DitetapkanDi,
		PenandatanganLabel:   st.PenandatanganLabel,
		PenandatanganNama:    st.PenandatanganNama,
		PenandatanganPangkat: pangkat,
		PenandatanganNIP:     st.PenandatanganNIP,
		ParafHierarki:        paraf,
		Peserta:              peserta,
		CreatedBy:            st.CreatedBy,
		UpdatedBy:            st.UpdatedBy,
		CreatedAt:            suratTugasDateTime(st.CreatedAt),
		UpdatedAt:            suratTugasDateTime(st.UpdatedAt),
	}
}

func (s *suratTugasService) getInstansi(ctx context.Context) (*entity.PengaturanInstansi, error) {
	if s.instansi == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	inst, err := s.instansi.GetEntity(ctx)
	if err != nil {
		if errors.Is(err, apperror.ErrNotFound) || errors.Is(err, pgx.ErrNoRows) {
			return &entity.PengaturanInstansi{}, nil
		}
		return nil, err
	}
	if inst == nil {
		return &entity.PengaturanInstansi{}, nil
	}
	return inst, nil
}

func sptNomorAwal(inst *entity.PengaturanInstansi) int {
	if inst != nil && inst.SPTNomorAwal != nil && *inst.SPTNomorAwal > 0 {
		return *inst.SPTNomorAwal
	}
	return 1
}

func formatNomorSPTDenganKlasifikasi(inst *entity.PengaturanInstansi, klasifikasi string, urut, tahun int) string {
	instansiKode := ""
	if inst != nil {
		instansiKode = strings.ToUpper(strings.TrimSpace(inst.KodeInstansiSurat))
	}
	return formatNomorSuratDariKode(strings.TrimSpace(klasifikasi), instansiKode, nomorurut.Format(urut), tahun)
}

func formatNomorSPT(inst *entity.PengaturanInstansi, urut, tahun int) string {
	klas := ""
	if inst != nil {
		klas = strings.TrimSpace(inst.KodeKlasifikasiSPT)
	}
	return formatNomorSPTDenganKlasifikasi(inst, klas, urut, tahun)
}

func parseTanggalWajib(value, label string) (time.Time, error) {
	t, err := tanggalwita.ParseDate(strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, apperror.NewBadRequest(label + " harus berformat YYYY-MM-DD")
	}
	return t, nil
}

func (s *suratTugasService) List(
	ctx context.Context,
	filter repository.SuratTugasFilter,
	page, limit int,
	actor SuratTugasActor,
) (*dto.SuratTugasListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	if !actor.CanRead() {
		if actor.PegawaiID <= 0 && actor.UserID <= 0 {
			return nil, apperror.ErrForbidden
		}
		filter.VisibleUserID = actor.UserID
		filter.VisiblePegawaiID = actor.PegawaiID
	}
	filter.IncludeBatal = true
	filter.IncludeDraft = true
	filter.Limit = limit
	filter.Offset = (page - 1) * limit
	list, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	data := make([]dto.SuratTugasResponse, 0, len(list))
	for _, st := range list {
		data = append(data, *toSuratTugasResponse(st))
	}
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.SuratTugasListResponse{
		Data: data,
		Pagination: dto.Pagination{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

func (s *suratTugasService) GetByID(ctx context.Context, id int64, actor SuratTugasActor) (*dto.SuratTugasResponse, error) {
	st, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	if err := ensureSuratTugasAccess(st, actor); err != nil {
		return nil, err
	}
	return toSuratTugasResponse(st), nil
}

func ensureSuratTugasAccess(st *entity.SuratTugas, actor SuratTugasActor) error {
	if actor.CanRead() {
		return nil
	}
	if st.CreatedBy != nil && actor.UserID > 0 && *st.CreatedBy == actor.UserID {
		return nil
	}
	if st.PengajuPegawaiID != nil && actor.PegawaiID > 0 && *st.PengajuPegawaiID == actor.PegawaiID {
		return nil
	}
	if actor.PegawaiID <= 0 {
		return apperror.ErrForbidden
	}
	for _, p := range st.Peserta {
		if p.PegawaiID != nil && *p.PegawaiID == actor.PegawaiID {
			return nil
		}
	}
	return apperror.ErrForbidden
}

func validateSuratTugasRequest(req *dto.SuratTugasRequest) (
	tanggalSurat, tanggalMulai, tanggalSelesai time.Time,
	dasar []string,
	err error,
) {
	tanggalSurat, err = parseTanggalWajib(req.TanggalSurat, "tanggal_surat")
	if err != nil {
		return
	}
	tanggalMulai, err = parseTanggalWajib(req.TanggalMulai, "tanggal_mulai")
	if err != nil {
		return
	}
	tanggalSelesai, err = parseTanggalWajib(req.TanggalSelesai, "tanggal_selesai")
	if err != nil {
		return
	}
	if tanggalSelesai.Before(tanggalMulai) {
		err = apperror.NewBadRequest("tanggal_selesai tidak boleh lebih awal dari tanggal_mulai")
		return
	}
	if strings.TrimSpace(req.Perihal) == "" {
		err = apperror.NewBadRequest("perihal wajib diisi")
		return
	}
	if strings.TrimSpace(req.TujuanDaerah) == "" {
		err = apperror.NewBadRequest("tujuan daerah wajib diisi")
		return
	}
	if strings.TrimSpace(req.TempatTujuan) == "" {
		err = apperror.NewBadRequest("tempat tujuan wajib diisi")
		return
	}
	if len(req.Peserta) == 0 {
		err = apperror.NewBadRequest("minimal satu peserta wajib dipilih")
		return
	}
	if len(req.Peserta) > 100 {
		err = apperror.NewBadRequest("maksimal 100 peserta per surat tugas")
		return
	}
	dasar = make([]string, 0, len(req.Dasar))
	for _, item := range req.Dasar {
		v := strings.TrimSpace(item)
		if v == "" {
			continue
		}
		if len([]rune(v)) > 2000 {
			err = apperror.NewBadRequest("setiap poin dasar maksimal 2000 karakter")
			return
		}
		dasar = append(dasar, v)
	}
	if len(dasar) > 50 {
		err = apperror.NewBadRequest("maksimal 50 poin dasar")
		return
	}
	return
}

func formatNamaPegawaiLengkap(p *entity.PegawaiLengkap) string {
	parts := make([]string, 0, 3)
	if v := strings.TrimSpace(p.GelarDepan); v != "" {
		parts = append(parts, v)
	}
	parts = append(parts, strings.TrimSpace(p.Nama))
	if v := strings.TrimSpace(p.GelarBelakang); v != "" {
		parts = append(parts, v)
	}
	return strings.Join(parts, " ")
}

func formatBidangPegawai(p *entity.PegawaiLengkap) string {
	if p == nil {
		return ""
	}
	jabatan := strings.ToLower(strings.TrimSpace(p.JabatanNama))
	if strings.HasPrefix(jabatan, "kepala dinas") {
		return "KADIS"
	}
	bidang := strings.TrimSpace(p.SatuanKerjaAlias)
	if bidang == "" {
		bidang = strings.TrimSpace(p.SatuanKerjaNama)
	}
	return bidang
}

func formatNamaPanggilanBidang(p *entity.PegawaiLengkap) string {
	if p == nil {
		return ""
	}
	nama := strings.TrimSpace(p.NamaPanggilan)
	if nama == "" {
		nama = strings.TrimSpace(p.Nama)
	}
	bidang := formatBidangPegawai(p)
	if bidang != "" {
		return nama + " (" + bidang + ")"
	}
	return nama
}

func gabungPangkatGolongan(p *entity.PegawaiLengkap) *string {
	pangkat := strings.TrimSpace(p.GolonganPangkat)
	kode := strings.TrimSpace(p.GolonganKodeRuang)
	value := ""
	switch {
	case pangkat != "" && kode != "":
		value = pangkat + " / " + kode
	case pangkat != "":
		value = pangkat
	case kode != "":
		value = kode
	}
	if value == "" {
		return nil
	}
	return &value
}

type pesertaTersimpan struct {
	peserta entity.SuratTugasPeserta
	lengkap *entity.PegawaiLengkap
}

func (s *suratTugasService) resolvePeserta(ctx context.Context, reqs []dto.SuratTugasPesertaRequest) ([]pesertaTersimpan, error) {
	seen := map[int]bool{}
	out := make([]pesertaTersimpan, 0, len(reqs))
	for i, req := range reqs {
		if req.PegawaiID <= 0 {
			return nil, apperror.NewBadRequest("pegawai_id peserta tidak valid")
		}
		if seen[req.PegawaiID] {
			return nil, apperror.NewBadRequest("pegawai yang sama tidak boleh dipilih lebih dari sekali")
		}
		seen[req.PegawaiID] = true
		lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, req.PegawaiID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, apperror.NewBadRequest(fmt.Sprintf("pegawai peserta ke-%d tidak ditemukan", i+1))
			}
			return nil, err
		}
		pid := req.PegawaiID
		out = append(out, pesertaTersimpan{
			peserta: entity.SuratTugasPeserta{
				PegawaiID:       &pid,
				Nama:            formatNamaPegawaiLengkap(lengkap),
				NIP:             strings.TrimSpace(lengkap.NIP),
				Jabatan:         strings.TrimSpace(lengkap.JabatanNama),
				PangkatGolongan: gabungPangkatGolongan(lengkap),
				Urutan:          i + 1,
			},
			lengkap: lengkap,
		})
	}
	return out, nil
}

type sptPejabatInfo struct {
	Jabatan string
	Nama    string
	NIP     string
}

func (s *suratTugasService) cariPejabatEselon(ctx context.Context, satkerID int64, tingkat int, excludeID int) *sptPejabatInfo {
	if satkerID <= 0 || tingkat <= 0 {
		return nil
	}
	p, err := s.pegawaiRepo.FindPejabatByEselon(ctx, satkerID, tingkat, excludeID)
	if err != nil || p == nil {
		return nil
	}
	lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, p.ID)
	if err != nil || lengkap == nil {
		return nil
	}
	jabatan := strings.TrimSpace(lengkap.JabatanNama)
	if jabatan == "" {
		return nil
	}
	return &sptPejabatInfo{
		Jabatan: jabatan,
		Nama:    strings.TrimSpace(lengkap.Nama),
		NIP:     strings.TrimSpace(lengkap.NIP),
	}
}

func digitsOnly(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *suratTugasService) isPenandatanganSama(info *sptPejabatInfo, signerNIP, signerNama string) bool {
	if info == nil {
		return false
	}
	if nip := digitsOnly(signerNIP); nip != "" && nip == digitsOnly(info.NIP) {
		return true
	}
	if nama := strings.TrimSpace(signerNama); nama != "" &&
		strings.EqualFold(strings.TrimSpace(info.Nama), nama) {
		return true
	}
	return false
}

// resolveParafHierarkiDefault menyusun hierarki paraf dari unit peserta pertama:
// pejabat yang lebih tinggi di atas, pejabat peserta (unit pengaju) dipertahankan,
// dan pejabat yang sama dengan penandatangan tidak diduplikasi secara otomatis.
func (s *suratTugasService) resolveParafHierarkiDefault(
	ctx context.Context,
	p *entity.PegawaiLengkap,
	signerNIP, signerNama string,
) []string {
	if p == nil || p.SatuanKerjaID <= 0 {
		return []string{}
	}
	selfID, parentID, rootID, err := s.pegawaiRepo.FindSatkerHierarchy(ctx, int64(p.SatuanKerjaID))
	if err != nil || selfID <= 0 {
		return []string{}
	}
	out := make([]string, 0, 3)
	seen := map[string]bool{}
	add := func(info *sptPejabatInfo) {
		if info == nil {
			return
		}
		jabatan := strings.TrimSpace(info.Jabatan)
		if jabatan == "" || s.isPenandatanganSama(info, signerNIP, signerNama) {
			return
		}
		key := strings.ToLower(jabatan)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, jabatan)
	}
	own := &sptPejabatInfo{
		Jabatan: strings.TrimSpace(p.JabatanNama),
		Nama:    strings.TrimSpace(p.Nama),
		NIP:     strings.TrimSpace(p.NIP),
	}

	switch p.EselonTingkat {
	case 1:
		add(own)
	case 2:
		add(s.cariPejabatEselon(ctx, rootID, 1, p.ID))
		add(own)
	case 3:
		add(s.cariPejabatEselon(ctx, parentID, 2, p.ID))
		if len(out) == 0 {
			add(s.cariPejabatEselon(ctx, selfID, 2, p.ID))
		}
		add(own)
	default:
		atasan1 := s.cariPejabatEselon(ctx, selfID, 3, p.ID)
		if atasan1 == nil {
			atasan1 = s.cariPejabatEselon(ctx, selfID, 2, p.ID)
		}
		atasan2 := s.cariPejabatEselon(ctx, parentID, 2, p.ID)
		add(atasan2)
		add(atasan1)
	}
	return out
}

func sanitizeStringList(values []string, maxItem int) ([]string, error) {
	out := make([]string, 0, len(values))
	for _, value := range values {
		v := strings.TrimSpace(value)
		if v == "" {
			continue
		}
		if maxItem > 0 && len([]rune(v)) > maxItem {
			return nil, apperror.NewBadRequest(fmt.Sprintf("setiap baris maksimal %d karakter", maxItem))
		}
		out = append(out, v)
	}
	return out, nil
}

// normalizeUntukRequest menerima format baru (untuk_items) dan tetap
// mendukung payload lama (untuk berupa satu string).
func normalizeUntukRequest(legacy string, items []string) ([]string, string, error) {
	const maxPoinUntuk = 50
	out := make([]string, 0, len(items)+1)
	for _, item := range items {
		v := strings.TrimSpace(item)
		if v == "" {
			continue
		}
		if len([]rune(v)) > 5000 {
			return nil, "", apperror.NewBadRequest("setiap poin untuk maksimal 5000 karakter")
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		if v := strings.TrimSpace(legacy); v != "" {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return nil, "", apperror.NewBadRequest("uraian untuk wajib diisi")
	}
	if len(out) > maxPoinUntuk {
		return nil, "", apperror.NewBadRequest("maksimal 50 poin untuk")
	}
	return out, strings.Join(out, "; "), nil
}

func normalizeNomorSPT(nomor string) string {
	parts := strings.Split(strings.TrimSpace(nomor), "/")
	if len(parts) >= 4 {
		parts[2] = strings.ToUpper(strings.TrimSpace(parts[2]))
		return strings.Join(parts, "/")
	}
	isDigits := func(v string) bool {
		if v == "" {
			return false
		}
		for _, r := range v {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	}
	if len(parts) == 3 && isDigits(strings.TrimSpace(parts[0])) &&
		isDigits(strings.TrimSpace(parts[2])) && !isDigits(strings.TrimSpace(parts[1])) {
		parts[1] = strings.ToUpper(strings.TrimSpace(parts[1]))
		return strings.Join(parts, "/")
	}
	return strings.TrimSpace(nomor)
}

func formatNamaPegawaiPengaju(p *entity.PegawaiLengkap) string {
	return formatNamaPegawaiLengkap(p)
}

func firstPesertaID(peserta []entity.SuratTugasPeserta) *int {
	if len(peserta) == 0 || peserta[0].PegawaiID == nil {
		return nil
	}
	id := *peserta[0].PegawaiID
	return &id
}

func pesertaPertamaBerubah(lama, baru []entity.SuratTugasPeserta) bool {
	if len(lama) == 0 && len(baru) > 0 {
		return true
	}
	if len(lama) > 0 && len(baru) == 0 {
		return true
	}
	idLama := firstPesertaID(lama)
	idBaru := firstPesertaID(baru)
	if idLama == nil || idBaru == nil {
		if idLama == nil && idBaru == nil && len(lama) > 0 && len(baru) > 0 {
			return strings.TrimSpace(lama[0].NIP) != strings.TrimSpace(baru[0].NIP)
		}
		return idLama != idBaru
	}
	return *idLama != *idBaru
}

func (s *suratTugasService) buildEntity(
	ctx context.Context,
	req *dto.SuratTugasRequest,
	inst *entity.PengaturanInstansi,
	actor SuratTugasActor,
	existing *entity.SuratTugas,
) (*entity.SuratTugas, repository.SuratTugasCreateOptions, error) {
	if !actor.CanCreateDraft() {
		return nil, repository.SuratTugasCreateOptions{}, apperror.ErrForbidden
	}
	tanggalSurat, tanggalMulai, tanggalSelesai, dasar, err := validateSuratTugasRequest(req)
	if err != nil {
		return nil, repository.SuratTugasCreateOptions{}, err
	}
	untukItems, untukSummary, err := normalizeUntukRequest(req.Untuk, req.UntukItems)
	if err != nil {
		return nil, repository.SuratTugasCreateOptions{}, err
	}
	pesertaRaw, err := s.resolvePeserta(ctx, req.Peserta)
	if err != nil {
		return nil, repository.SuratTugasCreateOptions{}, err
	}
	peserta := make([]entity.SuratTugasPeserta, 0, len(pesertaRaw))
	for _, p := range pesertaRaw {
		peserta = append(peserta, p.peserta)
	}

	// Data penandatangan/paraf otomatis; pada edit, snapshot lama dipertahankan
	// kecuali peserta pertama berubah (paraf dihitung ulang) atau override API diberikan.
	var ditetapkanDi, label, nama, nip string
	var pangkatPtr *string
	valueOrDefault := func(v *string, def string) string {
		if v == nil {
			return strings.TrimSpace(def)
		}
		return strings.TrimSpace(*v)
	}
	if existing != nil {
		ditetapkanDi = existing.DitetapkanDi
		label = existing.PenandatanganLabel
		nama = existing.PenandatanganNama
		nip = existing.PenandatanganNIP
		if existing.PenandatanganPangkat != nil {
			v := *existing.PenandatanganPangkat
			pangkatPtr = &v
		}
		if req.DitetapkanDi != nil {
			ditetapkanDi = strings.TrimSpace(*req.DitetapkanDi)
		}
		if req.PenandatanganLabel != nil {
			label = strings.TrimSpace(*req.PenandatanganLabel)
		}
		if req.PenandatanganNama != nil {
			nama = strings.TrimSpace(*req.PenandatanganNama)
		}
		if req.PenandatanganNIP != nil {
			nip = strings.TrimSpace(*req.PenandatanganNIP)
		}
		if req.PenandatanganPangkat != nil {
			v := strings.TrimSpace(*req.PenandatanganPangkat)
			if v != "" {
				pangkatPtr = &v
			} else {
				pangkatPtr = nil
			}
		}
	} else {
		ditetapkanDi = valueOrDefault(req.DitetapkanDi, inst.SPTDitetapkanDi)
		label = valueOrDefault(req.PenandatanganLabel, inst.SPTPenandatanganLabel)
		nama = valueOrDefault(req.PenandatanganNama, inst.SPTPenandatanganNama)
		nip = valueOrDefault(req.PenandatanganNIP, inst.SPTPenandatanganNIP)
		pangkat := valueOrDefault(req.PenandatanganPangkat, inst.SPTPenandatanganPangkat)
		if pangkat != "" {
			pangkatPtr = &pangkat
		}
	}

	paraf := []string{}
	if req.ParafHierarki != nil {
		paraf, err = sanitizeStringList(*req.ParafHierarki, 300)
		if err != nil {
			return nil, repository.SuratTugasCreateOptions{}, err
		}
	} else if existing != nil && !pesertaPertamaBerubah(existing.Peserta, peserta) {
		paraf = append([]string{}, existing.ParafHierarki...)
	} else {
		paraf = s.resolveParafHierarkiDefault(ctx, pesertaRaw[0].lengkap, nip, nama)
	}

	// Pengaju / penanggung jawab: snapshot pegawai terpilih; fallback nama lama untuk data legacy.
	var pengajuID *int
	var pengajuNama *string
	pengajuNIP := ""
	if req.PengajuPegawaiID != nil {
		lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, *req.PengajuPegawaiID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, repository.SuratTugasCreateOptions{}, apperror.NewBadRequest("pegawai pengaju/penanggung jawab tidak ditemukan")
			}
			return nil, repository.SuratTugasCreateOptions{}, err
		}
		id := *req.PengajuPegawaiID
		pengajuID = &id
		n := formatNamaPegawaiPengaju(lengkap)
		pengajuNama = &n
		pengajuNIP = strings.TrimSpace(lengkap.NIP)
	} else if req.PengajuNama != nil {
		if v := strings.TrimSpace(*req.PengajuNama); v != "" {
			pengajuNama = &v
		}
	} else if existing != nil {
		if existing.PengajuPegawaiID != nil {
			id := *existing.PengajuPegawaiID
			pengajuID = &id
		}
		if existing.PengajuNama != nil {
			v := *existing.PengajuNama
			pengajuNama = &v
		}
		pengajuNIP = existing.PengajuNIP
	}

	tahun := tanggalwita.Normalize(tanggalSurat).Year()
	if tahun < 1900 || tahun > 2200 {
		return nil, repository.SuratTugasCreateOptions{}, apperror.NewBadRequest("tahun surat harus antara 1900 dan 2200")
	}

	kodeKlasifikasi := strings.TrimSpace(inst.KodeKlasifikasiSPT)
	if existing != nil {
		kodeKlasifikasi = existing.KodeKlasifikasiSPT
	}
	if req.KodeKlasifikasiSPT != nil {
		kodeKlasifikasi = strings.TrimSpace(*req.KodeKlasifikasiSPT)
	}

	var nomorSuratID *int64
	if existing != nil {
		nomorSuratID = existing.NomorSuratID
	}
	st := &entity.SuratTugas{
		NomorSuratID:         nomorSuratID,
		Status:               "draft",
		AlasanAudit:          strings.TrimSpace(req.AlasanAudit),
		TahunSurat:           tahun,
		KodeKlasifikasiSPT:   kodeKlasifikasi,
		TanggalSurat:         tanggalSurat,
		Perihal:              strings.TrimSpace(req.Perihal),
		Dasar:                dasar,
		Untuk:                untukSummary,
		UntukItems:           untukItems,
		TujuanDaerah:         strings.TrimSpace(req.TujuanDaerah),
		TempatTujuan:         strings.TrimSpace(req.TempatTujuan),
		TanggalMulai:         tanggalMulai,
		TanggalSelesai:       tanggalSelesai,
		PengajuPegawaiID:     pengajuID,
		PengajuNama:          pengajuNama,
		PengajuNIP:           pengajuNIP,
		DitetapkanDi:         ditetapkanDi,
		PenandatanganLabel:   label,
		PenandatanganNama:    nama,
		PenandatanganPangkat: pangkatPtr,
		PenandatanganNIP:     nip,
		ParafHierarki:        paraf,
		Peserta:              peserta,
	}
	opts := repository.SuratTugasCreateOptions{
		NomorAwal:           sptNomorAwal(inst),
		IntegrasiNomorSurat: true,
		KodeInstansi:        strings.ToUpper(strings.TrimSpace(inst.KodeInstansiSurat)),
	}
	if existing != nil {
		st.Status = existing.Status
		st.NomorUrut = existing.NomorUrut
		st.NomorSurat = existing.NomorSurat
		st.SubmittedAt = existing.SubmittedAt
		st.SubmittedBy = existing.SubmittedBy
		st.CatatanRevisi = existing.CatatanRevisi
		st.PublishedAt = existing.PublishedAt
		st.PublishedBy = existing.PublishedBy
		if st.AlasanAudit == "" {
			st.AlasanAudit = existing.AlasanAudit
		}
	}
	return st, opts, nil
}

func (s *suratTugasService) Create(ctx context.Context, req *dto.SuratTugasRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error) {
	if !actor.CanCreateDraft() {
		return nil, apperror.ErrForbidden
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	st, opts, err := s.buildEntity(ctx, req, inst, actor, nil)
	if err != nil {
		return nil, err
	}
	if actor.UserID > 0 {
		uid := actor.UserID
		st.CreatedBy = &uid
		st.UpdatedBy = &uid
	}
	if err := s.repo.Create(ctx, st, opts); err != nil {
		return nil, mapSuratTugasError(err)
	}
	return s.GetByID(ctx, st.ID, actor)
}

func (s *suratTugasService) Update(ctx context.Context, id int64, req *dto.SuratTugasRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error) {
	if !actor.CanCreateDraft() {
		return nil, apperror.ErrForbidden
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	if existing.Status == "batal" {
		return nil, apperror.NewConflict("surat tugas yang dibatalkan tidak dapat diubah")
	}
	if existing.SubmittedAt != nil {
		return nil, apperror.NewConflict("draft yang sudah diajukan terkunci; minta operator mengembalikan ke draft")
	}
	if isPegawai(actor.Role) {
		if existing.Status != "draft" || existing.CreatedBy == nil || *existing.CreatedBy != actor.UserID {
			return nil, apperror.ErrForbidden
		}
	}
	if !actor.CanManage() && existing.Status != "draft" {
		return nil, apperror.ErrForbidden
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	st, opts, err := s.buildEntity(ctx, req, inst, actor, existing)
	if err != nil {
		return nil, err
	}
	if existing.Status == "terbit" {
		tanggalLama, _ := tanggalwita.ParseDate(existing.TanggalSurat.Format("2006-01-02"))
		if !tanggalwita.Equal(tanggalLama, st.TanggalSurat) ||
			st.TahunSurat != existing.TahunSurat ||
			st.KodeKlasifikasiSPT != existing.KodeKlasifikasiSPT {
			return nil, apperror.NewBadRequest("tanggal surat, tahun, dan kode klasifikasi terkunci setelah terbit")
		}
	}
	st.ID = id
	if actor.UserID > 0 {
		uid := actor.UserID
		st.UpdatedBy = &uid
	}
	opts.ExcludeID = id
	if err := s.repo.Update(ctx, st, opts); err != nil {
		return nil, mapSuratTugasError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *suratTugasService) Delete(ctx context.Context, id int64, actor SuratTugasActor) error {
	if !actor.CanCreateDraft() {
		return apperror.ErrForbidden
	}
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return mapSuratTugasError(err)
	}
	if existing.Status != "draft" {
		return apperror.NewConflict("hanya surat tugas draft yang dapat dihapus")
	}
	if existing.SubmittedAt != nil {
		return apperror.NewConflict("draft yang sudah diajukan tidak dapat dihapus")
	}
	if isPegawai(actor.Role) && (existing.CreatedBy == nil || *existing.CreatedBy != actor.UserID) {
		return apperror.ErrForbidden
	}
	if lr, ok := s.repo.(interface {
		HasActiveSppd(context.Context, int64) (bool, error)
	}); ok {
		active, err := lr.HasActiveSppd(ctx, id)
		if err != nil {
			return err
		}
		if active {
			return apperror.NewConflict("surat tugas masih memiliki SPPD aktif")
		}
	}
	if err := s.repo.SoftDelete(ctx, id, actor.UserID); err != nil {
		return mapSuratTugasError(err)
	}
	return nil
}

func (s *suratTugasService) Submit(ctx context.Context, id int64, req *dto.SubmitDokumenRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error) {
	if !actor.CanCreateDraft() {
		return nil, apperror.ErrForbidden
	}
	st, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	if st.Status != "draft" {
		return nil, apperror.NewConflict("hanya draft yang dapat diajukan")
	}
	if st.SubmittedAt != nil {
		return nil, apperror.NewConflict("draft sudah diajukan")
	}
	if isPegawai(actor.Role) && (st.CreatedBy == nil || *st.CreatedBy != actor.UserID) {
		return nil, apperror.ErrForbidden
	}
	alasan := strings.TrimSpace(st.AlasanAudit)
	if req != nil && strings.TrimSpace(req.AlasanAudit) != "" {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	decision := EvaluateTemporal(st.TanggalSurat, &st.TanggalMulai)
	if decision.NeedsAuditReason() && alasan == "" {
		return nil, apperror.NewBadRequest("alasan_audit wajib diisi untuk backdate atau penugasan susulan")
	}
	lr, ok := s.repo.(interface {
		Submit(context.Context, int64, int, string) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := lr.Submit(ctx, id, actor.UserID, alasan); err != nil {
		return nil, mapSuratTugasError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *suratTugasService) ReturnToDraft(ctx context.Context, id int64, req *dto.ReturnDokumenRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	st, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	if st.Status != "draft" || st.SubmittedAt == nil {
		return nil, apperror.NewConflict("hanya draft yang sudah diajukan yang dapat dikembalikan")
	}
	catatan := ""
	if req != nil {
		catatan = strings.TrimSpace(req.CatatanRevisi)
	}
	if catatan == "" {
		return nil, apperror.NewBadRequest("catatan_revisi wajib diisi")
	}
	lr, ok := s.repo.(interface {
		ReturnToDraft(context.Context, int64, int, string) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := lr.ReturnToDraft(ctx, id, actor.UserID, catatan); err != nil {
		return nil, mapSuratTugasError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *suratTugasService) Publish(ctx context.Context, id int64, req *dto.PublishNomorSuratRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	st, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	if st.Status != "draft" {
		return nil, apperror.NewConflict("hanya surat tugas draft yang dapat diterbitkan")
	}
	alasan := strings.TrimSpace(st.AlasanAudit)
	if req != nil && strings.TrimSpace(req.AlasanAudit) != "" {
		alasan = strings.TrimSpace(req.AlasanAudit)
	}
	decision, err := validateTemporalPublish(actor.Role, st.TanggalSurat, &st.TanggalMulai, alasan)
	if err != nil {
		return nil, err
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	lr, ok := s.repo.(interface {
		Publish(context.Context, int64, int, string, bool, bool, int) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := lr.Publish(ctx, id, actor.UserID, alasan, decision.IsBackdate, decision.IsSusulan, sptNomorAwal(inst)); err != nil {
		return nil, mapSuratTugasError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *suratTugasService) Cancel(ctx context.Context, id int64, req *dto.BatalDokumenRequest, actor SuratTugasActor) (*dto.SuratTugasResponse, error) {
	if !actor.CanManage() {
		return nil, apperror.ErrForbidden
	}
	st, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	if st.Status != "terbit" {
		return nil, apperror.NewConflict("hanya surat tugas terbit yang dapat dibatalkan")
	}
	alasan := ""
	if req != nil {
		alasan = strings.TrimSpace(req.AlasanBatal)
	}
	if alasan == "" {
		return nil, apperror.NewBadRequest("alasan_batal wajib diisi")
	}
	if lr, ok := s.repo.(interface {
		HasActiveSppd(context.Context, int64) (bool, error)
	}); ok {
		active, err := lr.HasActiveSppd(ctx, id)
		if err != nil {
			return nil, err
		}
		if active {
			return nil, apperror.NewConflict("surat tugas masih memiliki SPPD aktif")
		}
	}
	lr, ok := s.repo.(interface {
		Cancel(context.Context, int64, int, string) error
	})
	if !ok {
		return nil, apperror.ErrServiceUnavailable
	}
	if err := lr.Cancel(ctx, id, actor.UserID, alasan); err != nil {
		return nil, mapSuratTugasError(err)
	}
	return s.GetByID(ctx, id, actor)
}

func (s *suratTugasService) NextNomor(ctx context.Context, tanggal time.Time, tahunInput int) (*dto.NextNomorSuratTugasResponse, error) {
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	tahun := tanggalwita.Normalize(tanggal).Year()
	if tahun < 1900 || tahun > 2200 {
		return nil, apperror.NewBadRequest("tahun surat harus antara 1900 dan 2200")
	}
	urut, err := s.repo.NextNomorUrut(ctx, tahun, sptNomorAwal(inst))
	if err != nil {
		return nil, mapSuratTugasError(err)
	}
	return &dto.NextNomorSuratTugasResponse{
		Tahun:              tahun,
		NomorUrut:          urut,
		NomorUrutFormatted: nomorurut.Format(urut),
		NomorSurat:         formatNomorSPT(inst, urut, tahun),
	}, nil
}

func (s *suratTugasService) Defaults(ctx context.Context, pegawaiID int) (*dto.SuratTugasDefaultsResponse, error) {
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, err
	}
	paraf := []string{}
	if pegawaiID > 0 {
		lengkap, err := s.pegawaiRepo.FindPegawaiLengkap(ctx, pegawaiID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, apperror.NewBadRequest("pegawai tidak ditemukan")
			}
			return nil, err
		}
		paraf = s.resolveParafHierarkiDefault(ctx, lengkap, inst.SPTPenandatanganNIP, inst.SPTPenandatanganNama)
	}
	return &dto.SuratTugasDefaultsResponse{
		DitetapkanDi:         inst.SPTDitetapkanDi,
		PenandatanganLabel:   inst.SPTPenandatanganLabel,
		PenandatanganNama:    inst.SPTPenandatanganNama,
		PenandatanganPangkat: inst.SPTPenandatanganPangkat,
		PenandatanganNIP:     inst.SPTPenandatanganNIP,
		ParafHierarki:        paraf,
	}, nil
}

func sanitizeSuratTugasFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "-", "\\", "-", ":", "-", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "", ",", "", "'", "",
	)
	cleaned := strings.ToLower(strings.TrimSpace(replacer.Replace(name)))
	fields := strings.Fields(cleaned)
	if len(fields) == 0 {
		return "dokumen"
	}
	return strings.Join(fields, "_")
}

func (s *suratTugasService) Cetak(ctx context.Context, id int64, format string, actor SuratTugasActor) (*bytes.Buffer, string, error) {
	st, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, "", mapSuratTugasError(err)
	}
	if err := ensureSuratTugasAccess(st, actor); err != nil {
		return nil, "", err
	}
	inst, err := s.getInstansi(ctx)
	if err != nil {
		return nil, "", err
	}
	var logo []byte
	if s.instansi != nil {
		if data, err := s.instansi.ReadLogo(ctx); err == nil {
			logo = data
		} else if !errors.Is(err, apperror.ErrNotFound) {
			slog.Warn("gagal membaca logo instansi untuk cetak surat tugas", "id", id, "error", err)
		}
	}
	docxBytes, err := dokumen.RenderSuratTugas(st, inst, logo)
	if err != nil {
		return nil, "", fmt.Errorf("gagal generate surat tugas: %w", err)
	}
	baseName := "surat_perintah_tugas"
	if st.NomorUrut != nil && *st.NomorUrut > 0 {
		baseName += "_" + nomorurut.Format(*st.NomorUrut)
	} else if st.NomorSurat != nil && strings.TrimSpace(*st.NomorSurat) != "" {
		baseName += "_" + sanitizeSuratTugasFilename(*st.NomorSurat)
	} else {
		baseName += fmt.Sprintf("_%d", st.ID)
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "docx"
	}
	switch format {
	case "docx":
		return bytes.NewBuffer(docxBytes), baseName + ".docx", nil
	case "pdf":
		if s.converter == nil {
			return nil, "", apperror.ErrServiceUnavailable
		}
		pdf, err := s.converter.ConvertDOCXToPDF(ctx, baseName+".docx", docxBytes)
		if err != nil {
			return nil, "", fmt.Errorf("%w: %v", apperror.ErrServiceUnavailable, err)
		}
		return bytes.NewBuffer(pdf), baseName + ".pdf", nil
	default:
		return nil, "", apperror.NewBadRequest("format harus docx atau pdf")
	}
}

func (s *suratTugasService) Export(ctx context.Context, filter repository.SuratTugasFilter, actor SuratTugasActor) (*excelize.File, string, error) {
	if !actor.CanRead() {
		return nil, "", apperror.ErrForbidden
	}
	if filter.Tahun == nil {
		t := tanggalwita.Today().Year()
		filter.Tahun = &t
	}
	filter.IncludeDraft = false
	list, err := s.repo.FindAllForExport(ctx, filter)
	if err != nil {
		return nil, "", mapSuratTugasError(err)
	}
	rows := buildSuratTugasExportRows(ctx, s.pegawaiRepo, list)
	f, err := excelutil.BuildSuratTugasExportFile(rows)
	if err != nil {
		return nil, "", err
	}
	return f, "SPT_" + strconv.Itoa(*filter.Tahun) + ".xlsx", nil
}

func buildSuratTugasExportRows(ctx context.Context, pegawaiRepo repository.PegawaiRepository, list []*entity.SuratTugas) []dto.SuratTugasExportRow {
	rows := make([]dto.SuratTugasExportRow, 0, len(list))
	pengajuCache := map[int]string{}
	for _, st := range list {
		names := make([]string, 0, len(st.Peserta))
		for _, p := range st.Peserta {
			nama := strings.TrimSpace(p.NamaPanggilan)
			if nama == "" {
				nama = p.Nama
			}
			names = append(names, nama)
		}
		pengaju := ""
		if st.PengajuNama != nil {
			pengaju = *st.PengajuNama
		}
		if st.PengajuPegawaiID != nil && *st.PengajuPegawaiID > 0 && pegawaiRepo != nil {
			id := *st.PengajuPegawaiID
			if cached, ok := pengajuCache[id]; ok {
				if cached != "" {
					pengaju = cached
				}
			} else if lengkap, err := pegawaiRepo.FindPegawaiLengkap(ctx, id); err == nil {
				formatted := formatNamaPanggilanBidang(lengkap)
				pengajuCache[id] = formatted
				if formatted != "" {
					pengaju = formatted
				}
			}
		}
		rows = append(rows, dto.SuratTugasExportRow{
			ID:           st.ID,
			Status:       st.Status,
			NomorUrut:    st.NomorUrut,
			TanggalSurat: st.TanggalSurat,
			Perihal:      st.Perihal,
			TujuanDaerah: st.TujuanDaerah,
			TanggalMulai: st.TanggalMulai,
			Peserta:      names,
			PengajuNama:  pengaju,
		})
	}
	return rows
}
