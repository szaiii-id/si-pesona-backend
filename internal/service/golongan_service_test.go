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

type GolonganRepositoryMock struct {
	CreateCallCount   int
	FindByIDCallCount int
	FindAllCallCount  int
	UpdateCallCount   int
	DeleteCallCount   int

	CreateErr   error
	FindByIDRes *entity.Golongan
	FindByIDErr error
	FindAllRes  []*entity.Golongan
	FindAllErr  error
	UpdateErr   error
	DeleteErr   error

	LastCreateArg   *entity.Golongan
	LastUpdateArg   *entity.Golongan
	LastFindByIDArg int
	LastDeleteArg   int
}

func (m *GolonganRepositoryMock) Create(ctx context.Context, golongan *entity.Golongan) error {
	m.CreateCallCount++
	m.LastCreateArg = golongan
	if m.CreateErr == nil {
		golongan.ID = 1
	}
	return m.CreateErr
}

func (m *GolonganRepositoryMock) FindByID(ctx context.Context, id int) (*entity.Golongan, error) {
	m.FindByIDCallCount++
	m.LastFindByIDArg = id
	return m.FindByIDRes, m.FindByIDErr
}

func (m *GolonganRepositoryMock) FindAll(ctx context.Context) ([]*entity.Golongan, error) {
	m.FindAllCallCount++
	return m.FindAllRes, m.FindAllErr
}

func (m *GolonganRepositoryMock) Update(ctx context.Context, golongan *entity.Golongan) error {
	m.UpdateCallCount++
	m.LastUpdateArg = golongan
	return m.UpdateErr
}

func (m *GolonganRepositoryMock) Delete(ctx context.Context, id int) error {
	m.DeleteCallCount++
	m.LastDeleteArg = id
	return m.DeleteErr
}

// ==========================================================================
// BAGIAN 2: UNIT TEST - CREATE
// ==========================================================================

func TestGolonganService_Create(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Valid input PNS lengkap", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		req := &dto.CreateGolonganRequest{
			Kategori:    "PNS",
			KodeRuang:   "III/a",
			NamaPangkat: "Penata Muda",
			Keterangan:  "",
		}

		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "PNS", res.Kategori)
		assert.Equal(t, "III/a", res.KodeRuang)
		assert.Equal(t, "Penata Muda", res.NamaPangkat)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Happy Path - Trim spasi di semua field", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		req := &dto.CreateGolonganRequest{
			Kategori:    "  PNS  ",
			KodeRuang:   "  III/a  ",
			NamaPangkat: "  Penata Muda  ",
			Keterangan:  "  Test  ",
		}

		res, err := svc.Create(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, "PNS", res.Kategori)
		assert.Equal(t, "III/a", res.KodeRuang)
		assert.Equal(t, "Penata Muda", res.NamaPangkat)
		assert.Equal(t, "Test", res.Keterangan)
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &GolonganRepositoryMock{CreateErr: &pgconn.PgError{Code: "23505"}}
		svc := service.NewGolonganService(repo)

		req := &dto.CreateGolonganRequest{Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata"}
		res, err := svc.Create(ctx, req)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Negative Path - Error DB lain diteruskan apa adanya", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		repo := &GolonganRepositoryMock{CreateErr: dbErr}
		svc := service.NewGolonganService(repo)

		res, err := svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "X",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - Semua field kosong", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		res, err := svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "", KodeRuang: "", NamaPangkat: "", Keterangan: "",
		})

		require.NoError(t, err)
		assert.Equal(t, "", res.Kategori)
		assert.Equal(t, "", res.KodeRuang)
		assert.Equal(t, 1, repo.CreateCallCount)
	})

	t.Run("Boundary - Field hanya berisi spasi (trim jadi empty)", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		res, err := svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "     ", KodeRuang: "   ", NamaPangkat: "  ", Keterangan: "  ",
		})

		require.NoError(t, err)
		assert.Equal(t, "", res.Kategori)
		assert.Equal(t, "", res.KodeRuang)
		assert.Equal(t, "", res.NamaPangkat)
		assert.Equal(t, "", repo.LastCreateArg.Kategori)
	})

	t.Run("Boundary - Nama pangkat 255 karakter (batas max)", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		longName := strings.Repeat("A", 255)
		res, err := svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: longName,
		})

		require.NoError(t, err)
		assert.Len(t, res.NamaPangkat, 255)
	})

	t.Run("Equivalence - Unicode pada nama pangkat", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		res, err := svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata 日本語",
		})

		require.NoError(t, err)
		assert.Equal(t, "Penata 日本語", res.NamaPangkat)
	})

	t.Run("Equivalence - Simbol pada keterangan", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		res, err := svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata",
			Keterangan: "Simbol @#$%^&*()",
		})

		require.NoError(t, err)
		assert.Equal(t, "Simbol @#$%^&*()", res.Keterangan)
	})

	t.Run("Edge Case - Keterangan sangat panjang (TEXT)", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		longKet := strings.Repeat("Keterangan panjang. ", 1000)
		res, err := svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata",
			Keterangan: longKet,
		})

		require.NoError(t, err)
		// Bandingkan panjang setelah trim (service trim spasi di ujung)
		assert.Equal(t, len(strings.TrimSpace(longKet)), len(res.Keterangan))
		assert.Greater(t, len(res.Keterangan), 10000, "harus panjang (>10k karakter)")
	})

	t.Run("Behavioral - Repository.Create dipanggil tepat 1 kali", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		_, _ = svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata",
		})

		assert.Equal(t, 1, repo.CreateCallCount, "Create harus dipanggil tepat 1 kali")
	})

	t.Run("Behavioral - Entity yang dikirim ke repo sudah ter-trim", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		_, _ = svc.Create(ctx, &dto.CreateGolonganRequest{
			Kategori:    "  PNS  ",
			KodeRuang:   "  III/a  ",
			NamaPangkat: "  Penata Muda  ",
			Keterangan:  "  Keterangan  ",
		})

		require.NotNil(t, repo.LastCreateArg)
		assert.Equal(t, "PNS", repo.LastCreateArg.Kategori)
		assert.Equal(t, "III/a", repo.LastCreateArg.KodeRuang)
		assert.Equal(t, "Penata Muda", repo.LastCreateArg.NamaPangkat)
		assert.Equal(t, "Keterangan", repo.LastCreateArg.Keterangan)
	})
}

// ==========================================================================
// BAGIAN 3: UNIT TEST - GET BY ID
// ==========================================================================

func TestGolonganService_GetByID(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Data ditemukan", func(t *testing.T) {
		repo := &GolonganRepositoryMock{
			FindByIDRes: &entity.Golongan{
				ID: 1, Kategori: "PNS", KodeRuang: "III/a",
				NamaPangkat: "Penata Muda", Keterangan: "",
			},
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetByID(ctx, 1)

		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, 1, res.ID)
		assert.Equal(t, "PNS", res.Kategori)
		assert.Equal(t, "III/a", res.KodeRuang)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 1, repo.LastFindByIDArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &GolonganRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetByID(ctx, 9999)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain diteruskan", func(t *testing.T) {
		dbErr := errors.New("timeout")
		repo := &GolonganRepositoryMock{FindByIDErr: dbErr}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetByID(ctx, 1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Boundary - ID nol", func(t *testing.T) {
		repo := &GolonganRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetByID(ctx, 0)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Boundary - ID negatif", func(t *testing.T) {
		repo := &GolonganRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetByID(ctx, -1)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})
}

// ==========================================================================
// BAGIAN 4: UNIT TEST - GET ALL
// ==========================================================================

func TestGolonganService_GetAll(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Ada data", func(t *testing.T) {
		repo := &GolonganRepositoryMock{
			FindAllRes: []*entity.Golongan{
				{ID: 1, Kategori: "PNS", KodeRuang: "I/a", NamaPangkat: "Juru Muda", Keterangan: ""},
				{ID: 2, Kategori: "PNS", KodeRuang: "I/b", NamaPangkat: "Juru Muda Tingkat I", Keterangan: ""},
			},
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 2)
		assert.Equal(t, "I/a", res[0].KodeRuang)
		assert.Equal(t, "I/b", res[1].KodeRuang)
	})

	t.Run("Edge Case - Database kosong, return empty slice bukan nil", func(t *testing.T) {
		repo := &GolonganRepositoryMock{FindAllRes: nil}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.NotNil(t, res, "harus empty slice, bukan nil")
		assert.Empty(t, res)
	})

	t.Run("Negative Path - Error DB", func(t *testing.T) {
		dbErr := errors.New("query failed")
		repo := &GolonganRepositoryMock{FindAllErr: dbErr}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetAll(ctx)

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Edge Case - 1000 row", func(t *testing.T) {
		list := make([]*entity.Golongan, 1000)
		for i := 0; i < 1000; i++ {
			list[i] = &entity.Golongan{
				ID: i + 1, Kategori: "PNS",
				KodeRuang: "BULK", NamaPangkat: "Pangkat",
			}
		}
		repo := &GolonganRepositoryMock{FindAllRes: list}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		assert.Len(t, res, 1000)
	})

	t.Run("Behavioral - Mapper Entity ke Response benar", func(t *testing.T) {
		repo := &GolonganRepositoryMock{
			FindAllRes: []*entity.Golongan{
				{
					ID: 1, Kategori: "PPPK", KodeRuang: "IX",
					NamaPangkat: "Lulusan S1", Keterangan: "Catatan",
				},
			},
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.GetAll(ctx)

		require.NoError(t, err)
		require.Len(t, res, 1)
		assert.Equal(t, 1, res[0].ID)
		assert.Equal(t, "PPPK", res[0].Kategori)
		assert.Equal(t, "IX", res[0].KodeRuang)
		assert.Equal(t, "Lulusan S1", res[0].NamaPangkat)
		assert.Equal(t, "Catatan", res[0].Keterangan)
	})
}

// ==========================================================================
// BAGIAN 5: UNIT TEST - UPDATE
// ==========================================================================

func TestGolonganService_Update(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Update sukses", func(t *testing.T) {
		repo := &GolonganRepositoryMock{
			FindByIDRes: &entity.Golongan{
				ID: 1, Kategori: "PNS", KodeRuang: "III/a",
				NamaPangkat: "Penata Muda", Keterangan: "",
			},
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateGolonganRequest{
			Kategori:    "PNS",
			KodeRuang:   "III/b",
			NamaPangkat: "Penata Muda Tingkat I",
			Keterangan:  "Diperbarui",
		})

		require.NoError(t, err)
		assert.Equal(t, "III/b", res.KodeRuang)
		assert.Equal(t, "Penata Muda Tingkat I", res.NamaPangkat)
		assert.Equal(t, "Diperbarui", res.Keterangan)
		assert.Equal(t, 1, repo.UpdateCallCount)
	})

	t.Run("Happy Path - Trim spasi", func(t *testing.T) {
		repo := &GolonganRepositoryMock{
			FindByIDRes: &entity.Golongan{ID: 1, Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata"},
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateGolonganRequest{
			Kategori:    "  PNS  ",
			KodeRuang:   "  III/b  ",
			NamaPangkat: "  Penata Tingkat I  ",
			Keterangan:  "  Update  ",
		})

		require.NoError(t, err)
		assert.Equal(t, "PNS", res.Kategori)
		assert.Equal(t, "III/b", res.KodeRuang)
		assert.Equal(t, "Penata Tingkat I", res.NamaPangkat)
		assert.Equal(t, "Update", res.Keterangan)
	})

	t.Run("Negative Path - ID tidak ada, Update TIDAK dipanggil", func(t *testing.T) {
		repo := &GolonganRepositoryMock{FindByIDErr: pgx.ErrNoRows}
		svc := service.NewGolonganService(repo)

		res, err := svc.Update(ctx, 9999, &dto.UpdateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrNotFound)
		assert.Equal(t, 1, repo.FindByIDCallCount)
		assert.Equal(t, 0, repo.UpdateCallCount,
			"Update TIDAK boleh dipanggil jika FindByID gagal")
	})

	t.Run("Negative Path - Duplicate (23505)", func(t *testing.T) {
		repo := &GolonganRepositoryMock{
			FindByIDRes: &entity.Golongan{ID: 1, Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata"},
			UpdateErr:   &pgconn.PgError{Code: "23505"},
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/b", NamaPangkat: "Penata",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, apperror.ErrDuplicateData)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("disk full")
		repo := &GolonganRepositoryMock{
			FindByIDRes: &entity.Golongan{ID: 1, Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata"},
			UpdateErr:   dbErr,
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateGolonganRequest{
			Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata",
		})

		assert.Nil(t, res)
		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("State Transition - Ganti kategori dari PNS ke PPPK", func(t *testing.T) {
		repo := &GolonganRepositoryMock{
			FindByIDRes: &entity.Golongan{ID: 1, Kategori: "PNS", KodeRuang: "III/a", NamaPangkat: "Penata"},
		}
		svc := service.NewGolonganService(repo)

		res, err := svc.Update(ctx, 1, &dto.UpdateGolonganRequest{
			Kategori: "PPPK", KodeRuang: "IX", NamaPangkat: "Lulusan S1",
		})

		require.NoError(t, err)
		assert.Equal(t, "PPPK", res.Kategori)
		assert.Equal(t, "IX", res.KodeRuang)
	})
}

// ==========================================================================
// BAGIAN 6: UNIT TEST - DELETE
// ==========================================================================

func TestGolonganService_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("Happy Path - Delete sukses", func(t *testing.T) {
		repo := &GolonganRepositoryMock{}
		svc := service.NewGolonganService(repo)

		err := svc.Delete(ctx, 1)

		require.NoError(t, err)
		assert.Equal(t, 1, repo.DeleteCallCount)
		assert.Equal(t, 1, repo.LastDeleteArg)
	})

	t.Run("Negative Path - Not Found", func(t *testing.T) {
		repo := &GolonganRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewGolonganService(repo)

		err := svc.Delete(ctx, 9999)

		assert.ErrorIs(t, err, apperror.ErrNotFound)
	})

	t.Run("Negative Path - Error DB lain", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		repo := &GolonganRepositoryMock{DeleteErr: dbErr}
		svc := service.NewGolonganService(repo)

		err := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err, dbErr)
	})

	t.Run("Idempotency - Delete dua kali", func(t *testing.T) {
		repo := &GolonganRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewGolonganService(repo)

		err1 := svc.Delete(ctx, 1)
		err2 := svc.Delete(ctx, 1)

		assert.ErrorIs(t, err1, apperror.ErrNotFound)
		assert.ErrorIs(t, err2, apperror.ErrNotFound)
		assert.Equal(t, 2, repo.DeleteCallCount)
	})

	t.Run("Boundary - ID nol dan negatif", func(t *testing.T) {
		repo := &GolonganRepositoryMock{DeleteErr: pgx.ErrNoRows}
		svc := service.NewGolonganService(repo)

		assert.ErrorIs(t, svc.Delete(ctx, 0), apperror.ErrNotFound)
		assert.ErrorIs(t, svc.Delete(ctx, -1), apperror.ErrNotFound)
	})
}
