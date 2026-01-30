package controllers

import beego "github.com/beego/beego/v2/server/web"

type AboutController struct {
	beego.Controller
}

func (c *AboutController) Index() {
	c.TplName = "about/index.html"
}
