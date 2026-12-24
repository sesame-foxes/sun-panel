package middleware

import (
	"fmt"
	"time"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
)

func LoginInterceptor(c *gin.Context) {
	fmt.Println("[LOGIN_INTERCEPTOR] called, path=", c.Request.URL.Path)

	// 继续执行后续的操作，再回来
	// c.Next()

	// 获得token
	cToken := c.GetHeader("token")
	cTokenPrefix := cToken
	if len(cToken) > 20 {
		cTokenPrefix = cToken[:20]
	}
	fmt.Println("[LOGIN_INTERCEPTOR] cToken=", cTokenPrefix)

	// 没有token信息视为未登录
	if cToken == "" {
		fmt.Println("[LOGIN_INTERCEPTOR] cToken is empty")
		apiReturn.ErrorByCode(c, apiReturn.ErrCodeNotLoggedIn)
		c.Abort() // 终止执行后续的操作，一般配合return使用
		return
	}

	token := ""
	{
		var ok bool
		token, ok = global.CUserToken.Get(cToken)
		// 可能已经安全退出或者很久没有使用已过期
		if !ok || token == "" {
			apiReturn.ErrorByCode(c, apiReturn.ErrCodeTokenExpired)
			c.Abort() // 终止执行后续的操作，一般配合return使用
			return
		}
	}

	// 直接返回缓存的用户信息
	if userInfo, success := global.UserToken.Get(token); success {
		c.Set("userInfo", userInfo)
		// 异步更新会话活跃信息（缓存命中时也要更新）
		fmt.Println("[TEST] cache hit, calling updateSessionActive, ip=", c.ClientIP())
		go updateSessionActive(cToken, c.ClientIP())
		return
	}

	global.Logger.Debug("准备查询数据库的用户资料", token)

	mUser := models.User{}
	// 去库中查询是否存在该用户；否则返回错误
	if info, err := mUser.GetUserInfoByToken(token); err != nil || info.Token == "" || info.ID == 0 {
		apiReturn.ErrorByCode(c, apiReturn.ErrCodeTokenExpired)
		c.Abort()
		return
	} else {
		// 通过 设置当前用户信息 (这里可能存在了自动续期的功能)
		global.UserToken.SetDefault(info.Token, info)
		global.CUserToken.SetDefault(cToken, token)
		c.Set("userInfo", info)

		// 异步更新会话活跃信息（不阻塞请求）
		go updateSessionActive(cToken, c.ClientIP())
	}

}

// 更新会话最后活跃时间和IP（设备可能换了网络环境，IP会变化）
func updateSessionActive(cToken string, ip string) {
	// 安全截取 cToken 前 10 位用于日志
	cTokenPrefix := cToken
	if len(cToken) > 10 {
		cTokenPrefix = cToken[:10]
	}
	fmt.Println("[DEBUG] updateSessionActive called, cToken=", cTokenPrefix, "... ip=", ip)
	mSession := models.UserSession{}
	session, err := mSession.GetByCtsToken(cToken)
	if err != nil {
		// 会话记录不存在（如旧数据升级前登录的会话），记录调试日志便于排查
		fmt.Println("[DEBUG] session not found for cToken:", cTokenPrefix, " err=", err.Error())
		return
	}
	// 调试：打印 IP 对比
	fmt.Println("[DEBUG] session IP check: db=", session.Ip, " request=", ip)
	updates := map[string]interface{}{
		"last_time": time.Now(),
	}
	// IP 变化时才更新
	if ip != "" && ip != session.Ip {
		updates["ip"] = ip
	}
	if err := global.Db.Model(&models.UserSession{}).Where("id=?", session.ID).Updates(updates).Error; err != nil {
		fmt.Println("[DEBUG] update session active error:", err.Error())
	}
}

// 不验证缓存直接验证库省去没有缓存每次都要手动登录的问题
func LoginInterceptorDev(c *gin.Context) {

	// 获得token
	token := c.GetHeader("token")
	mUser := models.User{}

	// 去库中查询是否存在该用户；否则返回错误
	if info, err := mUser.GetUserInfoByToken(token); err != nil || info.ID == 0 {
		apiReturn.ErrorByCode(c, apiReturn.ErrCodeTokenExpired)
		c.Abort()
		return
	} else {
		// 通过
		// 设置当前用户信息
		c.Set("userInfo", info)
	}
}

// 调试模式登录-直接输入用户id模拟登录（不安全）
func LoginInterceptorDebug(c *gin.Context) {
	mUser := models.User{}
	// 去库中查询是否存在该用户；否则返回错误
	if info, err := mUser.GetUserInfoByUid(1); err != nil || info.ID == 0 {
		apiReturn.ErrorByCode(c, apiReturn.ErrCodeTokenExpired)
		c.Abort()
		return
	} else {
		// 通过
		// 设置当前用户信息
		c.Set("userInfo", info)
	}
}
