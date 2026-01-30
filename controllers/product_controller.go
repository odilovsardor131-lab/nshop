package controllers

import (
	beego "github.com/beego/beego/v2/server/web"
	"log"
	"nshop/database/core"
	"nshop/models"
)

type ProductController struct {
	beego.Controller
}

func (c *ProductController) Index() {
	var products []models.Product
	if err := core.DB.Find(&products).Error; err != nil {
		log.Println(err)
	}
	c.Data["Products"] = products
	c.TplName = "product/index.html"
}
