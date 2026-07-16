package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JWTConfig struct {
	JwtSecret string `mapstructure:"JWT_SECRET"`
	// JwtAudience   string `mapstructure:"JWT_AUDIENCE"`
	// JwtIssuer     string `mapstructure:"JWT_ISSUER"`
	TokenDuration int `mapstructure:"TOKEN_DURATION"`
}

type JWTClaims struct {
	ID               string         `json:"id"`
	Email            string         `json:"email"`
	CompanyID        string         `json:"company_id"`
	Permissions      map[string]any `json:"permissions,omitempty"`
	ModuleAccess     map[string]any `json:"module_access,omitempty"`
	PermissionSource string         `json:"permission_source,omitempty"`
	SourceRoleID     string         `json:"source_role_id,omitempty"`
	jwt.RegisteredClaims
}

type JWTResponse struct {
	AccessToken string
	ExpiresAt   int64
}

func NewJWT(cfg *JWTConfig, user *User) (*JWTResponse, error) {
	expiresAt := time.Now().Add(time.Duration(cfg.TokenDuration) * time.Minute)
	claims := &JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			// Audience:  []string{cfg.JwtAudience},
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			// Issuer:    cfg.JwtIssuer,
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
		ID:               user.ID,
		Email:            user.Email,
		CompanyID:        user.CompanyID,
		Permissions:      user.Permissions,
		ModuleAccess:     user.ModuleAccess,
		PermissionSource: user.PermissionSource,
		SourceRoleID:     user.SourceRoleID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(cfg.JwtSecret))
	if err != nil {
		return nil, err
	}

	return &JWTResponse{
		AccessToken: signedToken,
		ExpiresAt:   expiresAt.Unix(),
	}, nil
}

// NewVerificationJWT creates a 24-hour JWT containing the user ID, used for email verification links.
func NewVerificationJWT(cfg *JWTConfig, userID string) (string, error) {
	claims := &JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
		ID: userID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JwtSecret))
}

// ParseVerificationJWT validates and parses a verification JWT, returning the user ID on success.
func ParseVerificationJWT(cfg *JWTConfig, tokenString string) (userID string, err error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(cfg.JwtSecret), nil
	})
	if err != nil {
		return "", err
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid || claims.ID == "" {
		return "", fmt.Errorf("invalid token")
	}
	return claims.ID, nil
}
