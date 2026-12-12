package mengi

import "testing"

// Names are unique per organization for clusters and databases, so a
// replacement that keeps the name must delete the old resource first; the
// API would refuse the create while the old one still exists.
func TestNameUniqueResourcesReplaceDeleteFirst(t *testing.T) {
	resources := Provider().Resources
	for _, token := range []string{"mengi_cluster", "mengi_database"} {
		info := resources[token]
		if info == nil || !info.DeleteBeforeReplace {
			t.Errorf("%s does not replace delete-first", token)
		}
	}
}
