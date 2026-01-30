package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"nshop/controllers"
	adminControllers "nshop/controllers/admin"
)

func init() {

	beego.Router("/login", &controllers.LoginController{}, "get:Form;post:Check")
	beego.Router("/app/logout", &controllers.LoginController{}, "get:Logout")

	beego.Router("/app", &adminControllers.StatisticsController{}, "get:Index")

	beego.Router("/app/product/list", &adminControllers.ProductController{}, "get:List")
	beego.Router("/app/product/create", &adminControllers.ProductController{}, "get:CreateFrom;post:Create")

	beego.Router("/app/product/update/:id", &adminControllers.ProductController{}, "get:EditFrom;post:Update")

	beego.Router("/app/product/:id", &adminControllers.ProductController{}, "get:Delete")

	beego.Router("/app/product/show/:id", &adminControllers.ProductController{}, "get:Show")

}
