package social

import (
	"testing"

	"dragz-admin/server/platform/oauth"
)

func TestMetaDeclaresProviderSelection(t *testing.T) {
	meta := (Plugin{}).Meta()
	if meta.ID != "social" {
		t.Fatalf("plugin ID = %q, want social", meta.ID)
	}
	if meta.ProviderSelectionKey != "social.enabledProviders" {
		t.Fatalf("ProviderSelectionKey = %q, want social.enabledProviders", meta.ProviderSelectionKey)
	}
	if !meta.NoUninstall {
		t.Fatal("social login owns sys_social_provider rows and must not allow uninstall")
	}
}

func TestAuthProvidersAreUniqueAndSurfaceIsolated(t *testing.T) {
	specs := (Plugin{}).AuthProviders()
	if len(specs) != 11 {
		t.Fatalf("provider count = %d, want 11", len(specs))
	}
	seen := make(map[string]bool, len(specs))
	admin, member := 0, 0
	for _, spec := range specs {
		if err := oauth.ValidateSpec(spec, "social"); err != nil {
			t.Fatalf("invalid spec %q: %v", spec.Type, err)
		}
		if seen[spec.Type] {
			t.Fatalf("duplicate provider type %q", spec.Type)
		}
		seen[spec.Type] = true
		switch spec.UserType {
		case oauth.UserTypeAdmin:
			admin++
		case oauth.UserTypeMember:
			member++
		}
	}
	if admin != 8 || member != 3 {
		t.Fatalf("admin/member providers = %d/%d, want 8/3", admin, member)
	}
}
