package handlers

import (
	"errors"
	"strings"

	"soal-test-tahap-2-rest-api-golang/internal/config"
	jwtutil "soal-test-tahap-2-rest-api-golang/internal/jwtutil"
	"soal-test-tahap-2-rest-api-golang/internal/models"
	"soal-test-tahap-2-rest-api-golang/internal/response"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Handler struct {
	DB  *gorm.DB
	CFG config.Config
	RDB *redis.Client
}

func New(db *gorm.DB, cfg config.Config, rdb *redis.Client) *Handler {
	return &Handler{DB: db, CFG: cfg, RDB: rdb}
}

type registerReq struct {
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	Address     string `json:"address"`
	PIN         string `json:"pin"`
}

type registerResult struct {
	UserID      string `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	Address     string `json:"address"`
	CreatedDate string `json:"created_date"`
}

func (h *Handler) Register(c *fiber.Ctx) error {
	var req registerReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Invalid body"})
	}
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	if req.FirstName == "" || req.LastName == "" || req.PhoneNumber == "" || req.PIN == "" {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Invalid body"})
	}

	var existing int64
	if err := h.DB.Model(&models.User{}).Where("phone_number = ?", req.PhoneNumber).Count(&existing).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}
	if existing > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Phone Number already registered"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.PIN), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}

	u := models.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		PhoneNumber: req.PhoneNumber,
		Address:     req.Address,
		PINHash:     string(hash),
		Balance:     0,
	}
	if err := h.DB.Create(&u).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Phone Number already registered"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}

	return c.JSON(response.Success(registerResult{
		UserID:      u.ID.String(),
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		PhoneNumber: u.PhoneNumber,
		Address:     u.Address,
		CreatedDate: response.DocTime(u.CreatedAt),
	}))
}

type loginReq struct {
	PhoneNumber string `json:"phone_number"`
	PIN         string `json:"pin"`
}

type loginResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req loginReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(response.ErrorBody{Message: "Invalid body"})
	}
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)

	var u models.User
	if err := h.DB.Where("phone_number = ?", req.PhoneNumber).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorBody{Message: "Phone Number and PIN doesn't match."})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PINHash), []byte(req.PIN)) != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(response.ErrorBody{Message: "Phone Number and PIN doesn't match."})
	}

	access, err := jwtutil.NewAccessToken(h.CFG, u.ID, u.PhoneNumber)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}
	refresh, err := jwtutil.NewRefreshToken(h.CFG, u.ID, u.PhoneNumber)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(response.ErrorBody{Message: "Internal error"})
	}

	return c.JSON(response.Success(loginResult{
		AccessToken:  access,
		RefreshToken: refresh,
	}))
}
