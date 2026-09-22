// internal/service/service_test.go
package service_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/dto"
	"si-pesona-backend/internal/entity"
	"si-pesona-backend/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==========================================================================
// BAGIAN 1: MOCK REPOSITORY
// ==========================================================================

// --------------------------------------------------------------------------
// Mock JenisRepository
// --------------------------------------------------------------------------
type JenisRepositoryMock struct {
	CreateCallCount   int
	FindByIDCallCount int
	FindAllCallCount  int
	UpdateCallCount   int
	DeleteCallCount   int

	CreateErr   error
	FindByIDRes *entity.Jenis
	FindByIDErr error
	FindAllRes  []*entity.Jenis
	FindAllErr  error
	UpdateErr   error
	DeleteErr   error

	LastCreateArg   *entity.Jenis
	LastUpdateArg   *entity.Jenis
	LastFindByIDArg int
	LastDeleteArg   int
}

func (m *JenisRepositoryMock) Create(ctx context.Context, jenis *entity.Jenis) error {
	m.CreateCallCount++
	m.LastCreateArg = jenis
	if m.CreateErr == nil {
		jenis.ID = 1
	}
	return m.CreateErr
}

func (m *JenisRepositoryMock) FindByID(ctx context.Context, id int) (*entity.Jenis, error) {
	m.FindByIDCallCount++
	m.LastFindByIDArg = id
	return m.FindByIDRes, m.FindByIDErr
}

func (m *JenisRepositoryMock) FindAll(ctx context.Context) ([]*entity.Jenis, error) {
	m.FindAllCallCount++
	return m.FindAllRes, m.FindAllErr
}

func (m *JenisRepositoryMock) Update(ctx context.Context, jenis *entity.Jenis) error {
	m.UpdateCallCount++
	m.LastUpdateArg = jenis
	return m.UpdateErr
}

func (m *JenisRepositoryMock) Delete(ctx context.Context, id int) error {
	m.DeleteCallCount++
	m.LastDeleteArg = id
	return m.DeleteErr
}

// --------------------------------------------------------------------------
// Mock JabatanRepository
// --------------------------------------------------------------------------
type JabatanRepositoryMock struct {
	CreateCallCount   int
	FindByIDCallCount int
	FindAllCallCount  int
	UpdateCallCount   int
	DeleteCallCount   int

	CreateErr   error
	FindByIDRes *entity.Jabatan
	FindByIDErr error
	FindAllRes  []*entity.Jabatan
	FindAllErr  error
	UpdateErr   error
	DeleteErr   error

	LastCreateArg   *entity.Jabatan
	LastUpdateArg   *entity.Jabatan
	LastFindByIDArg int
	LastDeleteArg   int
}

func (m *JabatanRepositoryMock) Create(ctx context.Context, jabatan *entity.Jabatan) error {
	m.CreateCallCount++
	m.LastCreateArg = jabatan
	if m.CreateErr == nil {
		jabatan.ID = 1
	}
	return m.CreateErr
}

func (m *JabatanRepositoryMock) FindByID(ctx context.Context, id int) (*entity.Jabatan, error) {
	m.FindByIDCallCount++
	m.LastFindByIDArg = id
	return m.FindByIDRes, m.FindByIDErr
}

func (m *JabatanRepositoryMock) FindAll(ctx context.Context) ([]*entity.Jabatan, error) {
	m.FindAllCallCount++
	return m.FindAllRes, m.FindAllErr
}

func (m *JabatanRepositoryMock) Update(ctx context.Context, jabatan *entity.Jabatan) error {
	m.UpdateCallCount++
	m.LastUpdateArg = jabatan
	return m.UpdateErr
}

func (m *JabatanRepositoryMock) Delete(ctx context.Context, id int) error {
	m.DeleteCallCount++
	m.LastDeleteArg = id
	return m.DeleteErr
}

// --------------------------------------------------------------------------
// Mock SatkerRepository
// --------------------------------------------------------------------------
type SatkerRepositoryMock struct {
	CreateCallCount   int
	FindByIDCallCount int
	FindAllCallCount  int
	UpdateCallCount   int
	DeleteCallCount   int

	CreateErr   error
	FindByIDRes *entity.SatuanKerja
	FindByIDErr error
	FindAllRes  []*entity.SatuanKerja
	FindAllErr  error
	UpdateErr   error
	DeleteErr   error

	LastCreateArg   *entity.SatuanKerja
	LastUpdateArg   *entity.SatuanKerja
	LastFindByIDArg int64
	LastDeleteArg   int64
}

func (m *SatkerRepositoryMock) Create(ctx context.Context, satker *entity.SatuanKerja) error {
	m.CreateCallCount++
	m.LastCreateArg = satker
	if m.CreateErr == nil {
		satker.ID = 1
	}
	return m.CreateErr
}

func (m *SatkerRepositoryMock) FindByID(ctx context.Context, id int64) (*entity.SatuanKerja, error) {
	m.FindByIDCallCount++
	m.LastFindByIDArg = id
	return m.FindByIDRes, m.FindByIDErr
}

func (m *SatkerRepositoryMock) FindAll(ctx context.Context) ([]*entity.SatuanKerja, error) {
	m.FindAllCallCount++
	return m.FindAllRes, m.FindAllErr
}

func (m *SatkerRepositoryMock) Update(ctx context.Context, satker *entity.SatuanKerja) error {
	m.UpdateCallCount++
	m.LastUpdateArg = satker
	return m.UpdateErr
}

func (m *SatkerRepositoryMock) Delete(ctx context.Context, id int64) error {
	m.DeleteCallCount++
	m.LastDeleteArg = id
	return m.DeleteErr
}

// ==========================================================================
// BAGIAN 2: UNIT TEST JENIS SERVICE
// ==========================================================================

func TestJenisService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Valid input", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		req := &dto.JenisRequest{NamaJenis: "Struktural"}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Struktural", res.NamaJenis)
		assert.NotZero(t, res.ID)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		req := &dto.JenisRequest{NamaJenis: "  Struktural  "}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, "Struktural", res.NamaJenis)
		assert.Equal(t, "Struktural", repo.LastCreateArg.NamaJenis)
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &JenisRepositoryMock{CreateErr: &pgconn.PgError{Code: "23505"}}
		svc := service.NewJenisService(repo)

		req := &dto.JenisRequest{NamaJenis: "Struktural"}
		res, err := svc.Create(ctx, req)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		repo := &JenisRepositoryMock{CreateErr: dbErr}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "X"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Negative Path - FK Violation (23503) diteruskan", func(t *testing.T) {
		fkErr := &pgconn.PgError{Code: "23503"}
		repo := &JenisRepositoryMock{CreateErr: fkErr}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "X"})

		assert.Nil(t, res)
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		assert.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Boundary - Nama kosong", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: ""})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaJenis)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Boundary - Nama hanya spasi (trim jadi empty)", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "     "})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaJenis)
		assert.Equal(t, "", repo.LastCreateArg.NamaJenis)
	})

	t.Run("Boundary - Nama 1 karakter", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "A"})

		require.NoError(t, err)
		assert.Equal(t, "A", res.NamaJenis)
	})

	t.Run("Boundary - Nama 255 karakter", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		longName := strings.Repeat("A", 255)
		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: longName})

		require.NoError(t, err)
		assert.Len(t, res.NamaJenis, 255)
	})

	t.Run("Boundary - Nama 256 karakter (service tidak validasi)", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		longName := strings.Repeat("A", 256)
		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: longName})

		require.NoError(t, err)
		assert.Len(t, res.NamaJenis, 256)
	})

	t.Run("Equivalence - Unicode (日本語)", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "Jenis 日本語"})

		require.NoError(t, err)
		assert.Equal(t, "Jenis 日本語", res.NamaJenis)
	})

	t.Run("Equivalence - Simbol (@#$%)", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "Jenis @#$%"})

		require.NoError(t, err)
		assert.Equal(t, "Jenis @#$%", res.NamaJenis)
	})

	t.Run("Equivalence - Emoji", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "Jenis 🎉"})

		require.NoError(t, err)
		assert.Equal(t, "Jenis 🎉", res.NamaJenis)
	})

	t.Run("Edge Case - Tab dan newline di-trim", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "\t\n  \r\n"})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaJenis)
	})

	t.Run("Edge Case - Internal space tidak di-trim", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		res, err := svc.Create(ctx, &dto.JenisRequest{NamaJenis: "Jenis  Dengan  Spasi"})

		require.NoError(t, err)
		assert.Equal(t, "Jenis  Dengan  Spasi", res.NamaJenis)
	})
}

func TestJenisService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		repo := &JenisRepositoryMock{
			FindByIDRes: &entity.Jenis{ID: 1, NamaJenis: "Struktural"},
		}
		svc := service.NewJenisService(repo)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "Struktural", res.NamaJenis)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 1, repo.LastFindByIDArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &JenisRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewJenisService(repo)

		res, err := svc.GetByID(ctx, 9999)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("timeout")
		repo := &JenisRepositoryMock{FindByIDErr: dbErr}
		svc := service.NewJenisService(repo)

		res, err := svc.GetByID(ctx, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		repo := &JenisRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewJenisService(repo)

		res, err := svc.GetByID(ctx, 0)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		repo := &JenisRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewJenisService(repo)

		res, err := svc.GetByID(ctx, -1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

func TestJenisService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		repo := &JenisRepositoryMock{
			FindAllRes: []*entity.Jenis{
				{ID: 1, NamaJenis: "Struktural"},
				{ID: 2, NamaJenis: "JFT"},
			},
		}
		svc := service.NewJenisService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "Struktural", res[0].NamaJenis)
		assert.Equal(t, "JFT", res[1].NamaJenis)
	})

	t.Run("Edge Case - Kosong, return empty slice bukan nil", func(t *testing.T) {
		repo := &JenisRepositoryMock{FindAllRes: nil}
		svc := service.NewJenisService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.NotNil(t, res, "harus empty slice, bukan nil")
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		repo := &JenisRepositoryMock{FindAllErr: dbErr}
		svc := service.NewJenisService(repo)

		res, err := svc.GetAll(ctx)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Edge Case - 1000 row", func(t *testing.T) {
		list := make([]*entity.Jenis, 1000)
		for i := 0; i < 1000; i++ {
			list[i] = &entity.Jenis{ID: i + 1, NamaJenis: "Jenis"}
		}
		repo := &JenisRepositoryMock{FindAllRes: list}
		svc := service.NewJenisService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.Len(t, res, 1000)
	})
}

func TestJenisService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update sukses", func(t *testing.T) {
		repo := &JenisRepositoryMock{
			FindByIDRes: &entity.Jenis{ID: 1, NamaJenis: "Lama"},
		}
		svc := service.NewJenisService(repo)

		res, err := svc.Update(ctx, 1, &dto.JenisRequest{NamaJenis: "Baru"})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaJenis)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 1, repo.UpdateCallCount)
		assert.Equal(t, "Baru", repo.LastUpdateArg.NamaJenis)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &JenisRepositoryMock{
			FindByIDRes: &entity.Jenis{ID: 1, NamaJenis: "Lama"},
		}
		svc := service.NewJenisService(repo)

		res, err := svc.Update(ctx, 1, &dto.JenisRequest{NamaJenis: "  Baru  "})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaJenis)
		assert.Equal(t, "Baru", repo.LastUpdateArg.NamaJenis)
	})

	t.Run("Negative Path - ID tidak ada, Update TIDAK dipanggil", func(t *testing.T) {
		repo := &JenisRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewJenisService(repo)

		res, err := svc.Update(ctx, 9999, &dto.JenisRequest{NamaJenis: "Baru"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 0, repo.UpdateCallCount,
			"Update TIDAK boleh dipanggil jika FindByID gagal")
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &JenisRepositoryMock{
			FindByIDRes: &entity.Jenis{ID: 1, NamaJenis: "Lama"},
			UpdateErr:   &pgconn.PgError{Code: "23505"},
		}
		svc := service.NewJenisService(repo)

		res, err := svc.Update(ctx, 1, &dto.JenisRequest{NamaJenis: "Sudah Ada"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("disk full")
		repo := &JenisRepositoryMock{
			FindByIDRes: &entity.Jenis{ID: 1, NamaJenis: "Lama"},
			UpdateErr:   dbErr,
		}
		svc := service.NewJenisService(repo)

		res, err := svc.Update(ctx, 1, &dto.JenisRequest{NamaJenis: "Baru"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("State Transition - Honorer ke PPPK", func(t *testing.T) {
		repo := &JenisRepositoryMock{
			FindByIDRes: &entity.Jenis{ID: 1, NamaJenis: "Honorer"},
		}
		svc := service.NewJenisService(repo)

		res, err := svc.Update(ctx, 1, &dto.JenisRequest{NamaJenis: "PPPK"})

		require.NoError(t, err)
		assert.Equal(t, "PPPK", res.NamaJenis)
		assert.Equal(t, 1, res.ID)
	})
}

func TestJenisService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete sukses", func(t *testing.T) {
		repo := &JenisRepositoryMock{}
		svc := service.NewJenisService(repo)

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		assert.Equal(t, 1, repo.DeleteCallCount)
		assert.Equal(t, 1, repo.LastDeleteArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &JenisRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewJenisService(repo)

		err := svc.Delete(ctx, 9999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		repo := &JenisRepositoryMock{DeleteErr: dbErr}
		svc := service.NewJenisService(repo)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		repo := &JenisRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewJenisService(repo)

		err1 := svc.Delete(ctx, 1)
		err2 := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err1, apperror.ErrNotFound)
		assert.ErrorIs(t, err2, apperror.ErrNotFound)
		assert.Equal(t, 2, repo.DeleteCallCount)
	})

	t.Run("Boundary - ID nol dan negatif", func(t *testing.T) {
		repo := &JenisRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewJenisService(repo)

		assert.ErrorIs(t, svc.Delete(ctx, 0), apperror.ErrNotFound)
		assert.ErrorIs(t, svc.Delete(ctx, -1), apperror.ErrNotFound)
	})
}

// ==========================================================================
// BAGIAN 3: UNIT TEST JABATAN SERVICE
// ==========================================================================

func TestJabatanService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Valid input", func(t *testing.T) {
		repo := &JabatanRepositoryMock{}
		svc := service.NewJabatanService(repo)

		req := &dto.CreateJabatanRequest{
			NamaJabatan: "Kepala Dinas",
			JenisID:     1,
			EselonID:    1,
		}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Kepala Dinas", res.NamaJabatan)
		assert.Equal(t, 1, res.JenisID)
		assert.Equal(t, 1, res.EselonID)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &JabatanRepositoryMock{}
		svc := service.NewJabatanService(repo)

		req := &dto.CreateJabatanRequest{
			NamaJabatan: "  Kepala Dinas  ",
			JenisID:     1,
			EselonID:    1,
		}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, "Kepala Dinas", res.NamaJabatan)
		assert.Equal(t, "Kepala Dinas", repo.LastCreateArg.NamaJabatan)
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &JabatanRepositoryMock{CreateErr: &pgconn.PgError{Code: "23505"}}
		svc := service.NewJabatanService(repo)

		req := &dto.CreateJabatanRequest{NamaJabatan: "X", JenisID: 1, EselonID: 1}
		res, err := svc.Create(ctx, req)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
	})

	t.Run("Negative Path - FK Violation (23503) diteruskan", func(t *testing.T) {
		fkErr := &pgconn.PgError{Code: "23503"}
		repo := &JabatanRepositoryMock{CreateErr: fkErr}
		svc := service.NewJabatanService(repo)

		req := &dto.CreateJabatanRequest{NamaJabatan: "X", JenisID: 999, EselonID: 1}
		res, err := svc.Create(ctx, req)

		assert.Nil(t, res)
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		assert.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Boundary - Nama kosong", func(t *testing.T) {
		repo := &JabatanRepositoryMock{}
		svc := service.NewJabatanService(repo)

		res, err := svc.Create(ctx, &dto.CreateJabatanRequest{
			NamaJabatan: "", JenisID: 1, EselonID: 1,
		})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaJabatan)
	})

	t.Run("Boundary - Nama 255 karakter", func(t *testing.T) {
		repo := &JabatanRepositoryMock{}
		svc := service.NewJabatanService(repo)

		longName := strings.Repeat("A", 255)
		res, err := svc.Create(ctx, &dto.CreateJabatanRequest{
			NamaJabatan: longName, JenisID: 1, EselonID: 1,
		})

		require.NoError(t, err)
		assert.Len(t, res.NamaJabatan, 255)
	})

	t.Run("Equivalence - Unicode", func(t *testing.T) {
		repo := &JabatanRepositoryMock{}
		svc := service.NewJabatanService(repo)

		res, err := svc.Create(ctx, &dto.CreateJabatanRequest{
			NamaJabatan: "Jabatan 日本語", JenisID: 1, EselonID: 1,
		})

		require.NoError(t, err)
		assert.Equal(t, "Jabatan 日本語", res.NamaJabatan)
	})

	t.Run("Boundary - JenisID dan EselonID nol (diteruskan ke repo)", func(t *testing.T) {
		repo := &JabatanRepositoryMock{}
		svc := service.NewJabatanService(repo)

		res, err := svc.Create(ctx, &dto.CreateJabatanRequest{
			NamaJabatan: "X", JenisID: 0, EselonID: 0,
		})

		require.NoError(t, err)
		assert.Equal(t, 0, res.JenisID)
		assert.Equal(t, 0, res.EselonID)
	})
}

func TestJabatanService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		repo := &JabatanRepositoryMock{
			FindByIDRes: &entity.Jabatan{ID: 1, NamaJabatan: "Kepala", JenisID: 1, EselonID: 1},
		}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Kepala", res.NamaJabatan)
		assert.Equal(t, 1, repo.FindByIDCallCount)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &JabatanRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetByID(ctx, 9999)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("timeout")
		repo := &JabatanRepositoryMock{FindByIDErr: dbErr}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetByID(ctx, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - ID nol dan negatif", func(t *testing.T) {
		repo := &JabatanRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetByID(ctx, 0)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)

		res, err = svc.GetByID(ctx, -1)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

func TestJabatanService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		repo := &JabatanRepositoryMock{
			FindAllRes: []*entity.Jabatan{
				{ID: 1, NamaJabatan: "A", JenisID: 1, EselonID: 1},
				{ID: 2, NamaJabatan: "B", JenisID: 1, EselonID: 1},
			},
		}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "A", res[0].NamaJabatan)
	})

	t.Run("Edge Case - Kosong, return empty slice bukan nil", func(t *testing.T) {
		repo := &JabatanRepositoryMock{FindAllRes: nil}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		repo := &JabatanRepositoryMock{FindAllErr: dbErr}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetAll(ctx)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Edge Case - 1000 row", func(t *testing.T) {
		list := make([]*entity.Jabatan, 1000)
		for i := 0; i < 1000; i++ {
			list[i] = &entity.Jabatan{ID: i + 1, NamaJabatan: "Jabatan", JenisID: 1, EselonID: 1}
		}
		repo := &JabatanRepositoryMock{FindAllRes: list}
		svc := service.NewJabatanService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.Len(t, res, 1000)
	})
}

func TestJabatanService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update sukses", func(t *testing.T) {
		repo := &JabatanRepositoryMock{
			FindByIDRes: &entity.Jabatan{ID: 1, NamaJabatan: "Lama", JenisID: 1, EselonID: 1},
		}
		svc := service.NewJabatanService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateJabatanRequest{
			NamaJabatan: "Baru", JenisID: 2, EselonID: 2,
		})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaJabatan)
		assert.Equal(t, 2, res.JenisID)
		assert.Equal(t, 2, res.EselonID)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 1, repo.UpdateCallCount)
	})

	t.Run("Negative Path - ID tidak ada, Update TIDAK dipanggil", func(t *testing.T) {
		repo := &JabatanRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewJabatanService(repo)

		res, err := svc.Update(ctx, 9999, &dto.UpdateJabatanRequest{
			NamaJabatan: "Baru", JenisID: 1, EselonID: 1,
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 0, repo.UpdateCallCount,
			"Update TIDAK boleh dipanggil jika FindByID gagal")
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &JabatanRepositoryMock{
			FindByIDRes: &entity.Jabatan{ID: 1, NamaJabatan: "Lama", JenisID: 1, EselonID: 1},
			UpdateErr:   &pgconn.PgError{Code: "23505"},
		}
		svc := service.NewJabatanService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateJabatanRequest{
			NamaJabatan: "Sudah Ada", JenisID: 1, EselonID: 1,
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
	})

	t.Run("Negative Path - FK Violation (23503) diteruskan", func(t *testing.T) {
		fkErr := &pgconn.PgError{Code: "23503"}
		repo := &JabatanRepositoryMock{
			FindByIDRes: &entity.Jabatan{ID: 1, NamaJabatan: "Lama", JenisID: 1, EselonID: 1},
			UpdateErr:   fkErr,
		}
		svc := service.NewJabatanService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateJabatanRequest{
			NamaJabatan: "Baru", JenisID: 999, EselonID: 1,
		})

		assert.Nil(t, res)
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		assert.Equal(t, "23503", pgErr.Code)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &JabatanRepositoryMock{
			FindByIDRes: &entity.Jabatan{ID: 1, NamaJabatan: "Lama", JenisID: 1, EselonID: 1},
		}
		svc := service.NewJabatanService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateJabatanRequest{
			NamaJabatan: "  Baru  ", JenisID: 1, EselonID: 1,
		})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaJabatan)
		assert.Equal(t, "Baru", repo.LastUpdateArg.NamaJabatan)
	})
}

func TestJabatanService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		repo := &JabatanRepositoryMock{}
		svc := service.NewJabatanService(repo)

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		assert.Equal(t, 1, repo.DeleteCallCount)
		assert.Equal(t, 1, repo.LastDeleteArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &JabatanRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewJabatanService(repo)

		err := svc.Delete(ctx, 9999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		repo := &JabatanRepositoryMock{DeleteErr: dbErr}
		svc := service.NewJabatanService(repo)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		repo := &JabatanRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewJabatanService(repo)

		err1 := svc.Delete(ctx, 1)
		err2 := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err1, apperror.ErrNotFound)
		assert.ErrorIs(t, err2, apperror.ErrNotFound)
		assert.Equal(t, 2, repo.DeleteCallCount)
	})

	t.Run("Boundary - ID nol dan negatif", func(t *testing.T) {
		repo := &JabatanRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewJabatanService(repo)

		assert.ErrorIs(t, svc.Delete(ctx, 0), apperror.ErrNotFound)
		assert.ErrorIs(t, svc.Delete(ctx, -1), apperror.ErrNotFound)
	})
}

// ==========================================================================
// BAGIAN 4: UNIT TEST SATKER SERVICE
// ==========================================================================

func TestSatkerService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Valid input", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		req := &dto.CreateSatkerRequest{NamaSatuanKerja: "Dinas Pendidikan"}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Dinas Pendidikan", res.NamaSatuanKerja)
		assert.NotZero(t, res.ID)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		req := &dto.CreateSatkerRequest{NamaSatuanKerja: "  Dinas Pendidikan  "}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, "Dinas Pendidikan", res.NamaSatuanKerja)
		assert.Equal(t, "Dinas Pendidikan", repo.LastCreateArg.NamaSatuanKerja)
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &SatkerRepositoryMock{CreateErr: &pgconn.PgError{Code: "23505"}}
		svc := service.NewSatkerService(repo)

		res, err := svc.Create(ctx, &dto.CreateSatkerRequest{NamaSatuanKerja: "X"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		repo := &SatkerRepositoryMock{CreateErr: dbErr}
		svc := service.NewSatkerService(repo)

		res, err := svc.Create(ctx, &dto.CreateSatkerRequest{NamaSatuanKerja: "X"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - Nama kosong", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		res, err := svc.Create(ctx, &dto.CreateSatkerRequest{NamaSatuanKerja: ""})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaSatuanKerja)
	})

	t.Run("Boundary - Nama hanya spasi", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		res, err := svc.Create(ctx, &dto.CreateSatkerRequest{NamaSatuanKerja: "   "})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaSatuanKerja)
	})

	t.Run("Boundary - Nama 255 karakter", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		longName := strings.Repeat("A", 255)
		res, err := svc.Create(ctx, &dto.CreateSatkerRequest{NamaSatuanKerja: longName})

		require.NoError(t, err)
		assert.Len(t, res.NamaSatuanKerja, 255)
	})

	t.Run("Equivalence - Unicode", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		res, err := svc.Create(ctx, &dto.CreateSatkerRequest{NamaSatuanKerja: "Satker 日本語"})

		require.NoError(t, err)
		assert.Equal(t, "Satker 日本語", res.NamaSatuanKerja)
	})

	t.Run("Equivalence - Simbol", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		res, err := svc.Create(ctx, &dto.CreateSatkerRequest{NamaSatuanKerja: "Satker @#$%"})

		require.NoError(t, err)
		assert.Equal(t, "Satker @#$%", res.NamaSatuanKerja)
	})
}

func TestSatkerService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		repo := &SatkerRepositoryMock{
			FindByIDRes: &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Pendidikan"},
		}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "Dinas Pendidikan", res.NamaSatuanKerja)
		assert.Equal(t, int64(1), res.ID)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &SatkerRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetByID(ctx, 9999)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("timeout")
		repo := &SatkerRepositoryMock{FindByIDErr: dbErr}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetByID(ctx, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - ID nol dan negatif", func(t *testing.T) {
		repo := &SatkerRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetByID(ctx, 0)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)

		res, err = svc.GetByID(ctx, -1)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Boundary - ID max int64", func(t *testing.T) {
		maxID := int64(9223372036854775807)
		repo := &SatkerRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetByID(ctx, maxID)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, maxID, repo.LastFindByIDArg)
	})
}

func TestSatkerService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		repo := &SatkerRepositoryMock{
			FindAllRes: []*entity.SatuanKerja{
				{ID: 1, NamaSatuanKerja: "Dinas A"},
				{ID: 2, NamaSatuanKerja: "Dinas B"},
			},
		}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "Dinas A", res[0].NamaSatuanKerja)
	})

	t.Run("Edge Case - Kosong, return empty slice bukan nil", func(t *testing.T) {
		repo := &SatkerRepositoryMock{FindAllRes: nil}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.NotNil(t, res)
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		repo := &SatkerRepositoryMock{FindAllErr: dbErr}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetAll(ctx)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Edge Case - 1000 row", func(t *testing.T) {
		list := make([]*entity.SatuanKerja, 1000)
		for i := 0; i < 1000; i++ {
			list[i] = &entity.SatuanKerja{ID: int64(i + 1), NamaSatuanKerja: "Satker"}
		}
		repo := &SatkerRepositoryMock{FindAllRes: list}
		svc := service.NewSatkerService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.Len(t, res, 1000)
	})
}

func TestSatkerService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update sukses", func(t *testing.T) {
		repo := &SatkerRepositoryMock{
			FindByIDRes: &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Lama"},
		}
		svc := service.NewSatkerService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateSatkerRequest{NamaSatuanKerja: "Baru"})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaSatuanKerja)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 1, repo.UpdateCallCount)
	})

	t.Run("Negative Path - ID tidak ada, Update TIDAK dipanggil", func(t *testing.T) {
		repo := &SatkerRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		res, err := svc.Update(ctx, 9999, &dto.UpdateSatkerRequest{NamaSatuanKerja: "Baru"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 0, repo.UpdateCallCount,
			"Update TIDAK boleh dipanggil jika FindByID gagal")
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &SatkerRepositoryMock{
			FindByIDRes: &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Lama"},
			UpdateErr:   &pgconn.PgError{Code: "23505"},
		}
		svc := service.NewSatkerService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateSatkerRequest{NamaSatuanKerja: "Sudah Ada"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &SatkerRepositoryMock{
			FindByIDRes: &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Lama"},
		}
		svc := service.NewSatkerService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateSatkerRequest{NamaSatuanKerja: "  Baru  "})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaSatuanKerja)
	})

	t.Run("State Transition - Nama berubah", func(t *testing.T) {
		repo := &SatkerRepositoryMock{
			FindByIDRes: &entity.SatuanKerja{ID: 1, NamaSatuanKerja: "Dinas Lama"},
		}
		svc := service.NewSatkerService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateSatkerRequest{NamaSatuanKerja: "Dinas Baru"})

		require.NoError(t, err)
		assert.Equal(t, "Dinas Baru", res.NamaSatuanKerja)
		assert.Equal(t, int64(1), res.ID)
	})
}

func TestSatkerService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path", func(t *testing.T) {
		repo := &SatkerRepositoryMock{}
		svc := service.NewSatkerService(repo)

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		assert.Equal(t, 1, repo.DeleteCallCount)
		assert.Equal(t, int64(1), repo.LastDeleteArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &SatkerRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		err := svc.Delete(ctx, 9999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		repo := &SatkerRepositoryMock{DeleteErr: dbErr}
		svc := service.NewSatkerService(repo)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		repo := &SatkerRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		err1 := svc.Delete(ctx, 1)
		err2 := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err1, apperror.ErrNotFound)
		assert.ErrorIs(t, err2, apperror.ErrNotFound)
		assert.Equal(t, 2, repo.DeleteCallCount)
	})

	t.Run("Boundary - ID nol dan negatif", func(t *testing.T) {
		repo := &SatkerRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		assert.ErrorIs(t, svc.Delete(ctx, 0), apperror.ErrNotFound)
		assert.ErrorIs(t, svc.Delete(ctx, -1), apperror.ErrNotFound)
	})

	t.Run("Boundary - ID max int64", func(t *testing.T) {
		maxID := int64(9223372036854775807)
		repo := &SatkerRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewSatkerService(repo)

		err := svc.Delete(ctx, maxID)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, maxID, repo.LastDeleteArg)
	})
}

// ==========================================================================
// BAGIAN 5: HELPER UNTUK MEMBANTU DEBUG
// ==========================================================================

// _ digunakan untuk menghindari unused import jika strconv tidak dipakai
var _ = strconv.Itoa
