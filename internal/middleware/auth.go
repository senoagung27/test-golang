package middleware

import (
	"strings"

	"soal-test-tahap-2-rest-api-golang/internal/config"
	jwtutil "soal-test-tahap-2-rest-api-golang/internal/jwtutil"
	"soal-test-tahap-2-rest-api-golang/internal/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

const CtxUserID = "user_id"

func Authenticate(cfg config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		h := c.Get("Authorization")
		if h == "" || !strings.HasPrefix(strings.ToLower(h), "bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorBody{Message: "Unauthenticated"})
		}
		raw := strings.TrimSpace(h[7:])
		claims, err := jwtutil.ParseAccessToken(cfg, raw)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorBody{Message: "Unauthenticated"})
		}
		c.Locals(CtxUserID, claims.UserID)
		c.Locals("phone", claims.PhoneNumber)
		return c.Next()
	}
}

func UserID(c *fiber.Ctx) uuid.UUID {
	v := c.Locals(CtxUserID)
	id, _ := v.(uuid.UUID)
	return id
}
