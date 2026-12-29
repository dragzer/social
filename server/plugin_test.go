package social

import (
	"strings"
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
	admin, member, both := 0, 0, 0
	dual := map[string]bool{}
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
		case oauth.UserTypeBoth:
			both++
			dual[spec.Type] = true
		}
	}
	if admin != 3 || member != 3 || both != 5 {
		t.Fatalf("admin/member/both providers = %d/%d/%d, want 3/3/5", admin, member, both)
	}
	for _, want := range []string{"apple", "github", "gitlab", "google", "wechat"} {
		if !dual[want] {
			t.Fatalf("provider %q should serve both surfaces", want)
		}
	}
}

func TestMigrationsEmbedInitSchemaAndConfigSeed(t *testing.T) {
	migrations := (Plugin{}).Migrations()
	if len(migrations) == 0 {
		t.Fatal("social plugin contributes no migrations")
	}
	byVersion := map[string]string{}
	for _, m := range migrations {
		byVersion[m.Version] = m.SQL
	}
	initSQL, ok := byVersion["001"]
	if !ok {
		t.Fatal("missing 001_init.sql migration")
	}
	for _, needle := range []string{"social.enabledProviders", "sys_social_provider", "plugin_id"} {
		if !strings.Contains(initSQL, needle) {
			t.Fatalf("001_init.sql missing %q", needle)
		}
	}
	dualSQL, ok := byVersion["002"]
	if !ok {
		t.Fatal("missing 002_dual_surface_providers.sql migration")
	}
	for _, needle := range []string{"user_type = 'both'", "'apple'", "'github'", "'gitlab'", "'google'", "'wechat'"} {
		if !strings.Contains(dualSQL, needle) {
			t.Fatalf("002_dual_surface_providers.sql missing %q", needle)
		}
	}
}
