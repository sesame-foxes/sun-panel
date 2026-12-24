package sessionCleaner

import (
	"sun-panel/global"
	"sun-panel/models"
	"time"
)

// 启动登录会话自动清理任务
// expireDays: 离线（最后活跃）超过该天数的会话将被自动删除
// 每天凌晨执行一次清理
func Start(expireDays int) {
	if expireDays <= 0 {
		// 配置为0或负数视为禁用自动清理
		return
	}

	go func() {
		// 启动后延迟5分钟执行首次清理，避免启动高峰期占用资源
		time.Sleep(5 * time.Minute)

		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()

		for {
			cleanExpiredSessions(expireDays)

			select {
			case <-ticker.C:
			}
		}
	}()
}

func cleanExpiredSessions(expireDays int) {
	affected, err := (&models.UserSession{}).DeleteExpired(expireDays)
	if err != nil {
		global.Logger.Errorln("session cleaner: delete expired sessions error:", err.Error())
		return
	}
	if affected > 0 {
		global.Logger.Infof("session cleaner: removed %d expired sessions (inactive over %d days)", affected, expireDays)
	}
}