package cache

import "time"

type Cache interface {
	Close() error
	Get(key string) (string, error)
	Set(key string, value interface{}, expiration time.Duration) error
	GetValues(key string) ([]string, error)
	SetValues(key string, value []string, expiration time.Duration) error
	Del(key string) error
	ExecutePipeGet(keys []string) (map[string]string, error) 
	ExecutePipeSet(keyValueStore map[string]interface{}, expiration time.Duration) (error)
	ExecutePipeGetValues(keys []string) (map[string][]string, error)
	ExecutePipeSetValues(keyValueStore map[string][]string, expiration time.Duration) error
}
