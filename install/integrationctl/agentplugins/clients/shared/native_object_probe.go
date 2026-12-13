package shared

import (
	"fmt"
	"os"

	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/adapters/nativeconfig"
	"github.com/777genius/plugin-kit-ai/install/integrationctl/agentplugins/domain"
)

// ProbeSkillDirectory reads one managed skill directory for plan-based
// recovery. Only a real directory whose DigestSkillDirectory equals the
// object's ManagedDigest is exact; a symlink, file or other tree differs.
func ProbeSkillDirectory(object domain.NativeObjectOwnership) (domain.NativeObjectPresence, error) {
	info, err := os.Lstat(object.Path)
	if os.IsNotExist(err) {
		return domain.NativeObjectAbsent, nil
	}
	if err != nil {
		return "", fmt.Errorf("inspect skill %q: %w", object.LogicalName, err)
	}
	if !info.IsDir() {
		return domain.NativeObjectDifferent, nil
	}
	digest, err := DigestSkillDirectory(object.Path)
	if err != nil {
		return "", fmt.Errorf("inspect skill %q: %w", object.LogicalName, err)
	}
	if digest != object.ManagedDigest {
		return domain.NativeObjectDifferent, nil
	}
	return domain.NativeObjectExact, nil
}

// ProbeMCPEntry reads one native MCP entry through the kernel's strict
// ownership check. The receipt must describe exactly the object's digest.
func ProbeMCPEntry(kernel nativeconfig.Kernel, paths nativeconfig.Paths, receipt *nativeconfig.Receipt) (domain.NativeObjectPresence, error) {
	if receipt == nil {
		return "", fmt.Errorf("MCP probe requires the object's receipt")
	}
	present, exact, err := kernel.Inspect(paths, receipt.Codec, receipt.Name, receipt)
	switch {
	case err != nil:
		return "", fmt.Errorf("inspect MCP server %q: %w", receipt.Name, err)
	case !present:
		return domain.NativeObjectAbsent, nil
	case exact:
		return domain.NativeObjectExact, nil
	default:
		return domain.NativeObjectDifferent, nil
	}
}
