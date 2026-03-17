package creds_test

import (
	"github.com/concourse/concourse/atc"
	"github.com/concourse/concourse/atc/creds"
	"github.com/concourse/concourse/vars"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type prefetchAwareVars struct {
	values      vars.StaticVariables
	prefetchErr error
}

func (v prefetchAwareVars) Get(ref vars.Reference) (any, bool, error) {
	return v.values.Get(ref)
}

func (v prefetchAwareVars) List() ([]vars.Reference, error) {
	return v.values.List()
}

func (v prefetchAwareVars) Prefetch(_ []vars.Reference) error {
	return v.prefetchErr
}

var _ = Describe("creds prefetch feature flag", func() {
	BeforeEach(func() {
		atc.EnableSecretVarPrefetch = false
	})

	AfterEach(func() {
		atc.EnableSecretVarPrefetch = false
	})

	It("does not prefetch when the feature flag is disabled", func() {
		variables := prefetchAwareVars{
			values: vars.StaticVariables{"key": "value"},
			prefetchErr: vars.UndefinedVarsError{Vars: []string{"key"}},
		}

		result, err := creds.NewString(variables, "((key))").Evaluate()
		Expect(err).NotTo(HaveOccurred())
		Expect(result).To(Equal("value"))
	})

	It("prefetches when the feature flag is enabled", func() {
		atc.EnableSecretVarPrefetch = true

		variables := prefetchAwareVars{
			values: vars.StaticVariables{"key": "value"},
			prefetchErr: vars.UndefinedVarsError{Vars: []string{"key"}},
		}

		_, err := creds.NewString(variables, "((key))").Evaluate()
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("undefined vars: key"))
	})
})
