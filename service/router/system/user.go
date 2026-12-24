package system

import (
	"sun-panel/api/api_v1"
	"sun-panel/api/api_v1/middleware"

	"github.com/gin-gonic/gin"
)

func InitUserRouter(router *gin.RouterGroup) {
	api := api_v1.ApiGroupApp.ApiSystem.UserApi
	sessionApi := api_v1.ApiGroupApp.ApiSystem.SessionApi
	r := router.Group("", middleware.LoginInterceptor)
	r.POST("/user/getInfo", api.GetInfo)
	r.POST("/user/updatePassword", api.UpdatePasssword)
	r.POST("/user/updateInfo", api.UpdateInfo)
	r.POST("/user/getReferralCode", api.GetReferralCode)

	// 登录设备（会话）管理
	r.POST("/user/session/getList", sessionApi.GetList)
	r.POST("/user/session/delete", sessionApi.Delete)
	r.POST("/user/session/deleteOthers", sessionApi.DeleteOthers)
	r.POST("/user/session/getCleanConfig", sessionApi.GetCleanConfig)
	r.POST("/user/session/setCleanConfig", sessionApi.SetCleanConfig)

	// 公开模式
	rPublic := router.Group("", middleware.PublicModeInterceptor)
	{
		rPublic.POST("/user/getAuthInfo", api.GetAuthInfo)
	}
}
