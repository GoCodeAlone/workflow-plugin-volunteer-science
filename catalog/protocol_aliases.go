package catalog

import core "github.com/GoCodeAlone/workflow-plugin-compute-core/protocol"

const (
	Version = core.Version

	NetworkModeWarmService = core.NetworkModeWarmService
	NetworkModeDirect      = core.NetworkModeDirect

	WorkloadService = core.WorkloadService

	ExecutionSandboxedContainer = core.ExecutionSandboxedContainer
	ProofArtifactHash           = core.ProofArtifactHash

	UpstreamClientConformanceShapeOnly  = core.UpstreamClientConformanceShapeOnly
	UpstreamClientConformanceRealClient = core.UpstreamClientConformanceRealClient
)

type (
	NetworkOperatingMode = core.NetworkOperatingMode
	NetworkMode          = core.NetworkMode
	WorkloadKind         = core.WorkloadKind

	ExecutionSecurityTier = core.ExecutionSecurityTier
	ProofTier             = core.ProofTier

	ProviderContract        = core.ProviderContract
	ProviderRuntimeContract = core.ProviderRuntimeContract
	ProviderRuntimeProfile  = core.ProviderRuntimeProfile

	ProviderUpstreamClientRequirement = core.ProviderUpstreamClientRequirement
	ProviderUpstreamImagePolicy       = core.ProviderUpstreamImagePolicy
)

var DefaultProviderRuntimeProfile = core.DefaultProviderRuntimeProfile
