package auth_interceptor

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	jwtlib "github.com/golang-jwt/jwt/v4"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrNoAuthClaims = errors.New("no auth claims in context")

func mustHaveRole(claimsAny any, allowedRoles ...string) error {
	claims, ok := claimsAny.(*Claims)
	if !ok {
		return status.Error(codes.PermissionDenied, "Invalid claims type")
	}

	role := claims.Role()
	if role == "" {
		return status.Error(codes.PermissionDenied, "Invalid role in claims")
	}

	if len(allowedRoles) == 0 {
		return nil
	}

	for _, r := range allowedRoles {
		if strings.EqualFold(role, r) {
			return nil
		}
	}

	return status.Errorf(codes.PermissionDenied, "Role %s not allowed", role)
}

type Claims struct {
	raw   jwtlib.MapClaims
	role  string
	email string
	id    string
}

func newClaims(raw jwtlib.MapClaims) *Claims {
	role := strings.ToLower(strings.TrimSpace(stringFromClaims(raw, "source_role_id")))
	email := strings.ToLower(strings.TrimSpace(stringFromClaims(raw, "email")))
	id := strings.ToLower(strings.TrimSpace(stringFromClaims(raw, "id")))
	return &Claims{
		raw:   raw,
		role:  role,
		email: email,
		id:    id,
	}
}

func (c *Claims) ensureRole(fallback string) {
	if c.role == "" {
		c.role = strings.ToLower(strings.TrimSpace(fallback))
	}
}

func (c *Claims) Role() string {
	return c.role
}

func (c *Claims) RawClaims() jwtlib.MapClaims {
	return c.raw
}

func (c *Claims) UserID() string {
	return c.GetString("id")
}

func (c *Claims) Email() string {
	return c.GetString("email")
}

func (c *Claims) Name() string {
	return c.GetString("name", "staff_name")
}

func (c *Claims) PhoneNumber() string {
	return c.GetString("phoneNumber", "phone_number")
}

func (c *Claims) CompanyID() string {
	return c.GetString("companyId", "company_id")
}

func (c *Claims) Permissions() map[string]any {
	return mapFromClaims(c.raw, "permissions")
}

func (c *Claims) ModuleAccess() map[string]any {
	return mapFromClaims(c.raw, "module_access")
}

func (c *Claims) HasFeatureAccess(featureID string) bool {
	featureID = strings.ToUpper(strings.TrimSpace(featureID))
	if featureID == "" {
		return false
	}

	permissions := c.Permissions()
	if len(permissions) == 0 {
		return false
	}

	if hasTruthyModuleAccess(permissions, "*") {
		return true
	}

	return hasTruthyModuleAccess(permissions, featureID)
}

func (c *Claims) HasGlobalWildcard() bool {
	permissions := c.Permissions()
	if len(permissions) == 0 {
		return false
	}

	raw, ok := lookupMapValue(permissions, "*")
	if !ok {
		return false
	}
	return containsWildcardAction(raw)
}

func (c *Claims) HasFeatureWildcard(featureID string) bool {
	featureID = strings.ToUpper(strings.TrimSpace(featureID))
	if featureID == "" {
		return false
	}

	permissions := c.Permissions()
	if len(permissions) == 0 {
		return false
	}

	raw, ok := lookupMapValue(permissions, featureID)
	if !ok {
		return false
	}
	return containsWildcardAction(raw)
}

func (c *Claims) CanAccess(feature, action string) bool {
	feature = strings.ToLower(strings.TrimSpace(feature))
	action = strings.ToLower(strings.TrimSpace(action))
	if feature == "" || action == "" {
		return false
	}

	if c.HasFeatureWildcard(feature) {
		return true
	}

	if !c.HasFeatureAccess(feature) {
		return false
	}

	if c.HasGlobalWildcard() {
		return true
	}

	permissions := c.Permissions()
	raw, ok := lookupMapValue(permissions, feature)
	if !ok {
		return false
	}
	return containsAction(raw, action)
}

func (c *Claims) HasDeclaredPermission(permission string) bool {
	feature, action, ok := parsePermissionRequirement(permission)
	if !ok {
		return false
	}

	return c.CanAccess(feature, action)
}

func (c *Claims) HasAnyDeclaredPermission(permissions, modules []string) bool {
	if len(permissions) == 0 || len(modules) == 0 {
		return false
	}

	for _, module := range modules {
		userModuleAccess := c.ModuleAccess()
		if !hasTruthyModuleAccess(userModuleAccess, module) {
			return false
		}
	}

	for _, permission := range permissions {
		if c.HasDeclaredPermission(permission) {
			return true
		}
	}
	return false
}

func (c *Claims) IsVerified() bool {
	for _, key := range []string{"is_verified", "isVerified"} {
		if val, ok := c.raw[key]; ok {
			switch v := val.(type) {
			case bool:
				return v
			case string:
				return strings.EqualFold(v, "true")
			}
		}
	}
	return false
}

func (c *Claims) GetString(keys ...string) string {
	return stringFromClaims(c.raw, keys...)
}

func stringFromClaims(claims jwtlib.MapClaims, keys ...string) string {
	for _, key := range keys {
		if value, ok := claims[key]; ok {
			switch v := value.(type) {
			case string:
				if v != "" {
					return v
				}
			case fmt.Stringer:
				if s := v.String(); s != "" {
					return s
				}
			case float64:
				return strconv.FormatFloat(v, 'f', -1, 64)
			case float32:
				return strconv.FormatFloat(float64(v), 'f', -1, 32)
			case int, int64, int32, uint, uint32, uint64:
				return fmt.Sprintf("%v", v)
			case nil:
				continue
			default:
				if s := fmt.Sprintf("%v", v); s != "" && s != "<nil>" {
					return s
				}
			}
		}
	}
	return ""
}

func mapFromClaims(claims jwtlib.MapClaims, keys ...string) map[string]any {
	for _, key := range keys {
		if value, ok := claims[key]; ok {
			switch v := value.(type) {
			case map[string]any:
				return v
			case nil:
				continue
			default:
				continue
			}
		}
	}
	return map[string]any{}
}

func hasTruthyModuleAccess(modules map[string]any, featureID string) bool {
	value, ok := lookupMapValue(modules, featureID)
	if !ok {
		return false
	}

	switch v := value.(type) {
	case bool:
		return v
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "1", "yes", "y", "on", "active":
			return true
		default:
			return false
		}
	case float64:
		return v != 0
	case int:
		return v != 0
	case int32:
		return v != 0
	case int64:
		return v != 0
	default:
		return value != nil
	}
}

func containsWildcardAction(raw any) bool {
	actions := toStringSlice(raw)
	for _, action := range actions {
		if strings.EqualFold(strings.TrimSpace(action), "*") {
			return true
		}
	}
	return false
}

func lookupMapValue(values map[string]any, key string) (any, bool) {
	if len(values) == 0 {
		return nil, false
	}

	key = strings.TrimSpace(key)
	if key == "" {
		return nil, false
	}

	if value, ok := values["*"]; ok {
		return value, true
	}

	if value, ok := values[key]; ok {
		return value, true
	}

	upper := strings.ToUpper(key)
	if value, ok := values[upper]; ok {
		return value, true
	}

	lower := strings.ToLower(key)
	if value, ok := values[lower]; ok {
		return value, true
	}

	for existingKey, value := range values {
		if strings.EqualFold(existingKey, key) {
			return value, true
		}
	}

	return nil, false
}

func containsAction(raw any, expected string) bool {
	actions := toStringSlice(raw)
	for _, action := range actions {
		if strings.EqualFold(strings.TrimSpace(action), expected) {
			return true
		}
		if strings.EqualFold(strings.TrimSpace(action), "*") {
			return true
		}
	}
	return false
}

func toStringSlice(raw any) []string {
	switch v := raw.(type) {
	case nil:
		return nil
	case []string:
		return append([]string(nil), v...)
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s := stringify(item); s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
		return []string{v}
	default:
		if s := stringify(v); s != "" {
			return []string{s}
		}
	}
	return nil
}

func stringify(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32)
	case int:
		return strconv.Itoa(t)
	case int32:
		return strconv.FormatInt(int64(t), 10)
	case int64:
		return strconv.FormatInt(t, 10)
	case uint:
		return strconv.FormatUint(uint64(t), 10)
	case uint32:
		return strconv.FormatUint(uint64(t), 10)
	case uint64:
		return strconv.FormatUint(t, 10)
	default:
		if t == nil {
			return ""
		}
		s := fmt.Sprintf("%v", t)
		if s == "<nil>" {
			return ""
		}
		return s
	}
}

func parsePermissionRequirement(permission string) (featureID string, action string, ok bool) {
	permission = strings.TrimSpace(permission)
	if permission == "" {
		return "", "", false
	}

	if permission == "*" || permission == "*:*" {
		return "*", "*", true
	}

	parts := strings.SplitN(permission, ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}

	featureID = strings.TrimSpace(parts[0])
	action = strings.TrimSpace(parts[1])
	if featureID == "" || action == "" {
		return "", "", false
	}

	if strings.EqualFold(featureID, "*") && strings.EqualFold(action, "*") {
		return "*", "*", true
	}

	return featureID, action, true
}

func ExtractClaims(ctx context.Context) (*Claims, error) {
	claimsAny := ctx.Value(claimsContextKey)
	if claimsAny == nil {
		return nil, ErrNoAuthClaims
	}

	claims, ok := claimsAny.(*Claims)
	if !ok {
		return nil, fmt.Errorf("unknown claims type")
	}

	return claims, nil
}
