package creds

import "time"

// BatchGetResult captures a single secret lookup result in a batch request.
type BatchGetResult struct {
	Value      any
	Expiration *time.Time
	Found      bool
}

// BatchGetSecretsWithParams is an optional extension interface for secret
// managers that can fetch multiple secret paths in a single operation.
type BatchGetSecretsWithParams interface {
	GetBatchWithParams(secretPaths []string, params SecretLookupParams) (map[string]BatchGetResult, error)
}
