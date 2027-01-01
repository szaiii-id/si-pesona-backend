package excel

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFormatRentangTanggalPerjalananLengkap(t *testing.T) {
	d := func(y int, m time.Month, day int) time.Time {
		return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
	}
	require.Equal(t, "", FormatRentangTanggalPerjalananLengkap(time.Time{}, time.Time{}))
	require.Equal(t, "10 Desember 2027", FormatRentangTanggalPerjalananLengkap(d(2027, 12, 10), d(2027, 12, 10)))
	require.Equal(t, "10-12 Desember 2027", FormatRentangTanggalPerjalananLengkap(d(2027, 12, 10), d(2027, 12, 12)))
	require.Equal(t, "30 Oktober - 2 November 2027", FormatRentangTanggalPerjalananLengkap(d(2027, 10, 30), d(2027, 11, 2)))
	require.Equal(t, "30 Desember 2027 - 2 Januari 2028", FormatRentangTanggalPerjalananLengkap(d(2027, 12, 30), d(2028, 1, 2)))
}
