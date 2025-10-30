package cache

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockDirFinder struct {
	dir string
}

func (m mockDirFinder) cacheDir() (string, error) {
	return m.dir, nil
}

func TestCache(t *testing.T) {

	cacheDir, err := os.MkdirTemp("", "cache-test")
	assert.NoError(t, err)
	testDirFinder := &mockDirFinder{
		dir: cacheDir,
	}
	defer func() {
		os.RemoveAll(cacheDir)
	}()

	err = set(testDirFinder, "some-int", 7)
	assert.NoError(t, err)

	res, ok, err := get[int](testDirFinder, "unset-int")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, 0, res)

	res, ok, err = get[int](testDirFinder, "some-int")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, 7, res)

	err = set(testDirFinder, "some-string", "a string")
	assert.NoError(t, err)

	resString, ok, err := get[string](testDirFinder, "unset-string")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, "", resString)

	resString, ok, err = get[string](testDirFinder, "some-string")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "a string", resString)

	res, ok, err = get[int](testDirFinder, "some-string")
	assert.Error(t, err)
	assert.False(t, ok)
	assert.Equal(t, 0, res)

	type complicatedType map[string][]string

	var complicatedTypeValue complicatedType = map[string][]string{
		"foo": {
			"hello",
			"goodbye",
		},
	}

	err = set(testDirFinder, "some-complicated", complicatedTypeValue)
	assert.NoError(t, err)

	resComplicated, ok, err := get[complicatedType](testDirFinder, "some-complicated")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, complicatedTypeValue, resComplicated)

}
