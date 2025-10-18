package models

import (
	"github.com/astaxie/beego/orm"
)

type User struct {
	Id      int
	Name    string
	AddTime int64
	Status  int
	Mobile  string
	Avatar  string
}

func init() {
	orm.RegisterModel(new(User))
}

//获取用户信息
func UserInfo(id int) (User, error) {
	var (
		err error
	)
	o := orm.NewOrm()
	user := User{Id: id}
	err = o.Read(&user)
	return user, err
}

//保存用户
func Save(name string, mobile string, avatar string) error {
	var (
		err  error
		user User
	)
	o := orm.NewOrm()
	user.Name = name
	user.Mobile = mobile
	user.Avatar = avatar
	user.Status = 0
	_, err = o.Insert(&user)
	return err
}

//更新用户名
func UpdateUsername(id int, name string) error {
	var (
		user User
		err  error
	)
	o := orm.NewOrm()
	user = User{Id: id}
	if o.Read(&user) == nil {
		user.Name = name
		_, err = o.Update(&user)
	}
	return err
}

//删除用户
func Delete(id int) error {
	var (
		user User
		err  error
	)
	o := orm.NewOrm()
	user = User{Id: id}
	_, err = o.Delete(&user)
	return err
}

//获取用户列表
func List() ([]User, error) {
	var (
		users []User
		err   error
	)
	o := orm.NewOrm()
	qs := o.QueryTable("user")
	qs = qs.Filter("id__gt", 10)
	qs = qs.Limit(2)
	qs = qs.OrderBy("-id")
	qs.All(&users, "Id", "Name")
	return users, err

}

//通过sql获取用户信息
func SqlUserInfo(id int) (User, error) {
	var (
		user User
		err  error
	)
	o := orm.NewOrm()
	err = o.Raw("SELECT `name`,`mobile` FROM user Where id=? LIMIT 1", id).QueryRow(&user)
	return user, err
}

//通过sql保存用户
func SqlSave(name string, mobile string, avatar string) error {
	var (
		err error
	)
	o := orm.NewOrm()
	_, err = o.Raw("INSERT INTO user (`name`, `mobile`, `avatar`, `status`) VALUES (?, ?, ?, ?)", name, mobile, avatar, 0).Exec()
	return err
}

//原生sql修改用户名
func SqlUpdateUsername(id int, name string) error {
	var (
		err error
	)
	o := orm.NewOrm()
	_, err = o.Raw("UPDATE user SET name=? WHERE id=?", name, id).Exec()
	return err
}

//原生sql删除用户
func SqlDelete(id int) error {
	o := orm.NewOrm()
	_, err := o.Raw("DELETE FROM user WHERE id=?", id).Exec()
	return err
}

//原生sql实现获取用户列表
func SqlList() (int64, []User, error) {
	var (
		users []User
	)
	o := orm.NewOrm()
	num, err := o.Raw("SELECT * FROM user WHERE id>? ORDER BY id DESC LIMIT 2", 10).QueryRows(&users)
	return num, users, err
}
