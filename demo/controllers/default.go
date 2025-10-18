package controllers

import (
	"github.com/astaxie/beego"
)

type MainController struct {
	beego.Controller
}

func (c *MainController) Get() {
	c.Data["Website"] = "beego.me"
	c.Data["Email"] = "astaxie@gmail.com"
	c.Data["IsEmail"] = 1
	pages := []struct {
		Num int
	}{{10}, {20}, {30}}
	c.Data["Pages"] = pages
	c.TplName = "index.tpl"
}

//浏览器输出Hello World
func (c *MainController) GetHello() {
	var (
		title string
	)
	title = "Hello World"
	c.Ctx.WriteString(title)
}
