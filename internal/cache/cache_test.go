package cache

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockCacheFiler struct {
	filename string
}

func (m mockCacheFiler) file() (string, error) {
	return m.filename, nil
}

func TestCache(t *testing.T) {

	cacheFile, err := os.CreateTemp("", "cache-test")
	assert.NoError(t, err)
	testCacheFiler := &mockCacheFiler{
		filename: cacheFile.Name(),
	}
	defer func() {
		os.Remove(cacheFile.Name())
	}()

	err = set(testCacheFiler, "integer", "bar", 7)
	assert.NoError(t, err)

	res, ok, err := get[int](testCacheFiler, "integer", "baz")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, 0, res)

	res, ok, err = get[int](testCacheFiler, "integer", "bar")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, 7, res)

	err = set(testCacheFiler, "string", "bar", "a string")
	assert.NoError(t, err)

	resString, ok, err := get[string](testCacheFiler, "string", "baz")
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, "", resString)

	resString, ok, err = get[string](testCacheFiler, "string", "bar")
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "a string", resString)

}
