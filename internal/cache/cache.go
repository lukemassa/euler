package cache

import (
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
	log "github.com/lukemassa/clilog"
)

const (
	cacheSubdir   = "domain-baseline-config"
	cacheFileName = "cache.yaml"
)

var defaultCacheDirFinder = userCacheDirFinder{}

type cacheContent map[string]any

type dirFinder interface {
	cacheDir() (string, error)
}

type userCacheDirFinder struct{}

func (u userCacheDirFinder) cacheDir() (string, error) {
	return os.UserCacheDir()
}

func Get[T any](key string) (T, bool) {
	res, ok, err := get[T](defaultCacheDirFinder, key)
	if err != nil {
		log.Warnf("Failed to get %s: %v", key, err)
	}
	return res, ok
}
func getCacheFile(d dirFinder) (string, error) {
	cacheDir, err := d.cacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cacheDir, cacheSubdir, cacheFileName), nil
}

func Set[T any](key string, value T) {
	err := set(defaultCacheDirFinder, key, value)
	if err != nil {
		log.Warnf("Failed to set %s: %v", key, err)
	}
}

func get[T any](d dirFinder, key string) (T, bool, error) {
	var zero T
	cacheFile, err := getCacheFile(d)
	if err != nil {
		return zero, false, err
	}
	data, err := getCacheFileContent(cacheFile)
	if err != nil {
		return zero, false, err
	}
	if data == nil {
		return zero, false, nil
	}

	res, ok := data[key]
	if !ok {
		return zero, false, nil
	}
	// marshal/unmarshal to turn it into the type we want
	// otherwise it'll be whatever type yaml guessed it was coming out of yaml (maybe uint64 instead of int, etc)
	var resAsT T
	resAsBytes, err := yaml.Marshal(res)
	if err != nil {
		return zero, false, err
	}
	err = yaml.Unmarshal(resAsBytes, &resAsT)
	if err != nil {
		return zero, false, err
	}
	return resAsT, ok, nil
}

func set[T any](d dirFinder, key string, value T) error {
	cacheFile, err := getCacheFile(d)
	if err != nil {
		return err
	}
	data, err := getCacheFileContent(cacheFile)
	if err != nil {
		return err
	}
	if data == nil {
		data = make(map[string]any)
	}

	data[key] = value
	return setCacheFileContent(cacheFile, data)
}

func getCacheFileContent(cacheFile string) (cacheContent, error) {

	yamlContents, err := os.ReadFile(cacheFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var data cacheContent
	err = yaml.Unmarshal(yamlContents, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func setCacheFileContent(cacheFile string, content cacheContent) error {

	dir := filepath.Dir(cacheFile)

	// Assert parent dir exists
	if _, err := os.Stat(dir); err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return err
		}
	}

	yamlContent, err := yaml.Marshal(&content)
	if err != nil {
		return err
	}

	// Write to a temp file then overwrite, for atomicity
	tmpFile, err := os.CreateTemp(dir, filepath.Base(cacheFile)+".tmp-*")
	if err != nil {
		return err
	}
	tmpFileName := tmpFile.Name()
	defer func() {
		tmpFile.Close()
		os.Remove(tmpFileName)
	}()

	_, err = tmpFile.Write(yamlContent)
	if err != nil {
		return err
	}

	return os.Rename(tmpFileName, cacheFile)
}
