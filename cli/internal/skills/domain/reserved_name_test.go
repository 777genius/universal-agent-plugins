package domain

import "testing"

func TestValidateSkillNameMatchesPortableArtifactContract(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"con", "PrN", "AUX", "nul", "COM1", "com9", "LpT1", "lpt9"} {
		if err := ValidateSkillName(name); err == nil {
			t.Errorf("accepted reserved skill name %q", name)
		}
		if _, err := CanonicalArtifactPath("commands/" + name + ".md"); err == nil {
			t.Errorf("accepted reserved artifact name %q", name)
		}
	}
	for _, name := range []string{"console", "COM0", "COM10", "lpt0", "lpt10", "my-con", "demo_1"} {
		if err := ValidateSkillName(name); err != nil {
			t.Errorf("rejected valid skill name %q: %v", name, err)
		}
		if _, err := CanonicalArtifactPath("commands/" + name + ".md"); err != nil {
			t.Errorf("rejected valid artifact name %q: %v", name, err)
		}
	}
}
