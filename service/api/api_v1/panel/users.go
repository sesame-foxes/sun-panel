package panel

import (
	"errors"
	"fmt"
	"strings"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/api/api_v1/common/base"
	"sun-panel/global"
	"sun-panel/lib/cmn"
	"sun-panel/lib/cmn/systemSetting"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

// 此API 临时使用，后期带有管理功能，将废除！！！
type UsersApi struct {
}

var (
	ErrUsersApiAtLeastKeepOne = errors.New("at least keep one")
)

func (a UsersApi) Create(c *gin.Context) {
	param := models.User{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if errMsg, err := base.ValidateInputStruct(param); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	param.Username = strings.TrimSpace(param.Username)
	if len(param.Username) < 5 {
		apiReturn.ErrorParamFomat(c, "The account must be no less than 5 characters long")
		return
	}

	mUser := models.User{
		Username:  strings.TrimSpace(param.Username),
		Password:  cmn.PasswordEncryption(param.Password),
		Name:      param.Name,
		HeadImage: param.HeadImage,
		Status:    1,
		Role:      param.Role,
		// Mail:      param.Username, 不再保存邮箱账号字段
	}

	// 验证账号是否存在
	if _, err := mUser.CheckUsernameExist(param.Username); err != nil {
		apiReturn.ErrorByCode(c, 1006)
		// apiReturn.Error(c, global.Lang.Get("register.mail_exist"))
		return
	}

	userInfo, err := mUser.CreateOne()

	if err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	apiReturn.SuccessData(c, gin.H{"userId": userInfo.ID})
}

func (a UsersApi) Deletes(c *gin.Context) {
	type UserIds struct {
		UserIds []uint
	}
	param := UserIds{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		c.Abort()
		return
	}

	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		mitemIconGroup := models.ItemIconGroup{}

		for _, v := range param.UserIds {
			// 删除图标
			if err := tx.Delete(&models.ItemIcon{}, "user_id=?", v).Error; err != nil {
				return err
			}
			// 删除分组
			if err := mitemIconGroup.DeleteByUserId(tx, v); err != nil {
				return err
			}
			// 删除模块配置
			if err := tx.Delete(&models.ModuleConfig{}, "user_id=?", v).Error; err != nil {
				return err
			}
			// 删除用户配置
			if err := tx.Delete(&models.ModuleConfig{}, "user_id=?", v).Error; err != nil {
				return err
			}
			// 删除登录会话记录
			if err := tx.Delete(&models.UserSession{}, "user_id=?", v).Error; err != nil {
				return err
			}
			// // 删除文件记录（不删除资源文件）
			// if err := tx.Delete(&models.File{}, "user_id=?", v).Error; err != nil {
			// 	return err
			// }
		}

		if err := tx.Delete(&models.User{}, &param.UserIds).Error; err != nil {
			apiReturn.ErrorDatabase(c, err.Error())
			return err
		}

		// 验证是否还存在管理员
		var count int64
		if err := tx.Model(&models.User{}).Where("role=?", 1).Count(&count).Error; err != nil {
			return err
		} else if count == 0 {
			return ErrUsersApiAtLeastKeepOne
		}

		return nil
	})
	if txErr == ErrUsersApiAtLeastKeepOne {
		apiReturn.ErrorByCode(c, 1201)
		return
	} else if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	apiReturn.Success(c)
}

func (a UsersApi) Update(c *gin.Context) {
	param := models.User{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		c.Abort()
		return
	}

	if param.Password == "" {
		param.Password = "-" // 修改不允许修改密码，为了验证通过
	}

	// param.Mail = param.Username // 密码邮箱同时修改
	if errMsg, err := base.ValidateInputStruct(param); err != nil {
		apiReturn.ErrorParamFomat(c, errMsg)
		return
	}

	param.Username = strings.Trim(param.Username, " ")
	if len(param.Username) < 3 {
		// 账号不得少于3个字符
		apiReturn.ErrorParamFomat(c, "The account must be no less than 3 characters long")
		return
	}

	allowField := []string{"Username", "Name", "Mail", "Token", "Role"}

	// 密码不为默认“-”空，修改密码
	if param.Password != "-" {
		param.Password = cmn.PasswordEncryption(param.Password)
		allowField = append(allowField, "Password")
	}

	mUser := models.User{}

	userInfo := models.User{}
	// 验证账号是否存在
	if user, err := mUser.CheckUsernameExist(param.Username); err != nil {
		userInfo = user
		if user.ID != param.ID {
			apiReturn.ErrorByCode(c, 1006)
			// apiReturn.Error(c, global.Lang.Get("register.mail_exist"))
			return
		}
	} else {
		userInfo = user
	}

	param.Token = "" // 修改资料就重置token
	if err := global.Db.Select(allowField).Where("id=?", param.ID).Updates(&param).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}
	// global.Logger.Debug("修改资料清空token", userInfo.Token)
	global.UserToken.Delete(userInfo.Token) // 更新用户信息
	// token被重置，该用户所有登录会话失效，清理会话记录
	if err := (&models.UserSession{}).DeleteByUserId(param.ID); err != nil {
		global.Logger.Errorln("user update delete sessions error:", err.Error())
	}
	// 返回token等基本信息
	apiReturn.SuccessData(c, param)
}

func (a UsersApi) GetList(c *gin.Context) {

	type ParamsStruct struct {
		models.User
		Limit   int
		Page    int
		Keyword string `json:"keyword"`
	}

	param := ParamsStruct{}
	if err := c.ShouldBindBodyWith(&param, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		c.Abort()
		return
	}

	var (
		list  []models.User
		count int64
	)
	db := global.Db

	// 查询条件
	if param.Keyword != "" {
		db = db.Where("name LIKE ? OR username LIKE ?", "%"+param.Keyword+"%", "%"+param.Keyword+"%")
	}

	if err := db.Omit("Password").Limit(param.Limit).Offset((param.Page - 1) * param.Limit).Find(&list).Limit(-1).Offset(-1).Count(&count).Error; err != nil {
		apiReturn.ErrorDatabase(c, err.Error())
		return
	}

	// resMap := []map[string]interface{}{}
	// for _, v := range list {
	// 	resMap = append(resMap, map[string]interface{}{
	// 		"userId":    v.ID,
	// 		"name":      v.Name,
	// 		"headImage": v.HeadImage,
	// 		"status":    v.Status,
	// 		"role":      v.Role,
	// 		"username":  v.Username,
	// 	})
	// }

	apiReturn.SuccessListData(c, list, count)
}

func (a UsersApi) SetPublicVisitUser(c *gin.Context) {
	type Req struct {
		UserId *uint `json:"userId"`
	}

	req := Req{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if req.UserId != nil {
		userInfo := models.User{}
		if err := global.Db.First(&userInfo, "id=?", req.UserId).Error; err != nil {
			fmt.Println(err, userInfo)
			apiReturn.ErrorDataNotFound(c)
			return
		}
	}

	if err := global.SystemSetting.Set(systemSetting.PANEL_PUBLIC_USER_ID, req.UserId); err != nil {
		apiReturn.Error(c, "set fail")
		return
	}
	apiReturn.Success(c)
}

func (a UsersApi) GetPublicVisitUser(c *gin.Context) {
	var userId *uint
	if err := global.SystemSetting.GetValueByInterface(systemSetting.PANEL_PUBLIC_USER_ID, &userId); err == nil && userId != nil {
		userInfo := models.User{}
		if err := global.Db.First(&userInfo, "id=?", userId).Error; err == nil {
			apiReturn.SuccessData(c, userInfo)
			return
		}
	}

	// 没有此配置
	apiReturn.ErrorDataNotFound(c)
}

// CopyReq 复制账号请求
type CopyReq struct {
	SourceUserId uint   `json:"sourceUserId"` // 被复制的账号 ID
	Username     string `json:"username"`     // 新账号
	Password     string `json:"password"`     // 新密码
	Name         string `json:"name"`         // 新昵称
	Role         int    `json:"role"`         // 新角色
	HeadImage    string `json:"headImage"`    // 头像（可留空，留空则沿用被复制账号）
}

// Copy 复制账号：创建新账号，并复制其全部页面数据（导航卡片、分组、页面布局、背景图片等）
func (a UsersApi) Copy(c *gin.Context) {
	req := CopyReq{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 5 {
		apiReturn.ErrorParamFomat(c, "The account must be no less than 5 characters long")
		return
	}
	if req.Password == "" {
		apiReturn.ErrorParamFomat(c, "password is required")
		return
	}

	// 验证被复制账号存在
	sourceUser := models.User{}
	if err := global.Db.First(&sourceUser, "id=?", req.SourceUserId).Error; err != nil {
		apiReturn.ErrorDataNotFound(c)
		return
	}

	// 验证新账号不存在
	checkUser := models.User{}
	if _, err := checkUser.CheckUsernameExist(req.Username); err != nil {
		apiReturn.ErrorByCode(c, 1006)
		return
	}

	txErr := global.Db.Transaction(func(tx *gorm.DB) error {
		// 1. 创建新用户
		newUser := models.User{
			Username:  req.Username,
			Password:  cmn.PasswordEncryption(req.Password),
			Name:      req.Name,
			HeadImage: req.HeadImage,
			Status:    1,
			Role:      req.Role,
		}
		if err := tx.Create(&newUser).Error; err != nil {
			return err
		}
		newUserId := newUser.ID
		oldUserId := req.SourceUserId

		// 2. 复制分组（卡片依赖分组 ID，需先复制并建立 旧ID->新ID 映射）
		var sourceGroups []models.ItemIconGroup
		if err := tx.Where("user_id=?", oldUserId).Find(&sourceGroups).Error; err != nil {
			return err
		}
		groupIdMap := make(map[uint]uint, len(sourceGroups))
		for _, g := range sourceGroups {
			oldId := g.ID
			newGroup := models.ItemIconGroup{
				Icon:            g.Icon,
				Title:           g.Title,
				OnlyName:        g.OnlyName,
				Description:     g.Description,
				Sort:            g.Sort,
				PublicVisitHide: g.PublicVisitHide,
				UserId:          newUserId,
				CardStyle:       g.CardStyle,
			}
			if err := tx.Create(&newGroup).Error; err != nil {
				return err
			}
			groupIdMap[oldId] = newGroup.ID
		}

		// 3. 复制卡片（导航按钮），按映射重新关联分组
		var sourceItems []models.ItemIcon
		if err := tx.Where("user_id=?", oldUserId).Find(&sourceItems).Error; err != nil {
			return err
		}
		for _, item := range sourceItems {
			newGroupId, ok := groupIdMap[uint(item.ItemIconGroupId)]
			var newGroupIdInt int
			if ok {
				newGroupIdInt = int(newGroupId)
			} else {
				newGroupIdInt = item.ItemIconGroupId
			}
			newItem := models.ItemIcon{
				CardType:        item.CardType,
				IconJson:        item.IconJson,
				Title:           item.Title,
				OnlyName:        item.OnlyName,
				Url:             item.Url,
				LanUrl:          item.LanUrl,
				Description:     item.Description,
				OpenMethod:      item.OpenMethod,
				Sort:            item.Sort,
				BackgroundColor: item.BackgroundColor,
				ItemIconGroupId: newGroupIdInt,
				ExpandParam:     item.ExpandParam,
				UserId:          newUserId,
			}
			if err := tx.Create(&newItem).Error; err != nil {
				return err
			}
		}

		// 4. 复制模块配置（页面布局等）
		var sourceModules []models.ModuleConfig
		if err := tx.Where("user_id=?", oldUserId).Find(&sourceModules).Error; err != nil {
			return err
		}
		for _, m := range sourceModules {
			newModule := models.ModuleConfig{
				UserId:    newUserId,
				Name:      m.Name,
				ValueJson: m.ValueJson,
			}
			if err := tx.Create(&newModule).Error; err != nil {
				return err
			}
		}

		// 5. 复制用户配置（面板样式 / 背景图片 / 搜索引擎）
		var sourceCfg models.UserConfig
		if err := tx.First(&sourceCfg, "user_id=?", oldUserId).Error; err == nil {
			newCfg := models.UserConfig{
				UserId:             newUserId,
				PanelJson:          sourceCfg.PanelJson,
				SearchEngineJson:   sourceCfg.SearchEngineJson,
			}
			if err := tx.Create(&newCfg).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if txErr != nil {
		apiReturn.ErrorDatabase(c, txErr.Error())
		return
	}

	apiReturn.Success(c)
}
