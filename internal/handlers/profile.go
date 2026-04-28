package handlers

import (
	"soal-test-tahap-2-rest-api-golang/internal/middleware"
	"soal-test-tahap-2-rest-api-golang/internal/models"
	"soal-test-tahap-2-rest-api-golang/internal/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm/clause"
)

type profileUpdateReq struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Address   string `json:"address"`
}

type profileResult struct {
	UserID      string `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Address     string `json:"address"`
	UpdatedDate string `json:"updated_date"`
}

func (h *Handler) UpdateProfile(c *fiber.Ctx) error {
	uid := middleware.UserID(c)
	var req profileUpdateReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Invalid body"})
	}

	var u models.User
	if err := h.DB.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, "id = ?", uid).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}

	if req.FirstName != "" {
		u.FirstName = req.FirstName
	}
	if req.LastName != "" {
		u.LastName = req.LastName
	}
	if req.Address != "" {
		u.Address = req.Address
	}

	if err := h.DB.Save(&u).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}

	return c.JSON(response.Success(profileResult{
		UserID:      u.ID.String(),
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		Address:     u.Address,
		UpdatedDate: response.DocTime(u.UpdatedAt),
	}))
}
