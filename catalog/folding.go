package catalog

const volunteerSciencePluginID = "workflow-plugin-volunteer-science"

func FoldingUpstreamClientRequirement() ProviderUpstreamClientRequirement {
	runtime := DefaultProviderRuntimeProfile("service-sandboxed-container", ExecutionSandboxedContainer, ProofArtifactHash)
	return ProviderUpstreamClientRequirement{
		ProtocolVersion:       Version,
		PluginID:              volunteerSciencePluginID,
		ProviderID:            "folding-at-home",
		ContractID:            "folding-at-home.client.v1",
		Version:               "v1.0.0",
		RuntimeProfileID:      runtime.ID,
		ConformanceProfile:    "upstream-client-v1",
		DefaultConformance:    UpstreamClientConformanceShapeOnly,
		RealClientConformance: UpstreamClientConformanceRealClient,
		UpstreamClientName:    "FAHClient",
		VersionProbeCommand:   []string{"FAHClient", "--version"},
		ImagePolicy: ProviderUpstreamImagePolicy{
			DigestPinnedImageRequired: true,
			RecommendedImageRef:       "foldingathome/fah-gpu@sha256:<digest>",
			KnownImageRefs: []string{
				"foldingathome/fah-gpu@sha256:<digest>",
				"foldingathome/fah-gpu-amd@sha256:<digest>",
			},
		},
		RequiredEvidence: []string{
			"digest-pinned OCI image reference",
			"artifact:// provider conformance evidence with sha256 digest",
			"upstream-client-v1 version probe artifact",
		},
		Notes: []string{
			"Folding@home real-client promotion requires a digest-pinned FAHClient image and stored version evidence",
			"shape-only remains the default until real upstream-client-v1 evidence is attached to the provider contract",
		},
	}
}
