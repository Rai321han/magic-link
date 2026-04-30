package controllers

import (
	"backend/errors"
	"backend/logger"
	"backend/repository"
	"backend/response"
	"backend/services"

	beego "github.com/beego/beego/v2/server/web"
)

type AuthController struct {
	beego.Controller
}

// SendEmail handles the POST request to send a verification email.
func (c *AuthController) SendEmail() {
	email := c.GetString("email")

	if email == "" {
		logger.Error("send email attempt with missing email")
		response.ErrorResponse(c.Ctx.ResponseWriter, 400, errors.GetMessage(errors.ErrEmailRequired))
		return
	}

	validationService := services.NewValidationService()
	if !validationService.ValidateEmail(email) {
		logger.Error("send email attempt with invalid email: %s", email)
		response.ErrorResponse(c.Ctx.ResponseWriter, 400, errors.GetMessage(errors.ErrInvalidEmail))
		return
	}

	authService := services.NewAuthService(
		services.NewTokenManager(),
		services.NewMailService(),
		repository.NewAuthRepository(),
	)
	err := authService.RequestMagicLink(email)
	if err != nil {
		logger.Error("request magic link failed for email=%s err=%v", email, err)
		response.ErrorResponse(c.Ctx.ResponseWriter, 500, errors.GetMessage(errors.ErrFailedToSendEmail))
		return
	}

	logger.Info("verification email sent email=%s", email)
	response.SuccessResponse(c.Ctx.ResponseWriter, 200, "Verification email sent successfully")
}

// VerifyLink handles the POST request to verify the magic link.
func (c *AuthController) VerifyLink() {
	token := c.GetString("token")
	if token == "" {
		logger.Error("verify link attempt with missing token")
		response.ErrorResponse(c.Ctx.ResponseWriter, 400, errors.GetMessage(errors.ErrTokenRequired))
		return
	}

	authRepo := repository.NewAuthRepository()
	authService := services.NewAuthService(
		services.NewTokenManager(),
		services.NewMailService(),
		authRepo,
	)
	valid, record, err := authService.VerifyMagicLink(token)
	if err != nil || !valid {
		logger.Error("verification attempt failed token=%s err=%v", token, err)
		response.ErrorResponse(c.Ctx.ResponseWriter, 400, errors.GetMessage(errors.ErrInvalidToken))
		return
	}

	// log successful verification
	if record != nil {
		logger.Info("verification successful token=%s email=%s", token, record.Email)
	} else {
		logger.Info("verification successful token=%s", token)
	}

	response.SuccessResponse(c.Ctx.ResponseWriter, 200, "Email verified successfully")
}

// ResendEmail handles POST /resend to resend a verification email. It deletes previous tokens.
func (c *AuthController) ResendEmail() {
	email := c.GetString("email")
	if email == "" {
		logger.Error("resend email attempt with missing email")
		response.ErrorResponse(c.Ctx.ResponseWriter, 400, errors.GetMessage(errors.ErrEmailRequired))
		return
	}

	validationService := services.NewValidationService()
	if !validationService.ValidateEmail(email) {
		logger.Error("resend email attempt with invalid email: %s", email)
		response.ErrorResponse(c.Ctx.ResponseWriter, 400, errors.GetMessage(errors.ErrInvalidEmail))
		return
	}

	authService := services.NewAuthService(
		services.NewTokenManager(),
		services.NewMailService(),
		repository.NewAuthRepository(),
	)
	if err := authService.ResendMagicLink(email); err != nil {
		logger.Error("resend attempt failed email=%s err=%v", email, err)
		response.ErrorResponse(c.Ctx.ResponseWriter, 500, errors.GetMessage(errors.ErrFailedToResend))
		return
	}

	logger.Info("resend verification email sent email=%s", email)
	response.SuccessResponse(c.Ctx.ResponseWriter, 200, "Verification email resent successfully")
}
