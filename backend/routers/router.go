package routers

import (
	"backend/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	ns := beego.NewNamespace("/api",
		beego.NSNamespace("/v1",
				beego.NSRouter("/send", &controllers.AuthController{}, "post:SendEmail"),
				beego.NSRouter("/verify", &controllers.AuthController{}, "post:VerifyLink"),
				beego.NSRouter("/resend", &controllers.AuthController{}, "post:ResendEmail"),
		),
	)
	beego.AddNamespace(ns)
}
