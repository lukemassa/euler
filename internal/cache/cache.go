package cache

import (
	"os"
	"path"
	"path/filepath"

	"github.com/goccy/go-yaml"
	log "github.com/lukemassa/clilog"
)

const (
	cachePath = "domain-baseline-config/cache.yaml"
)

var defaultCacheFiler = userCacheFile{}

type data struct {
	Cache cacheContent `yaml:"cache"`
}

type cacheContent map[string]any

type cacheFiler interface {
	file() (string, error)
}

type userCacheFile struct{}

func (c userCacheFile) file() (string, error) {
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return path.Join(userCacheDir, cachePath), nil
}

func Get[T any](key string) (T, bool) {
	res, ok, err := get[T](defaultCacheFiler, key)
	if err != nil {
		log.Warnf("Failed to get %s: %v", key, err)
	}
	return res, ok
}

func Set[T any](key string, value T) {
	err := set(defaultCacheFiler, key, value)
	if err != nil {
		log.Warnf("Failed to set %s: %v", key, err)
	}
}

func get[T any](c cacheFiler, key string) (T, bool, error) {
	var zero T
	fileName, err := c.file()
	if err != nil {
		return zero, false, err
	}
	data, err := getCacheFileContent(fileName)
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

func set[T any](c cacheFiler, key string, value T) error {
	fileName, err := c.file()
	if err != nil {
		return err
	}
	data, err := getCacheFileContent(fileName)
	if err != nil {
		return err
	}
	if data == nil {
		data = make(map[string]any)
	}

	data[key] = value
	return setCacheFileContent(fileName, data)
}

func getCacheFileContent(fileName string) (cacheContent, error) {

	yamlContents, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var d data
	err = yaml.Unmarshal(yamlContents, &d)
	if err != nil {
		return nil, err
	}
	return d.Cache, nil
}

func setCacheFileContent(fileName string, content cacheContent) error {
	data := data{
		Cache: content,
	}
	dir := filepath.Dir(fileName)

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

	yamlContent, err := yaml.Marshal(&data)
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, yamlContent, 0644)
}
