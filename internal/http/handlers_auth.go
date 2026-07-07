package http

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5"

	"one-more-mile/server/internal/http/middleware"
	db "one-more-mile/server/internal/sqlc"
)

type otpRequest struct {
	Phone string `json:"phone" validate:"required"`
}

func (h *Handler) SendOTP(c *fiber.Ctx) error {
	var req otpRequest
	if err := h.parseBody(c, &req); err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "invalid request")
	}

	ctx, cancel := h.requestContext()
	defer cancel()

	user, err := h.db.GetUserByPhone(ctx, req.Phone)
	if err == nil {
		if user.IsBanned {
			h.redis.Set(ctx, "banned:"+user.ID.String(), "1", 0)
			return h.respondError(c, fiber.StatusForbidden, "user is banned")
		}
	} else if err != pgx.ErrNoRows {
		log.Printf("failed to check user ban status: %v", err)
		return h.respondError(c, fiber.StatusInternalServerError, "internal error")
	}

	// Twilio removed. For Firebase, OTP is sent on client side. Just returning 200 OK.

	return c.JSON(fiber.Map{"message": "success"})
}

type verifyOTPRequest struct {
	Phone   string `json:"phone"`
	Code    string `json:"code"`
	IDToken string `json:"id_token"`
}

type verifyOTPResponse struct {
	User  userResponse `json:"user"`
	Token string       `json:"token"`
}

func (h *Handler) VerifyOTP(c *fiber.Ctx) error {
	var req verifyOTPRequest
	if err := h.parseBody(c, &req); err != nil {
		return h.respondError(c, fiber.StatusBadRequest, "invalid request")
	}

	ctx, cancel := h.requestContext()
	defer cancel()

<<<<<<< HEAD
	if h.twilioEnabled() && !(h.cfg.Env == "dev" && req.Code == "123456") {
		if err := h.verifyTwilioOTP(req.Phone, req.Code); err != nil {
			return h.respondError(c, fiber.StatusUnauthorized, "invalid otp")
=======
	var phone string

	if h.firebaseAuth != nil {
		if req.IDToken == "" {
			return h.respondError(c, fiber.StatusBadRequest, "missing id_token")
>>>>>>> 8d857e7e4503f1ee41f6f1f70d0ec169e6c11921
		}
		token, err := h.firebaseAuth.VerifyIDToken(ctx, req.IDToken)
		if err != nil {
			return h.respondError(c, fiber.StatusUnauthorized, "invalid id_token")
		}
		phoneNumber, ok := token.Claims["phone_number"].(string)
		if !ok || phoneNumber == "" {
			return h.respondError(c, fiber.StatusUnauthorized, "token missing phone number")
		}
		phone = phoneNumber
	} else {
		// Mock mode for local testing
		if req.Phone == "" || req.Code == "" {
			return h.respondError(c, fiber.StatusBadRequest, "missing phone or code for bypass")
		}
		phone = req.Phone
	}

	user, err := h.db.GetUserByPhone(ctx, phone)
	if err != nil {
		if err == pgx.ErrNoRows {
			userRole := db.UserRoleUser
			if h.isEmployeePhone(ctx, phone) {
				userRole = db.UserRoleEmployee
			}
			user, err = h.db.CreateUser(ctx, db.CreateUserParams{
				ID:    uuid.New(),
				Phone: phone,
				Role:  userRole,
			})
			if err != nil {
				log.Printf("failed to create user: %v", err)
				return h.respondError(c, fiber.StatusInternalServerError, "failed to create user")
			}
		} else {
			log.Printf("failed to load user: %v", err)
			return h.respondError(c, fiber.StatusInternalServerError, "failed to load user")
		}
	}

	if user.IsBanned {
		h.redis.Set(ctx, "banned:"+user.ID.String(), "1", 0)
		return h.respondError(c, fiber.StatusForbidden, "user is banned")
	}

	if h.isEmployeePhone(ctx, phone) && user.Role != db.UserRoleEmployee {
		if err := h.db.UpdateUserRole(ctx, db.UpdateUserRoleParams{
			ID:   user.ID,
			Role: db.UserRoleEmployee,
		}); err != nil {
			return h.respondError(c, fiber.StatusInternalServerError, "failed to update user role")
		}
		user.Role = db.UserRoleEmployee
	}

	token, err := middleware.GenerateToken(h.cfg, user.ID, string(user.Role))
	if err != nil {
		return h.respondError(c, fiber.StatusInternalServerError, "failed to issue token")
	}

	return c.JSON(verifyOTPResponse{
		User:  mapUser(user),
		Token: token,
	})
}

func (h *Handler) isEmployeePhone(ctx context.Context, phone string) bool {
	_, err := h.db.GetEmployeeByPhone(ctx, phone)
	return err == nil
}


