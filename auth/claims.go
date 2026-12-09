package auth

import "github.com/cristalhq/jwt/v3"

type Claims struct {
	jwt.StandardClaims
	Email    string            `json:"email"`
	Picture  string            `json:"picture"`
	Username string            `json:"https://nullstone.io/username"`
	Roles    map[string]string `json:"https://nullstone.io/roles"`
	// ReadOnly is set on tokens minted from a read-only API key
	// A read-only token may read, but never change state or see secret values
	ReadOnly bool `json:"https://nullstone.io/read_only,omitempty"`
}
