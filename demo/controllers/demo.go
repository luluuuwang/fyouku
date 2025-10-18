package controllers

import (
	"demo/models"

	"github.com/astaxie/beego"
)

type DemoController struct {
	beego.Controller
}

//输出Hello World!
// @router /demo/hello [get]
func (this *DemoController) GetHello() {
	var (
		title string
	)
	title = "Hello World!"
	this.Ctx.WriteString(title)
}

//通过id获取用户名
// @router /user/username [get]
func (this *DemoController) GetUsername() {
	var (
		id    int
		err   error
		title string
		user  models.User
	)
	//接受浏览器中的参数
	id, err = this.GetInt("id")
	user, err = models.UserInfo(id)
	if err == nil {
		title = user.Name
	} else {
		title = "抱歉，服务器走丢了"
	}
	this.Ctx.WriteString(title)
}

//实现用户注册功能
// @router /user/save [get]
func (this *DemoController) Save() {
	var (
		name   string
		mobile string
		avatar string
		err    error
		title  string
	)
	name = this.GetString("name")
	mobile = this.GetString("mobile")
	avatar = this.GetString("avatar")
	err = models.Save(name, mobile, avatar)
	if err == nil {
		title = "恭喜，保存成功了"
	} else {
		title = "抱歉，服务器又走丢了"
	}
	this.Ctx.WriteString(title)
}

//实现修改用户名
// @router /user/update [get]
func (this *DemoController) UpdateUsername() {
	var (
		id    int
		name  string
		title string
		err   error
	)
	id, err = this.GetInt("id")
	name = this.GetString("name")
	err = models.UpdateUsername(id, name)
	if err == nil {
		title = "恭喜，名字修改成功了"
	} else {
		title = "抱歉，服务器又走丢了"
	}
	this.Ctx.WriteString(title)
}

//删除用户
// @router /user/delete [get]
func (this *DemoController) Delete() {
	var (
		id    int
		err   error
		title string
	)
	id, err = this.GetInt("id")

	err = models.Delete(id)
	if err == nil {
		title = "恭喜，您成功的把自己删除了"
	} else {
		title = "抱歉，服务器怎么又走丢了"
	}
	this.Ctx.WriteString(title)
}

//获取用户列表
// @router /user/list [get]
func (this *DemoController) List() {
	var (
		err   error
		title string
		users []models.User
	)
	users, err = models.List()
	if err == nil {
		for _, v := range users {
			title += v.Name + ","
		}
	} else {
		title = "抱歉，一个人也没有了"
	}
	this.Ctx.WriteString(title)
}

//通过原生sql方式获取用户信息
// @router /sql/user/userinfo [get]
func (this *DemoController) SqlUserInfo() {
	var (
		id    int
		err   error
		title string
		user  models.User
	)
	id, err = this.GetInt("id")
	user, err = models.SqlUserInfo(id)
	if err == nil {
		title = "用户名：" + user.Name + "，手机号：" + user.Mobile
	} else {
		title = "抱歉，没有这个人"
	}
	this.Ctx.WriteString(title)
}

//通过原生sql保存用户
// @router /sql/user/save [get]
func (this *DemoController) SqlSave() {
	var (
		err    error
		title  string
		name   string
		mobile string
		avatar string
	)
	name = this.GetString("name")
	mobile = this.GetString("mobile")
	avatar = this.GetString("avatar")
	err = models.SqlSave(name, mobile, avatar)
	if err == nil {
		title = "保存成功了"
	} else {
		title = "抱歉，服务器走丢了"
	}
	this.Ctx.WriteString(title)
}

//原生sql修改用户名
// @router /sql/user/updatename [get]
func (this *DemoController) SqlUpdateUsername() {
	var (
		err   error
		title string
		id    int
		name  string
	)
	id, err = this.GetInt("id")
	name = this.GetString("name")
	err = models.SqlUpdateUsername(id, name)
	if err == nil {
		title = "恭喜，您把自己的名字改了"
	} else {
		title = "抱歉，服务器又丢了~"
	}
	this.Ctx.WriteString(title)
}

//通过原生sql删除用户
// @router /sql/user/delete [get]
func (this *DemoController) SqlDelete() {
	var (
		id    int
		err   error
		title string
	)
	id, err = this.GetInt("id")
	err = models.SqlDelete(id)
	if err == nil {
		title = "恭喜，您成功把自己删除了"
	} else {
		title = "抱歉，删除错误，请联系客服"
	}
	this.Ctx.WriteString(title)
}

//原生sql获取用户列表
// @router /sql/user/list [get]
func (this *DemoController) SqlList() {
	var (
		err   error
		title string
		users []models.User
	)
	_, users, err = models.SqlList()
	if err == nil {
		for _, v := range users {
			title += v.Name + ","
		}
	} else {
		title = "没有相关信息"
	}
	this.Ctx.WriteString(title)
}
