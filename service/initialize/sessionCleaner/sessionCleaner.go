package sessionCleaner

import (
	"sun-panel/global"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"
	"time"
)

// 启动登录会话自动清理任务
// defaultExpireDays: 默认清理天数（来自配置文件，系统设置未配置时使用）
// 每天执行一次清理；每次执行时优先读取系统设置中的天数（支持在线修改，无需重启）
func Start(defaultExpireDays int) {
	go func() {
		// 启动后延迟5分钟执行首次清理，避免启动高峰期占用资源
		time.Sleep(5 * time.Minute)

		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()

		for {
			cleanExpiredSessions(defaultExpireDays)

			select {
			case <-ticker.C:
			}
		}
	}()
}

// 获取当前生效的清理天数
// 优先读取系统设置（在线配置），未配置时回退到默认值（配置文件）
// 返回 0 表示禁用自动清理
func GetExpireDays(defaultExpireDays int) int {
	days := defaultExpireDays
	if err := global.SystemSetting.GetValueByInterface(systemSetting.SESSION_EXPIRE_DAYS, &days); err == nil {
		return days
	}
	return defaultExpireDays
}

func cleanExpiredSessions(defaultExpireDays int) {
	expireDays := GetExpireDays(defaultExpireDays)
	if expireDays <= 0 {
		// 配置为0或负数视为禁用自动清理
		return
	}

	affected, err := (&models.UserSession{}).DeleteExpired(expireDays)
	if err != nil {
		global.Logger.Errorln("session cleaner: delete expired sessions error:", err.Error())
		return
	}
	if affected > 0 {
		global.Logger.Infof("session cleaner: removed %d expired sessions (inactive over %d days)", affected, expireDays)
	}
}