package controllers

type StatisticsController struct {
	BaseController
}

func (c *StatisticsController) Index() {
	c.TplName = "admin/statistics/index.html"
}
