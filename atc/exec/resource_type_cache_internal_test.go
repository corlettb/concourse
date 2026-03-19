package exec

import (
	"github.com/concourse/concourse/atc"
	"github.com/concourse/concourse/atc/runtime"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("resource type cache", func() {
	BeforeEach(func() {
		atc.ResourceTypeCacheRootPath = ""
		atc.ResourceTypeCacheMountPath = ""
	})

	It("configures mount and metadata env for custom resource type containers", func() {
		atc.ResourceTypeCacheRootPath = "/mnt/concourse_cache"
		atc.ResourceTypeCacheMountPath = "/mnt/cache"

		spec := runtime.ContainerSpec{}
		configureResourceTypeCache(&spec, "main team", "register-image", true)

		Expect(spec.ResourceTypeCacheHostPath).To(Equal("/mnt/concourse_cache/main_team/register-image"))
		Expect(spec.ResourceTypeCacheMountPath).To(Equal("/mnt/cache"))
		Expect(spec.Env).To(ContainElement("CONCOURSE_RESOURCE_TYPE_CACHE_DIR=/mnt/cache"))
		Expect(spec.Env).To(ContainElement("CONCOURSE_RESOURCE_TYPE_CACHE_TEAM=main_team"))
		Expect(spec.Env).To(ContainElement("CONCOURSE_RESOURCE_TYPE_CACHE_RESOURCE_TYPE=register-image"))
	})

	It("does nothing when feature is disabled or resource type is not custom", func() {
		atc.ResourceTypeCacheRootPath = "/mnt/concourse_cache"
		spec := runtime.ContainerSpec{}

		configureResourceTypeCache(&spec, "team", "resource-type", false)

		Expect(spec.ResourceTypeCacheHostPath).To(BeEmpty())
		Expect(spec.ResourceTypeCacheMountPath).To(BeEmpty())
		Expect(spec.Env).To(BeEmpty())
	})
})
