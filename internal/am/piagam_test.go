package am

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizePiagamStatus(t *testing.T) {
	st, err := normalizePiagamStatus("", true)
	require.NoError(t, err)
	assert.Equal(t, PiagamStatusTersedia, st)

	st, err = normalizePiagamStatus("", false)
	require.NoError(t, err)
	assert.Equal(t, PiagamStatusMenungguTerbit, st)

	st, err = normalizePiagamStatus("Tersedia", false)
	require.NoError(t, err)
	assert.Equal(t, PiagamStatusTersedia, st)

	st, err = normalizePiagamStatus("menunggu_terbit", true)
	require.NoError(t, err)
	assert.Equal(t, PiagamStatusMenungguTerbit, st)

	_, err = normalizePiagamStatus("tidak_valid", false)
	require.Error(t, err)
}
