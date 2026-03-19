package exec

import (
	"path/filepath"
	"strings"
	"unicode"

	"github.com/concourse/concourse/atc"
	"github.com/concourse/concourse/atc/runtime"
)

func configureResourceTypeCache(spec *runtime.ContainerSpec, teamName, resourceType string, enabled bool) {
	if !enabled || atc.ResourceTypeCacheRootPath == "" {
		return
	}

	mountPath := atc.ResourceTypeCacheMountPath
	if mountPath == "" {
		mountPath = "/mnt/cache"
	}

	cleanTeam := sanitizeCachePathSegment(teamName)
	cleanResourceType := sanitizeCachePathSegment(resourceType)
	hostCachePath := filepath.Join(atc.ResourceTypeCacheRootPath, cleanTeam, cleanResourceType)

	spec.ResourceTypeCacheHostPath = hostCachePath
	spec.ResourceTypeCacheMountPath = mountPath

	setOrAppendEnv(spec, "CONCOURSE_RESOURCE_TYPE_CACHE_DIR", mountPath)
	setOrAppendEnv(spec, "CONCOURSE_RESOURCE_TYPE_CACHE_TEAM", cleanTeam)
	setOrAppendEnv(spec, "CONCOURSE_RESOURCE_TYPE_CACHE_RESOURCE_TYPE", cleanResourceType)
}

func sanitizeCachePathSegment(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "unknown"
	}

	var b strings.Builder
	b.Grow(len(s))

	for _, ch := range s {
		switch {
		case unicode.IsLetter(ch), unicode.IsDigit(ch), ch == '-', ch == '_', ch == '.':
			b.WriteRune(ch)
		default:
			b.WriteByte('_')
		}
	}

	clean := strings.Trim(b.String(), "._-")
	if clean == "" {
		return "unknown"
	}

	return clean
}

func setOrAppendEnv(spec *runtime.ContainerSpec, key, value string) {
	prefix := key + "="
	for i, env := range spec.Env {
		if strings.HasPrefix(env, prefix) {
			spec.Env[i] = prefix + value
			return
		}
	}

	spec.Env = append(spec.Env, prefix+value)
}
