package service

import (
	"testing"
	"time"

	"si-pesona-backend/internal/utils/tanggalwita"

	"github.com/stretchr/testify/require"
)

func TestEvaluateTemporalWITA(t *testing.T) {
	today := tanggalwita.Today()
	yesterday := today.AddDate(0, 0, -1)
	tomorrow := today.AddDate(0, 0, 1)
	ref := today.AddDate(0, 0, -1)

	d := EvaluateTemporal(tomorrow, nil)
	require.True(t, d.IsPostDate)
	require.False(t, d.IsBackdate)

	d = EvaluateTemporal(yesterday, &ref)
	require.True(t, d.IsBackdate)
	require.False(t, d.IsSusulan)

	d = EvaluateTemporal(today, &ref)
	require.True(t, d.IsSusulan)
	require.True(t, d.NeedsAuditReason())

	_, err := validateTemporalPublish("admin", today, &ref, "")
	require.Error(t, err)
	_, err = validateTemporalPublish("operator", today, &ref, "susulan")
	require.NoError(t, err)
	_, err = validateTemporalPublish("admin", tomorrow, nil, "x")
	require.Error(t, err)
	_, err = validateTemporalPublish("operator", yesterday, nil, "backdate")
	require.Error(t, err)
	_, err = validateTemporalPublish("admin", yesterday, nil, "backdate")
	require.NoError(t, err)
}

func TestTemporalDoesNotUseUTCPlain(t *testing.T) {
	// Ensure dates are represented in WITA calendar day, not server local UTC.
	d := time.Date(2027, 1, 1, 23, 30, 0, 0, time.UTC) // 2027-01-02 07:30 WITA
	require.Equal(t, 2, tanggalwita.Normalize(d).Day())
}
