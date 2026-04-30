package controllers

import (
	"backend/repository"
	"backend/services"
	"fmt"

	beego "github.com/beego/beego/v2/server/web"
)

type AuthController struct {
	beego.Controller
}

// SendEmail handles the POST request to send a verification email.
//
// @param email formData string true "The email address to send the verification link to"
// @response 200 {string} string "Verification email sent successfully"
// @response 400 {string} string "Bad request, email is required or invalid"
// @response 500 {string} string "Internal server error, failed to send verification email"
func (c *AuthController) SendEmail() {
	email := c.GetString("email")
	fmt.Println(email)

	if email == "" {
		c.Ctx.ResponseWriter.WriteHeader(400)
		c.Ctx.WriteString("Email is required!")
		return
	}

	validationService := services.NewValidationService()
	if !validationService.ValidateEmail(email) {
		c.Ctx.ResponseWriter.WriteHeader(400)
		c.Ctx.WriteString("Invalid email address!")
		return
	}

	authService := services.NewAuthService(
		services.NewTokenManager(),
		services.NewMailService(),
		repository.NewAuthRepository(),
	)
	err := authService.RequestMagicLink(email)
	if err != nil {
		c.Ctx.ResponseWriter.WriteHeader(500)
		c.Ctx.WriteString("Failed to send verification email!")
		return
	}
	// Here you would typically generate a token and send the email.
	// For demonstration purposes, we'll just return a success message.
	c.Ctx.WriteString("Verification email sent to " + email)
}

// VerifyLink handles the POST request to verify the magic link.
//
// @param token formData string true "The verification token"
// @response 200 {string} string "Link verified successfully"
// @response 400 {string} string "Bad request, token is required or invalid"
func (c *AuthController) VerifyLink() {
	// take ?token= from request
	token := c.GetString("token")
	fmt.Println(token)

	if token == "" {
		c.Ctx.ResponseWriter.WriteHeader(400)
		c.Ctx.WriteString("Token is required!")
		return
	}

	authRepo := repository.NewAuthRepository()
	authService := services.NewAuthService(
		services.NewTokenManager(),
		services.NewMailService(),
		authRepo,
	)
	valid, err := authService.VerifyMagicLink(token)
	if err != nil || !valid {
		c.Ctx.ResponseWriter.WriteHeader(400)
		c.Ctx.WriteString("Invalid or expired token!")
		return
	}
	c.Ctx.WriteString("Link verified!")
}
