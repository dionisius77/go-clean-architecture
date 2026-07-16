package auth_interceptor

import "testing"

func TestClaimsWildcardAuthorization(t *testing.T) {
	t.Run("global wildcard respects module access gate", func(t *testing.T) {
		claims := newClaims(map[string]any{
			"permissions": map[string]any{
				"*": []any{"*"},
			},
			"module_access": map[string]any{
				"TMS": true,
				"WMS": true,
			},
		})

		if !claims.HasGlobalWildcard() {
			t.Fatalf("expected global wildcard")
		}
		if !claims.CanAccess("TMS", "delete") {
			t.Fatalf("expected TMS delete to be allowed")
		}
		if claims.CanAccess("HRIS", "view") {
			t.Fatalf("expected HRIS access to be denied when module is not active")
		}
	})

	t.Run("module wildcard is scoped", func(t *testing.T) {
		claims := newClaims(map[string]any{
			"permissions": map[string]any{
				"TMS": []any{"*"},
			},
			"module_access": map[string]any{
				"TMS": true,
			},
		})

		// if !claims.HasModuleWildcard("TMS") {
		// 	t.Fatalf("expected TMS wildcard")
		// }
		if !claims.CanAccess("TMS", "archive") {
			t.Fatalf("expected TMS archive to be allowed")
		}
		if claims.CanAccess("WMS", "view") {
			t.Fatalf("expected WMS access to be denied")
		}
	})

	t.Run("explicit permission still works", func(t *testing.T) {
		claims := newClaims(map[string]any{
			"permissions": map[string]any{
				"HRIS": []any{"view", "export"},
			},
			"module_access": map[string]any{
				"HRIS": true,
			},
		})

		if !claims.CanAccess("HRIS", "view") {
			t.Fatalf("expected HRIS view to be allowed")
		}
		if claims.CanAccess("HRIS", "edit") {
			t.Fatalf("expected HRIS edit to be denied")
		}
	})
}
