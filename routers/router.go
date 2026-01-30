package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"nshop/controllers"
)

func init() {
	beego.Router("/", &controllers.HomeController{}, "get:Index")
	beego.Router("/about", &controllers.AboutController{}, "get:Index")
	beego.Router("/product", &controllers.ProductController{}, "get:Index")
	beego.Router("/cart", &controllers.CartController{}, "get:Index")
	beego.Router("/cart/create/:id", &controllers.CartController{}, "get:Create")

}
