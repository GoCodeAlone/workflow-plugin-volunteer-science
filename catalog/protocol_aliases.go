package catalog

import core "github.com/GoCodeAlone/workflow-plugin-compute-core/protocol"

const (
	Version = core.Version

	ExecutionSandboxedContainer = core.ExecutionSandboxedContainer
	ProofArtifactHash           = core.ProofArtifactHash

	UpstreamClientConformanceShapeOnly  = core.UpstreamClientConformanceShapeOnly
	UpstreamClientConformanceRealClient = core.UpstreamClientConformanceRealClient
)

type (
	ProviderUpstreamClientRequirement = core.ProviderUpstreamClientRequirement
	ProviderUpstreamImagePolicy       = core.ProviderUpstreamImagePolicy
)

var DefaultProviderRuntimeProfile = core.DefaultProviderRuntimeProfile
