package system

import (
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type SessionApi struct{}

// 会话列表项
type sessionItem struct {
	Id        uint   `json:"id"`
	CtsToken  string `json:"ctsToken"`
	Device    string `json:"device"`
	Ip        string `json:"ip"`
	LoginTime string `json:"loginTime"`
	LastTime  string `json:"lastTime"`
	IsCurrent bool   `json:"isCurrent"`
}

// 获取当前账号的登录设备（会话）列表
func (a *SessionApi) GetList(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	currentCToken := c.GetHeader("token")

	sessions, err := (&models.UserSession{}).GetByUserId(userInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	list := make([]sessionItem, 0, len(sessions))
	for _, s := range sessions {
		list = append(list, sessionItem{
			Id:        s.ID,
			CtsToken:  s.CtsToken,
			Device:    s.Device,
			Ip:        s.Ip,
			LoginTime: s.CreatedAt.Format("2006-01-02 15:04:05"),
			LastTime:  s.LastTime.Format("2006-01-02 15:04:05"),
			IsCurrent: s.CtsToken == currentCToken,
		})
	}
	apiReturn.SuccessData(c, list)
}

// 踢掉指定会话
func (a *SessionApi) Delete(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	currentCToken := c.GetHeader("token")

	type DeleteSessionStruct struct {
		CtsToken string `json:"ctsToken" validate:"required"`
	}
	params := DeleteSessionStruct{}
	if err := c.ShouldBindBodyWith(&params, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if errMsg, err := base.ValidateInputStruct(&params); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	if params.CtsToken == currentCToken {
		apiReturn.Error(c, "不能踢掉当前会话")
		return
	}

	// 校验会话归属，防止越权删除他人会话
	session := models.UserSession{}
	if _, err := session.GetByCtsToken(params.CtsToken); err != nil || session.UserId != userInfo.ID {
		apiReturn.Error(c, "会话不存在")
		return
	}

	// 删除会话记录
	if err := (&models.UserSession{}).DeleteByCtsToken(params.CtsToken, userInfo.ID); err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	// 清除对应的token缓存映射，使该会话立即失效
	global.CUserToken.Delete(params.CtsToken)

	apiReturn.Success(c)
}

// 踢掉除当前会话外的所有会话
func (a *SessionApi) DeleteOthers(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	currentCToken := c.GetHeader("token")

	sessions, err := (&models.UserSession{}).GetByUserId(userInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	for _, s := range sessions {
		if s.CtsToken == currentCToken {
			continue
		}
		global.Db.Delete(&models.UserSession{}, s.ID)
		global.CUserToken.Delete(s.CtsToken)
	}

	apiReturn.Success(c)
}