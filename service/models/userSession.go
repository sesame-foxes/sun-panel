package models

import "time"

// 用户登录会话表（用于登录设备管理）
// 每次登录生成一条记录，记录该次登录的 cToken 及设备信息
type UserSession struct {
	BaseModel
	CtsToken        string `gorm:"type:varchar(100);uniqueIndex;index" json:"ctsToken"` // 会话token（前端持有的cToken）
	UserId          uint   `gorm:"index" json:"userId"`                                 // 所属用户
	Device          string `gorm:"type:varchar(100)" json:"device"`                     // 浏览器名称（如 Chrome / Edge，解析自 User-Agent）
	OsName          string `gorm:"type:varchar(50)" json:"osName"`                      // 操作系统名称（如 Android / Windows / iPhone）
	OsVersion       string `gorm:"type:varchar(50)" json:"osVersion"`                   // 操作系统版本（如 14 / 10/11，可能为空）
	DeviceModel     string `gorm:"type:varchar(100)" json:"deviceModel"`                // 设备型号（如 Pixel 8 Pro，电脑通常为空）
	BrowserVersion  string `gorm:"type:varchar(50)" json:"browserVersion"`              // 浏览器版本（如 120，可能为空）
	Ip              string `gorm:"type:varchar(100)" json:"ip"`                         // 登录IP
	LastTime time.Time `json:"lastTime"`                                                // 最后活跃时间
}

// 根据cToken查询会话
func (m *UserSession) GetByCtsToken(ctsToken string) (UserSession, error) {
	session := UserSession{}
	err := Db.Where("cts_token=?", ctsToken).First(&session).Error
	return session, err
}

// 查询某用户的所有会话
func (m *UserSession) GetByUserId(userId uint) ([]UserSession, error) {
	sessions := []UserSession{}
	err := Db.Where("user_id=?", userId).Order("last_time desc").Find(&sessions).Error
	return sessions, err
}

// 删除指定会话（按cToken+userId，防止越权删除他人会话）
func (m *UserSession) DeleteByCtsToken(ctsToken string, userId uint) error {
	return Db.Where("cts_token=? AND user_id=?", ctsToken, userId).Delete(&UserSession{}).Error
}

// 删除某用户的所有会话
func (m *UserSession) DeleteByUserId(userId uint) error {
	return Db.Where("user_id=?", userId).Delete(&UserSession{}).Error
}

// 删除离线（最后活跃）超过 days 天的会话，用于自动清理过期设备
func (m *UserSession) DeleteExpired(days int) (int64, error) {
	deadline := time.Now().AddDate(0, 0, -days)
	res := Db.Where("last_time < ?", deadline).Delete(&UserSession{})
	return res.RowsAffected, res.Error
}

// 更新指定会话的最后活跃时间和 IP（IP 变化时才更新）
// 用于登录设备列表接口实时刷新当前设备状态
func (m *UserSession) TouchByCtsToken(ctsToken string, ip string) error {
	session := UserSession{}
	if err := Db.Where("cts_token=?", ctsToken).First(&session).Error; err != nil {
		return err
	}
	updates := map[string]interface{}{
		"last_time": time.Now(),
	}
	if ip != "" && ip != session.Ip {
		updates["ip"] = ip
	}
	return Db.Model(&UserSession{}).Where("id=?", session.ID).Updates(updates).Error
}