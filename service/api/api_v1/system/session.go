package system

import (
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/initialize/sessionCleaner"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type SessionApi struct{}

// 会话列表项
type sessionItem struct {
	Id             uint   `json:"id"`
	CtsToken       string `json:"ctsToken"`
	Device         string `json:"device"`
	OsName         string `json:"osName"`
	OsVersion      string `json:"osVersion"`
	DeviceModel    string `json:"deviceModel"`
	BrowserVersion string `json:"browserVersion"`
	Ip             string `json:"ip"`
	LoginTime      string `json:"loginTime"`
	LastTime       string `json:"lastTime"`
	IsCurrent      bool   `json:"isCurrent"`
}

// 获取当前账号的登录设备（会话）列表
func (a *SessionApi) GetList(c *gin.Context) {
	userInfo, _ := base.GetCurrentUserInfo(c)
	currentCToken := c.GetHeader("token")

	// 同步更新当前会话的 IP 和最后活跃时间，保证列表数据实时准确
	// （异步更新存在延迟，会导致列表短暂显示旧 IP）
	if err := (&models.UserSession{}).TouchByCtsToken(currentCToken, c.ClientIP()); err != nil {
		global.Logger.Errorln("touch current session error:", err.Error())
	}

	sessions, err := (&models.UserSession{}).GetByUserId(userInfo.ID)
	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	list := make([]sessionItem, 0, len(sessions))
	for _, s := range sessions {
		list = append(list, sessionItem{
			Id:             s.ID,
			CtsToken:       s.CtsToken,
			Device:         s.Device,
			OsName:         s.OsName,
			OsVersion:      s.OsVersion,
			DeviceModel:    s.DeviceModel,
			BrowserVersion: s.BrowserVersion,
			Ip:             s.Ip,
			LoginTime:      s.CreatedAt.Format("2006-01-02 15:04:05"),
			LastTime:       s.LastTime.Format("2006-01-02 15:04:05"),
			IsCurrent:      s.CtsToken == currentCToken,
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
	mSession := models.UserSession{}
	session, err := mSession.GetByCtsToken(params.CtsToken)
	if err != nil || session.UserId != userInfo.ID {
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

// 获取会话自动清理天数配置
func (a *SessionApi) GetCleanConfig(c *gin.Context) {
	days := sessionCleaner.GetExpireDays()
	apiReturn.SuccessData(c, gin.H{
		"expireDays": days,
	})
}

// 设置会话自动清理天数（在线配置，无需重启）
func (a *SessionApi) SetCleanConfig(c *gin.Context) {
	type SetCleanConfigStruct struct {
		ExpireDays int `json:"expireDays" validate:"min=0,max=365"`
	}
	params := SetCleanConfigStruct{}
	if err := c.ShouldBindBodyWith(&params, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}
	if errMsg, err := base.ValidateInputStruct(&params); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	// 保存到系统设置（带缓存，立即生效）
	if err := global.SystemSetting.Set(systemSetting.SESSION_EXPIRE_DAYS, params.ExpireDays); err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	apiReturn.Success(c)
}