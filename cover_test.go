package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/cover"
)

func TestGoGit(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "coverslim-*")
	require.NoError(t, err)

	origPath := "test_data/coverage.out"
	slimPath := filepath.Join(tmpDir, "coverage.slim")

	cv := NewCover()
	err = cv.Load(origPath)
	require.NoError(t, err)

	err = cv.Save(slimPath)
	require.NoError(t, err)

	orig, err := cover.ParseProfiles(origPath)
	require.NoError(t, err)

	slim, err := cover.ParseProfiles(slimPath)
	require.NoError(t, err)

	require.Equal(t, orig, slim)
}
