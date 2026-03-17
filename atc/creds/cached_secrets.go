package creds

import (
	"time"

	"github.com/patrickmn/go-cache"
)

type SecretCacheConfig struct {
	Enabled          bool          `long:"secret-cache-enabled" description:"Enable in-memory cache for secrets"`
	Duration         time.Duration `long:"secret-cache-duration" default:"1m" description:"If the cache is enabled, secret values will be cached for not longer than this duration (it can be less, if underlying secret lease time is smaller)"`
	DurationNotFound time.Duration `long:"secret-cache-duration-notfound" default:"10s" description:"If the cache is enabled, secret not found responses will be cached for this duration"`
	PurgeInterval    time.Duration `long:"secret-cache-purge-interval" default:"10m" description:"If the cache is enabled, expired items will be removed on this interval"`
}

type CachedSecrets struct {
	secrets     Secrets
	cacheConfig SecretCacheConfig
	cache       *cache.Cache
}

type CacheEntry struct {
	value      any
	expiration *time.Time
	found      bool
}

func NewCachedSecrets(secrets Secrets, cacheConfig SecretCacheConfig) *CachedSecrets {
	// Create a cache with:
	// - default expiration time for entries set to 'cacheConfig.Duration'
	// - purges expired items regularly, on every `cacheConfig.PurgeInterval` after creation
	return &CachedSecrets{
		secrets:     secrets,
		cacheConfig: cacheConfig,
		cache:       cache.New(cacheConfig.Duration, cacheConfig.PurgeInterval),
	}
}

func (cs *CachedSecrets) Get(secretPath string) (any, *time.Time, bool, error) {
	return cs.GetWithParams(secretPath, SecretLookupParams{})
}

func (cs *CachedSecrets) NewSecretLookupPaths(teamName string, pipelineName string, allowRootPath bool) []SecretLookupPath {
	return cs.NewSecretLookupPathsWithParams(SecretLookupParams{Team: teamName, Pipeline: pipelineName}, allowRootPath)
}

func (cs *CachedSecrets) GetWithParams(secretPath string, context SecretLookupParams) (any, *time.Time, bool, error) {
	// if there is a corresponding entry in the cache, return it
	entry, found := cs.cache.Get(secretPath)
	if found {
		result := entry.(CacheEntry)
		return result.value, result.expiration, result.found, nil
	}

	// otherwise, let's make a request to the underlying secret manager
	value, expiration, found, err := GetWithParams(cs.secrets, secretPath, context)

	// we don't want to cache errors, let the errors be retried the next time around
	if err != nil {
		return nil, nil, false, err
	}

	// here we want to cache secret value, expiration, and found flag too
	// meaning that "secret not found" responses will be cached too!
	entry = CacheEntry{value: value, expiration: expiration, found: found}

	if found {
		// take default cache ttl
		duration := cs.cacheConfig.Duration
		if expiration != nil {
			// if secret lease time expires sooner, make duration smaller than default duration
			// also if the duration is less than or equal to 0, use default duration (it would cache forever)
			itemDuration := time.Until(*expiration)
			if itemDuration < duration && itemDuration > 0 {
				duration = itemDuration
			}
		}
		cs.cache.Set(secretPath, entry, duration)
	} else {
		cs.cache.Set(secretPath, entry, cs.cacheConfig.DurationNotFound)
	}

	return value, expiration, found, nil
}

func (cs *CachedSecrets) NewSecretLookupPathsWithParams(context SecretLookupParams, allowRootPath bool) []SecretLookupPath {
	return NewSecretLookupPathsWithParams(cs.secrets, context, allowRootPath)
}

func (cs *CachedSecrets) GetBatchWithParams(secretPaths []string, context SecretLookupParams) (map[string]BatchGetResult, error) {
	results := make(map[string]BatchGetResult, len(secretPaths))
	missing := []string{}
	seen := map[string]struct{}{}

	for _, path := range secretPaths {
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}

		if cached, found := cs.cache.Get(path); found {
			entry := cached.(CacheEntry)
			results[path] = BatchGetResult{Value: entry.value, Expiration: entry.expiration, Found: entry.found}
			continue
		}

		missing = append(missing, path)
	}

	if len(missing) == 0 {
		return results, nil
	}

	underlyingBatchGetter, ok := cs.secrets.(BatchGetSecretsWithParams)
	if ok {
		batchResults, err := underlyingBatchGetter.GetBatchWithParams(missing, context)
		if err != nil {
			return nil, err
		}

		for _, path := range missing {
			result, found := batchResults[path]
			if !found {
				result = BatchGetResult{Found: false}
			}

			cs.cacheResult(path, result)
			results[path] = result
		}

		return results, nil
	}

	for _, path := range missing {
		value, expiration, found, err := GetWithParams(cs.secrets, path, context)
		if err != nil {
			return nil, err
		}

		result := BatchGetResult{Value: value, Expiration: expiration, Found: found}
		cs.cacheResult(path, result)
		results[path] = result
	}

	return results, nil
}

func (cs *CachedSecrets) cacheResult(secretPath string, result BatchGetResult) {
	entry := CacheEntry{value: result.Value, expiration: result.Expiration, found: result.Found}

	if result.Found {
		duration := cs.cacheConfig.Duration
		if result.Expiration != nil {
			itemDuration := time.Until(*result.Expiration)
			if itemDuration < duration && itemDuration > 0 {
				duration = itemDuration
			}
		}
		cs.cache.Set(secretPath, entry, duration)
	} else {
		cs.cache.Set(secretPath, entry, cs.cacheConfig.DurationNotFound)
	}
}
