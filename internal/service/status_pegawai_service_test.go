package service_test

import (
	"context"
	"errors"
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

type StatusPegawaiRepositoryMock struct {
	CreateCallCount   int
	FindByIDCallCount int
	FindAllCallCount  int
	UpdateCallCount   int
	DeleteCallCount   int

	CreateErr   error
	FindByIDRes *entity.StatusPegawai
	FindByIDErr error
	FindAllRes  []*entity.StatusPegawai
	FindAllErr  error
	UpdateErr   error
	DeleteErr   error

	LastCreateArg   *entity.StatusPegawai
	LastUpdateArg   *entity.StatusPegawai
	LastFindByIDArg int
	LastDeleteArg   int
}

func (m *StatusPegawaiRepositoryMock) Create(ctx context.Context, status *entity.StatusPegawai) error {
	m.CreateCallCount++
	m.LastCreateArg = status
	if m.CreateErr == nil {
		status.ID = 1
	}
	return m.CreateErr
}

func (m *StatusPegawaiRepositoryMock) FindByID(ctx context.Context, id int) (*entity.StatusPegawai, error) {
	m.FindByIDCallCount++
	m.LastFindByIDArg = id
	return m.FindByIDRes, m.FindByIDErr
}

func (m *StatusPegawaiRepositoryMock) FindAll(ctx context.Context) ([]*entity.StatusPegawai, error) {
	m.FindAllCallCount++
	return m.FindAllRes, m.FindAllErr
}

func (m *StatusPegawaiRepositoryMock) Update(ctx context.Context, status *entity.StatusPegawai) error {
	m.UpdateCallCount++
	m.LastUpdateArg = status
	return m.UpdateErr
}

func (m *StatusPegawaiRepositoryMock) Delete(ctx context.Context, id int) error {
	m.DeleteCallCount++
	m.LastDeleteArg = id
	return m.DeleteErr
}

// ==========================================================================
// BAGIAN 2: UNIT TEST - CREATE
// ==========================================================================

func TestStatusPegawaiService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Valid input", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		req := &dto.CreateStatusPegawaiRequest{NamaStatus: "PNS"}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "PNS", res.NamaStatus)
		assert.NotZero(t, res.ID)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		req := &dto.CreateStatusPegawaiRequest{NamaStatus: "  PNS  "}
		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, "PNS", res.NamaStatus)
		assert.Equal(t, "PNS", repo.LastCreateArg.NamaStatus)
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{CreateErr: &pgconn.PgError{Code: "23505"}}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "PNS"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		repo := &StatusPegawaiRepositoryMock{CreateErr: dbErr}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "X"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - Nama kosong", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: ""})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaStatus)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Boundary - Nama hanya spasi (trim jadi empty)", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "     "})

		require.NoError(t, err)
		assert.Equal(t, "", res.NamaStatus)
		assert.Equal(t, "", repo.LastCreateArg.NamaStatus)
	})

	t.Run("Boundary - Nama 100 karakter (batas max)", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		longName := strings.Repeat("A", 100)
		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: longName})

		require.NoError(t, err)
		assert.Len(t, res.NamaStatus, 100)
	})

	t.Run("Boundary - Nama 1 karakter", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "A"})

		require.NoError(t, err)
		assert.Equal(t, "A", res.NamaStatus)
	})

	t.Run("Equivalence - Unicode", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "Status 日本語"})

		require.NoError(t, err)
		assert.Equal(t, "Status 日本語", res.NamaStatus)
	})

	t.Run("Equivalence - Symbol", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "Status @#$%"})

		require.NoError(t, err)
		assert.Equal(t, "Status @#$%", res.NamaStatus)
	})

	t.Run("Equivalence - Emoji", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "Status 🎉"})

		require.NoError(t, err)
		assert.Equal(t, "Status 🎉", res.NamaStatus)
	})

	t.Run("Behavioral - Repository.Create dipanggil tepat 1 kali", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		_, _ = svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "PNS"})

		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Behavioral - Entity yang dikirim ke repo sudah ter-trim", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		_, _ = svc.Create(ctx, &dto.CreateStatusPegawaiRequest{NamaStatus: "  PNS  "})

		require.NotNil(t, repo.LastCreateArg)
		assert.Equal(t, "PNS", repo.LastCreateArg.NamaStatus)
	})
}

// ==========================================================================
// BAGIAN 3: UNIT TEST - GET BY ID
// ==========================================================================

func TestStatusPegawaiService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{
			FindByIDRes: &entity.StatusPegawai{ID: 1, NamaStatus: "PNS"},
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "PNS", res.NamaStatus)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 1, repo.LastFindByIDArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetByID(ctx, 9999)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("timeout")
		repo := &StatusPegawaiRepositoryMock{FindByIDErr: dbErr}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetByID(ctx, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetByID(ctx, 0)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetByID(ctx, -1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

// ==========================================================================
// BAGIAN 4: UNIT TEST - GET ALL
// ==========================================================================

func TestStatusPegawaiService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{
			FindAllRes: []*entity.StatusPegawai{
				{ID: 1, NamaStatus: "PNS"},
				{ID: 2, NamaStatus: "PPPK"},
			},
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "PNS", res[0].NamaStatus)
		assert.Equal(t, "PPPK", res[1].NamaStatus)
	})

	t.Run("Edge Case - Kosong, return empty slice bukan nil", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{FindAllRes: nil}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.NotNil(t, res, "harus empty slice, bukan nil")
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		repo := &StatusPegawaiRepositoryMock{FindAllErr: dbErr}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetAll(ctx)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Edge Case - 1000 row", func(t *testing.T) {
		list := make([]*entity.StatusPegawai, 1000)
		for i := 0; i < 1000; i++ {
			list[i] = &entity.StatusPegawai{ID: i + 1, NamaStatus: "Status"}
		}
		repo := &StatusPegawaiRepositoryMock{FindAllRes: list}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.Len(t, res, 1000)
	})

	t.Run("Behavioral - Mapper Entity ke Response benar", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{
			FindAllRes: []*entity.StatusPegawai{
				{ID: 1, NamaStatus: "Tenaga Kontrak"},
			},
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 1)
		assert.Equal(t, 1, res[0].ID)
		assert.Equal(t, "Tenaga Kontrak", res[0].NamaStatus)
	})
}

// ==========================================================================
// BAGIAN 5: UNIT TEST - UPDATE
// ==========================================================================

func TestStatusPegawaiService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update sukses", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{
			FindByIDRes: &entity.StatusPegawai{ID: 1, NamaStatus: "Lama"},
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateStatusPegawaiRequest{NamaStatus: "Baru"})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaStatus)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 1, repo.UpdateCallCount)
		assert.Equal(t, "Baru", repo.LastUpdateArg.NamaStatus)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{
			FindByIDRes: &entity.StatusPegawai{ID: 1, NamaStatus: "Lama"},
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateStatusPegawaiRequest{NamaStatus: "  Baru  "})

		require.NoError(t, err)
		assert.Equal(t, "Baru", res.NamaStatus)
		assert.Equal(t, "Baru", repo.LastUpdateArg.NamaStatus)
	})

	t.Run("Negative Path - ID tidak ada, Update TIDAK dipanggil", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Update(ctx, 9999, &dto.UpdateStatusPegawaiRequest{NamaStatus: "Baru"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 0, repo.UpdateCallCount,
			"Update TIDAK boleh dipanggil jika FindByID gagal")
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{
			FindByIDRes: &entity.StatusPegawai{ID: 1, NamaStatus: "Lama"},
			UpdateErr:   &pgconn.PgError{Code: "23505"},
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateStatusPegawaiRequest{NamaStatus: "Sudah Ada"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("disk full")
		repo := &StatusPegawaiRepositoryMock{
			FindByIDRes: &entity.StatusPegawai{ID: 1, NamaStatus: "Lama"},
			UpdateErr:   dbErr,
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateStatusPegawaiRequest{NamaStatus: "Baru"})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("State Transition - Honorer ke PPPK", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{
			FindByIDRes: &entity.StatusPegawai{ID: 1, NamaStatus: "Honorer"},
		}
		svc := service.NewStatusPegawaiService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateStatusPegawaiRequest{NamaStatus: "PPPK"})

		require.NoError(t, err)
		assert.Equal(t, "PPPK", res.NamaStatus)
		assert.Equal(t, 1, res.ID)
	})
}

// ==========================================================================
// BAGIAN 6: UNIT TEST - DELETE
// ==========================================================================

func TestStatusPegawaiService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete sukses", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{}
		svc := service.NewStatusPegawaiService(repo)

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		assert.Equal(t, 1, repo.DeleteCallCount)
		assert.Equal(t, 1, repo.LastDeleteArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewStatusPegawaiService(repo)

		err := svc.Delete(ctx, 9999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		repo := &StatusPegawaiRepositoryMock{DeleteErr: dbErr}
		svc := service.NewStatusPegawaiService(repo)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewStatusPegawaiService(repo)

		err1 := svc.Delete(ctx, 1)
		err2 := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err1, apperror.ErrNotFound)
		assert.ErrorIs(t, err2, apperror.ErrNotFound)
		assert.Equal(t, 2, repo.DeleteCallCount)
	})

	t.Run("Boundary - ID nol dan negatif", func(t *testing.T) {
		repo := &StatusPegawaiRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewStatusPegawaiService(repo)

		assert.ErrorIs(t, svc.Delete(ctx, 0), apperror.ErrNotFound)
		assert.ErrorIs(t, svc.Delete(ctx, -1), apperror.ErrNotFound)
	})
}
