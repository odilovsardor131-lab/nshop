package controllers

import beego "github.com/beego/beego/v2/server/web"

type BaseController struct {
	beego.Controller
}

func (c *BaseController) Prepare() {

	role := c.Ctx.GetCookie("user_role")

	if role != "admin" {
		c.Redirect("/login", 302)
		return
	}
}
