package creds_test

import (
	"sort"
	"time"

	"github.com/concourse/concourse/atc/creds"
	"github.com/concourse/concourse/atc/creds/dummy"
	"github.com/concourse/concourse/vars"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("VariableLookupFromSecrets", func() {
	var (
		variables vars.Variables
	)

	BeforeEach(func() {
		secrets := dummy.NewSecretsFactory([]dummy.VarFlag{
			{
				Name: "a",
				Value: map[string]any{
					"b": map[any]any{
						"c": "foo",
					},
				},
			},
		}).NewSecrets()
		variables = creds.NewVariables(secrets, creds.SecretLookupParams{Team: "team", Pipeline: "pipeline"}, true)
	})

	Describe("Get", func() {
		It("traverses fields", func() {
			result, found, err := variables.Get(vars.Reference{Path: "a", Fields: []string{"b", "c"}})
			Expect(err).NotTo(HaveOccurred())
			Expect(found).To(BeTrue())

			Expect(result).To(Equal("foo"))
		})

		Context("when a field is missing", func() {
			It("errors", func() {
				_, _, err := variables.Get(vars.Reference{Path: "a", Fields: []string{"b", "d"}})
				Expect(err).To(HaveOccurred())
			})
		})
	})

	Describe("Prefetch", func() {
		It("batch-fetches transformed lookup paths", func() {
			batchSecrets := &batchPrefetchSecrets{}
			cachedSecrets := creds.NewCachedSecrets(batchSecrets, creds.SecretCacheConfig{
				Enabled:          true,
				Duration:         time.Minute,
				DurationNotFound: time.Minute,
				PurgeInterval:    time.Minute,
			})
			variables := creds.NewVariables(cachedSecrets, creds.SecretLookupParams{Team: "team", Pipeline: "pipeline"}, false)

			prefetcher, ok := variables.(vars.VariablesPrefetcher)
			Expect(ok).To(BeTrue())

			err := prefetcher.Prefetch([]vars.Reference{{Path: "alpha"}, {Path: "beta"}})
			Expect(err).NotTo(HaveOccurred())

			sort.Strings(batchSecrets.prefetchedPaths)
			Expect(batchSecrets.prefetchedPaths).To(Equal([]string{
				"/concourse/team/alpha",
				"/concourse/team/beta",
				"/concourse/team/pipeline/alpha",
				"/concourse/team/pipeline/beta",
			}))
		})

		It("does not prefetch when secrets are not cached", func() {
			batchSecrets := &batchPrefetchSecrets{}
			variables := creds.NewVariables(batchSecrets, creds.SecretLookupParams{Team: "team", Pipeline: "pipeline"}, false)

			prefetcher, ok := variables.(vars.VariablesPrefetcher)
			Expect(ok).To(BeTrue())

			err := prefetcher.Prefetch([]vars.Reference{{Path: "alpha"}, {Path: "beta"}})
			Expect(err).NotTo(HaveOccurred())
			Expect(batchSecrets.prefetchedPaths).To(BeEmpty())
		})
	})
})

type batchPrefetchSecrets struct {
	prefetchedPaths []string
}

func (s *batchPrefetchSecrets) Get(path string) (any, *time.Time, bool, error) {
	return nil, nil, false, nil
}

func (s *batchPrefetchSecrets) NewSecretLookupPaths(teamName string, pipelineName string, allowRootPath bool) []creds.SecretLookupPath {
	pipelineTemplate, _ := creds.BuildSecretTemplate("pipeline", "/concourse/{{.Team}}/{{.Pipeline}}/{{.Secret}}")
	teamTemplate, _ := creds.BuildSecretTemplate("team", "/concourse/{{.Team}}/{{.Secret}}")

	return []creds.SecretLookupPath{
		creds.NewSecretLookupWithTemplate(pipelineTemplate, teamName, pipelineName),
		creds.NewSecretLookupWithTemplate(teamTemplate, teamName, pipelineName),
	}
}

func (s *batchPrefetchSecrets) GetBatchWithParams(secretPaths []string, params creds.SecretLookupParams) (map[string]creds.BatchGetResult, error) {
	s.prefetchedPaths = append(s.prefetchedPaths, secretPaths...)
	results := make(map[string]creds.BatchGetResult, len(secretPaths))
	for _, path := range secretPaths {
		results[path] = creds.BatchGetResult{Found: false}
	}
	return results, nil
}
