package vars

// VariablesPrefetcher is an optional extension interface for variable
// providers that can prefetch a batch of references before interpolation.
type VariablesPrefetcher interface {
	Prefetch([]Reference) error
}
