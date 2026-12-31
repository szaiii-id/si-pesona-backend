package service

import (
	"testing"

	"si-pesona-backend/internal/apperror"
	"si-pesona-backend/internal/repository"

	"github.com/stretchr/testify/require"
)

func TestMapPengajuanCutiError_NomorSuratDuplikatConflict(t *testing.T) {
	err := mapPengajuanCutiError(repository.ErrNomorSuratDuplikat)
	require.Error(t, err)
	require.ErrorIs(t, err, apperror.ErrDuplicateData)
	require.Contains(t, err.Error(), "nomor surat keluar")
}
