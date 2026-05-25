package internal_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/GoCodeAlone/workflow-plugin-volunteer-science/catalog"
	"github.com/GoCodeAlone/workflow-plugin-volunteer-science/internal"
	sdk "github.com/GoCodeAlone/workflow/plugin/external/sdk"
)

func TestNewPlugin_ImplementsPluginProvider(t *testing.T) {
	var _ sdk.PluginProvider = internal.NewPlugin()
}

func TestManifest_HasRequiredFields(t *testing.T) {
	m := internal.NewPlugin().Manifest()
	if m.Name == "" {
		t.Error("manifest Name is empty")
	}
	if m.Version == "" {
		t.Error("manifest Version is empty — build-time ldflags injection missing")
	}
	if m.Description == "" {
		t.Error("manifest Description is empty")
	}
	if strings.Contains(m.Description, "TEMPLATE") || strings.Contains(strings.ToLower(m.Description), "scaffold") {
		t.Fatalf("manifest still carries scaffold placeholder text: %q", m.Description)
	}
}

func TestPluginJSON_AdvertisesProviderCatalogOnly(t *testing.T) {
	data, err := os.ReadFile("../plugin.json")
	if err != nil {
		t.Fatalf("read plugin.json: %v", err)
	}
	var manifest struct {
		Name         string   `json:"name"`
		Description  string   `json:"description"`
		Type         string   `json:"type"`
		Private      bool     `json:"private"`
		Keywords     []string `json:"keywords"`
		Capabilities struct {
			ConfigProvider bool     `json:"configProvider"`
			ModuleTypes    []string `json:"moduleTypes"`
			StepTypes      []string `json:"stepTypes"`
			TriggerTypes   []string `json:"triggerTypes"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse plugin.json: %v", err)
	}
	if manifest.Name != "workflow-plugin-volunteer-science" || manifest.Type != "external" || manifest.Private {
		t.Fatalf("unexpected plugin identity: %+v", manifest)
	}
	joined := strings.Join(append(manifest.Keywords, manifest.Description), " ")
	if strings.Contains(joined, "TEMPLATE") || strings.Contains(strings.ToLower(joined), "scaffold") {
		t.Fatalf("plugin.json still carries scaffold placeholder text: %s", joined)
	}
	if manifest.Capabilities.ConfigProvider ||
		len(manifest.Capabilities.ModuleTypes) != 0 ||
		len(manifest.Capabilities.StepTypes) != 0 ||
		len(manifest.Capabilities.TriggerTypes) != 0 {
		t.Fatalf("volunteer science provider catalog should not advertise runtime capabilities: %+v", manifest.Capabilities)
	}
	if !slices.Contains(manifest.Keywords, "provider-catalog") || !slices.Contains(manifest.Keywords, "workflow-compute") {
		t.Fatalf("provider-catalog keywords missing: %+v", manifest.Keywords)
	}
}

func TestFoldingUpstreamClientRequirement_DocumentsImagePolicy(t *testing.T) {
	req := catalog.FoldingUpstreamClientRequirement()
	if err := req.Validate(); err != nil {
		t.Fatalf("folding requirement invalid: %v", err)
	}
	if req.ProtocolVersion != catalog.Version || req.PluginID != "workflow-plugin-volunteer-science" {
		t.Fatalf("folding requirement identity: %+v", req)
	}
	if req.ProviderID != "folding-at-home" || req.UpstreamClientName != "FAHClient" || req.ImagePolicy.RecommendedImageRef != "foldingathome/fah-gpu@sha256:<digest>" {
		t.Fatalf("folding upstream requirement: %+v", req)
	}
	if req.DefaultConformance != catalog.UpstreamClientConformanceShapeOnly || req.RealClientConformance != catalog.UpstreamClientConformanceRealClient {
		t.Fatalf("folding conformance policy: %+v", req)
	}
	if req.ImagePolicy.OperatorSuppliedImageRequired {
		t.Fatalf("folding should advertise its known image family: %+v", req.ImagePolicy)
	}
	if len(req.ImagePolicy.KnownImageRefs) < 2 || req.ImagePolicy.KnownImageRefs[1] != "foldingathome/fah-gpu-amd@sha256:<digest>" {
		t.Fatalf("folding upstream requirement should include CPU/GPU image-family guidance: %+v", req.ImagePolicy)
	}
}

func TestFoldingProviderContract_DocumentsWarmServiceRuntime(t *testing.T) {
	contract := catalog.FoldingProviderContract(
		"folding-at-home-client-v1",
		"v1.0.0",
		"sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	)
	if err := contract.Validate(); err != nil {
		t.Fatalf("folding provider contract invalid: %v", err)
	}
	if contract.ProtocolVersion != catalog.Version ||
		contract.PluginID != "workflow-plugin-volunteer-science" ||
		contract.ProviderID != "folding-at-home" ||
		contract.ContractID != "folding-at-home.client.v1" ||
		contract.Version != "v1.0.0" {
		t.Fatalf("folding provider contract identity: %+v", contract)
	}
	if contract.OperatingModes[0] != catalog.NetworkModeWarmService ||
		contract.WorkloadKinds[0] != string(catalog.WorkloadService) ||
		contract.ExecutorProviders[0] != "service-sandboxed-container" ||
		contract.NetworkModes[0] != catalog.NetworkModeDirect {
		t.Fatalf("folding provider contract runtime envelope: %+v", contract)
	}
	if len(contract.RuntimeContract.Profiles) != 1 {
		t.Fatalf("runtime profiles: %+v", contract.RuntimeContract)
	}
	runtime := contract.RuntimeContract.Profiles[0]
	if runtime.ExecutorProvider != "service-sandboxed-container" ||
		runtime.ExecutionSecurityTier != catalog.ExecutionSandboxedContainer ||
		runtime.ProofTier != catalog.ProofArtifactHash ||
		runtime.UpstreamClientConformance != catalog.UpstreamClientConformanceShapeOnly {
		t.Fatalf("folding runtime profile: %+v", runtime)
	}
}
