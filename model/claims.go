package model

import "github.com/golang-jwt/jwt/v5"

const TokenUseAdmin = "admin"

type AdminClaims struct {
	AdminID int    `json:"admin_id"`
	Email   string `json:"email"`
	TokenUse string `json:"token_use"`
	jwt.RegisteredClaims
}
