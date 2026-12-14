package policies

import (
	"strings"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
)

const (
	harnessFindingDomain = "harness"
	findingDetected      = "detected"
	findingInferred      = "inferred"
)

// HarnessSupportOf joins what an adapter declares with what harness discovery recorded. A harness
// counts as detected when a finding of the harness domain names it, detected or inferred, and the
// version is the one the finding reported, when one did.
func HarnessSupportOf(adapter entities.Adapter, record entities.DiscoveryRecord) entities.HarnessSupport {
	support := entities.HarnessSupport{
		Harness: adapter.Harness, Name: adapter.Name, Level: adapter.Level, Verification: adapter.Verification,
		Supported: []string{}, Unsupported: []string{}, Limitations: append([]string{}, adapter.Limitations...),
	}
	for _, capability := range adapter.Capabilities {
		support = withCapability(support, capability)
	}
	for _, finding := range record.Findings {
		support = withFinding(support, finding)
	}
	return support
}

func withCapability(support entities.HarnessSupport, capability entities.AdapterCapability) entities.HarnessSupport {
	if capability.Supported {
		support.Supported = append(support.Supported, capability.ID)
		return support
	}
	support.Unsupported = append(support.Unsupported, capability.ID)
	return support
}

func withFinding(support entities.HarnessSupport, finding entities.DiscoveryFinding) entities.HarnessSupport {
	found := finding.Status == findingDetected || finding.Status == findingInferred
	if finding.Domain != harnessFindingDomain || !found || !strings.HasSuffix(finding.ID, "."+support.Harness) {
		return support
	}
	support.Detected = true
	if support.Version == "" {
		support.Version = finding.Version
	}
	return support
}
