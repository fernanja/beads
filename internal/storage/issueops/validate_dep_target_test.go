package issueops

import "testing"

// TestValidateDepTarget covers the gc-gquzrw defect class: dependency targets
// that are neither plausible bead IDs nor well-formed external refs must be
// rejected instead of silently classifying as DepTargetExternal.
func TestValidateDepTarget(t *testing.T) {
	valid := []string{
		"ff-1sp7",
		"gcas-6e5qjw",
		"gc-abc.1",               // hierarchical child ID
		"uw-xyz",                 // cross-prefix target (legit multi-rig)
		"gc-wisp-abc123",         // wisp ID
		"external:beads:mol-run", // canonical external ref
		"me-py-toolkit-abcd",     // multi-hyphen prefix-ish ID
	}
	for _, id := range valid {
		if err := ValidateDepTarget(id); err != nil {
			t.Errorf("ValidateDepTarget(%q) = %v, want nil", id, err)
		}
	}

	invalid := []string{
		"blocked-by:ff-l0e6", // the observed corruption: type:id string as target
		"blocks:gc-123",
		"external:beads",    // missing capability
		"external::mol-run", // empty project
		"external:beads:",   // empty capability
		"noprefix",          // no hyphen at all
		"-abc",              // empty prefix
		"ff-",               // empty suffix
		"ff 1sp7",           // whitespace
		"ff-1sp7 extra",     // trailing junk
	}
	for _, id := range invalid {
		if err := ValidateDepTarget(id); err == nil {
			t.Errorf("ValidateDepTarget(%q) = nil, want error", id)
		}
	}
}
