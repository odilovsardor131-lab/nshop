package main

import (
	beego "github.com/beego/beego/v2/server/web"
	"nshop/database/core"
	_ "nshop/routers"
)

func main() {

	// Database connection
	core.DbConnection()

	beego.Run()
}
