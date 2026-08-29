package types

import (
	"fmt"
	"strings"
)

// ValidateDepTarget rejects dependency targets that are neither a plausible
// bead ID nor a well-formed external reference. Before this guard, any
// target whose prefix differed from the source's — including malformed
// strings like "blocked-by:ff-l0e6" (an invented type:id syntax) — was
// silently classified as an external dependency and written to
// depends_on_external with no validation, leaving permanent
// orphaned-dependency rows that only `bd doctor --check validate` could
// surface. Bead IDs never contain ':'; only the
// external:<project>:<capability> scheme does. It lives in types (not a
// storage package) so every write lane — storage AddDependency, the wisp
// path, and the proxied-server domain use case — can share it without
// import cycles.
func ValidateDepTarget(dependsOnID string) error {
	if strings.HasPrefix(dependsOnID, "external:") {
		parts := strings.Split(dependsOnID, ":")
		if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
			return fmt.Errorf("invalid external reference %q: expected external:<project>:<capability>", dependsOnID)
		}
		return nil
	}
	if strings.ContainsAny(dependsOnID, ": \t\n") {
		return fmt.Errorf("invalid dependency target %q: bead IDs cannot contain ':' or whitespace (dependency types are set via the type argument or --blocked-by, not encoded as 'type:id'; external refs use external:<project>:<capability>)", dependsOnID)
	}
	hyphen := strings.Index(dependsOnID, "-")
	if hyphen <= 0 || hyphen == len(dependsOnID)-1 {
		return fmt.Errorf("invalid dependency target %q: not a plausible bead ID (expected <prefix>-<id>)", dependsOnID)
	}
	return nil
}
