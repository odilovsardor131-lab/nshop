package controllers

import (
	beego "github.com/beego/beego/v2/server/web"
	"nshop/database/core"
	"nshop/helpers"
	"nshop/models"
)

type LoginController struct {
	beego.Controller
}

func (c *LoginController) Form() {
	appname := "NShop"
	c.Data["AppName"] = appname
	c.TplName = "admin/auth/login.html"
}

func (c *LoginController) Check() {
	appname := "NShop"
	c.Data["AppName"] = appname

	role := c.GetString("Role")
	pass := c.GetString("Password")

	var user models.User
	if err := core.DB.Where("role = ?", role).First(&user).Error; err != nil {
		c.Data["ErrRole"] = "Bunday foydalanuvchi yo'q"
		c.TplName = "admin/auth/login.html"
		return
	}

	if helpers.CheckHash(pass, user.Password) == false {
		c.Data["ErrPass"] = "Parol noto'g'ri"
		c.TplName = "admin/auth/login.html"
		return
	}

	c.Ctx.SetCookie("user_role", "admin", 3600, "/app")
	c.Redirect("/app", 302)
}

func (c *LoginController) Logout() {
	c.Ctx.SetCookie("user_role", "", -1, "/app")
	c.Redirect("/login", 302)
}
