package controller

import (
	"encoding/json"
	"fmt"
	"gin-user-center/app/common"
	"gin-user-center/app/middleware"
	"gin-user-center/app/model"
	"gin-user-center/app/service"

	"gin-user-center/app/schema"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

/**
 * 管理员注册
 */
func Register(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}

	var p schema.Register
	if err := ctx.ValidateJSON(&p); err != nil {
		return
	}

	Adminstrator := model.Adminstrator{
		Phone:    p.Phone,
		Name:     p.Name,
		Password: p.Password,
	}
	adminstrator, err := service.AddAdminstrator(Adminstrator)
	if err != nil {
		ctx.Response(common.ERROR, err.Error(), nil)
		return
	}

	data := gin.H{
		"adminstratorId": adminstrator.AdminstratorId,
		"name":           adminstrator.Name,
	}

	ctx.Response(common.SUCCESS, nil, data)
}

/**
 * 管理员登录
 */
func Login(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}

	var p schema.Login
	if err := ctx.ValidateJSON(&p); err != nil {
		return
	}

	adminstrator, err := service.AddAdminstratorLogin(p.Phone, p.Password)
	if err != nil {
		ctx.Response(common.ERROR, err.Error(), nil)
		return
	}

	data := gin.H{
		"adminstratorId": adminstrator.AdminstratorId,
		"name":           adminstrator.Name,
	}

	value, err := json.Marshal(data)
	if err != nil {
		ctx.Response(common.ERROR, common.SERVER_ERROR, nil)
		return
	}
	session := sessions.Default(c)
	session.Set(common.SESSION_KEY, string(value))
	id := session.Get(common.SESSION_KEY)
	fmt.Println(id)
	session.Save()
	ctx.Response(common.SUCCESS, nil, data)
}

/**
 * 管理员登出
 */
func Logout(c *gin.Context) {
	ctx := middleware.Context{Ctx: c}

	session := sessions.Default(c)
	session.Clear()
	id := session.Get(common.SESSION_KEY)
	fmt.Println(id)
	session.Save()
	data := gin.H{}

	ctx.Response(common.SUCCESS, nil, data)
}
