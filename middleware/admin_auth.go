package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/rnikrozoft/pramool-backoffice-core/model"
)

type AdminAuth struct {
	JWTSecret string
}

func (m AdminAuth) RequireAdmin(c *fiber.Ctx) error {
	tokenStr := c.Cookies("admin_access_token")
	if tokenStr == "" {
		auth := strings.TrimSpace(c.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			tokenStr = strings.TrimSpace(auth[7:])
		}
	}
	if tokenStr == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "missing admin token"})
	}

	token, err := jwt.ParseWithClaims(tokenStr, &model.AdminClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(m.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid admin token"})
	}
	claims, ok := token.Claims.(*model.AdminClaims)
	if !ok || claims.TokenUse != model.TokenUseAdmin || claims.AdminID < 1 {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"message": "invalid admin token"})
	}
	c.Locals("admin_id", claims.AdminID)
	c.Locals("admin_email", claims.Email)
	return c.Next()
}

func AdminIDFromCtx(c *fiber.Ctx) int {
	if v, ok := c.Locals("admin_id").(int); ok {
		return v
	}
	if s, ok := c.Locals("admin_id").(float64); ok {
		return int(s)
	}
	if s, ok := c.Locals("admin_id").(string); ok {
		n, _ := strconv.Atoi(s)
		return n
	}
	return 0
}
