package controllers

import (
	beego "github.com/beego/beego/v2/server/web"
	"log"
	"nshop/database/core"
	"nshop/models"
	"strconv"
)

type CartController struct {
	beego.Controller
}

func (c *CartController) Index() {
	var products []models.Product
	if err := core.DB.Find(&products).Error; err != nil {
		log.Println(err)
	}
	c.Data["Products"] = products
	c.TplName = "cart/index.html"
}

func (c *CartController) Create() {
	product_id := c.Ctx.Input.Param(":id")

	var cart models.Cart
	cart.TotalPrice = 0
	core.DB.Create(&cart)

	var product models.Product
	core.DB.Where("id = ?", product_id).First(&product)

	var cart_item models.CartItem
	productID, _ := strconv.Atoi(product_id)
	cart_item.ProductID = uint64(productID)
	cart_item.CartID = cart.ID
	cart_item.Quantity = 1
	cart_item.Price = product.Price

	cart_item.Total = float64(cart_item.Quantity) * cart_item.Price

	core.DB.Create(&cart_item)

	var newCart models.Cart
	core.DB.Where("id = ?", cart.ID).First(&newCart)

	newCart.TotalPrice = cart_item.Price
	core.DB.Save(&newCart)

	c.Redirect("/product", 302)
}
