package atc

var (
	// ResourceTypeCacheRootPath is the worker host path mounted into resource
	// type check/get/put containers when configured.
	ResourceTypeCacheRootPath string

	// ResourceTypeCacheMountPath is the in-container path where
	// ResourceTypeCacheRootPath will be mounted.
	ResourceTypeCacheMountPath string
)
