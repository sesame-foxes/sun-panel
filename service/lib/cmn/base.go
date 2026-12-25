package cmn

import (
	// "calendar-note-gin/assets"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"sun-panel/assets"
	"time"
)

const (
	// 时间格式

	TimeFormatMode1         = "2006-01-02 15:04:05" // 标准格式
	TimeFormatMode4         = "2006-01-02 15:04"    // 标准格式 无秒
	TimeFormatMode2         = "Mon Jan 2 15:04:05 -0700 MST 2006"
	TimeFormatMode3         = "Mon, 2 Jan 2006 15:04:05 -0700 MST" // webdav格式
	TimeYYYY_mm_dd          = "2006-01-02"
	TIME_MODE_REMINDER_TIME = "200601021504" // 提醒定时器的执行时间格式

	// 随机码字典

	RAND_CODE_MODE1 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789" // 大写，小写，数字
	RAND_CODE_MODE2 = "abcdefghijklmnopqrstuvwxyz0123456789"                           // 小写，数字
	RAND_CODE_MODE3 = "0123456789"                                                     // 数字
)

type Version_Info struct {
	Version      string
	Version_code int
}

func GetTime() string {
	return time.Unix(time.Now().Unix(), 0).Format(TimeFormatMode1)
}

// 字符串转时间
func StrToTime(timeMode, formatTimeStr string) (t time.Time, err error) {
	loc, err := time.LoadLocation("Local")
	if err != nil {
		return
	}
	t, err = time.ParseInLocation(timeMode, formatTimeStr, loc) //使用模板在对应时区转化为time.time类型
	return
}

// md5获取
func Md5(str string) string {
	md5Byte := md5.Sum([]byte(str))
	return hex.EncodeToString(md5Byte[:])
}

func RandNum(n int) int {
	rand.Seed(time.Now().Unix())
	return rand.Intn(n)
}

// 随机生成编码
// 随机码字典内容 参考常量 RAND_CODE_MODE*
func BuildRandCode(count int, secret_content string) (code string) {
	return BuildRandCodeBySeed(count, secret_content, time.Now().UnixNano()+int64(rand.Intn(100)))
}

// 随机生成编码 参考常量 RAND_CODE_MODE*
func BuildRandCodeBySeed(count int, secret_content string, seed int64) (code string) {
	// 获取纳秒作为随机数种子
	rand.Seed(seed)
	if secret_content == "" {
		secret_content = RAND_CODE_MODE1
	}
	for i := 0; i < count; i++ {
		code += string(secret_content[rand.Intn(len(secret_content))])
	}
	return code
}

func InSlice(items []string, item string) bool {
	for _, eachItem := range items {
		if eachItem == item {
			return true
		}
	}
	return false
}

// 字符串转int
func StrToInt(str string) int {
	intStr, _ := strconv.Atoi(str)
	return intStr
}

// uint 转string
func UintToStr(c uint) string {
	return strconv.FormatUint(uint64(c), 10)
}

// uint 转string
func StrToUint(s string) uint {
	// i, _ := strconv.Atoi(s)
	u, _ := strconv.ParseUint(s, 10, 64)
	return uint(u)
}

// 获取系统信息
func GetSysVersionInfo() Version_Info {
	cBytes, _ := assets.Asset("assets/version")
	c := string(cBytes)
	info := strings.Split(c, "|")

	return Version_Info{
		Version_code: StrToInt(info[0]),
		Version:      info[1],
	}
}

// 文件是否存在
func PathExists(path string) (bool, error) {

	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// 截取字符串，支持多字节字符
// start：起始下标，负数从从尾部开始，最后一个为-1
// length：截取长度，负数表示截取到末尾
func SubRuneStr(str string, start int, length int) (result string) {
	s := []rune(str)
	total := len(s)
	if total == 0 {
		return
	}
	// 允许从尾部开始计算
	if start < 0 {
		start = total + start
		if start < 0 {
			return
		}
	}
	if start > total {
		return
	}
	// 到末尾
	if length < 0 {
		length = total
	}

	end := start + length
	if end > total {
		result = string(s[start:])
	} else {
		result = string(s[start:end])
	}

	return
}

// 字符串长度
func RuneStrLen(str string) int {
	return len([]rune(str))
}

// 是否在数组中
func InStringArray(arr []string, item string) bool {
	for _, v := range arr {
		if v == item {
			return true
		}
	}
	return true
}

func InArray[T uint | int | int8 | int64 | float32 | float64 | string](arr []T, item T) bool {
	sort.Slice(arr, func(i, j int) bool {
		return arr[i] < arr[j]
	})

	index := sort.Search(len(arr), func(i int) bool {
		return arr[i] >= item
	})

	return index < len(arr) && arr[index] == item
}

// 从Assets文件夹中抽取文件保存到路劲
// AssetsTakeFileToPath("config.ini", targetPath string)
func AssetsTakeFileToPath(assetsPath, targetPath string) error {
	bytes, _ := assets.Asset("assets/" + assetsPath)
	targetPathPath := path.Dir(targetPath)
	exists, err := PathExists(targetPathPath)

	if err != nil {
		return err
	}
	if !exists {
		if err := os.MkdirAll(targetPathPath, 0777); err != nil {
			fmt.Println(456)
			return err
		}
	}
	return os.WriteFile(targetPath, bytes, 0666)
}

// 密码加密
func PasswordEncryption(password string) string {
	return Md5(Md5(Md5(password)))
}

func AnyToJsonStr(anyData any) string {
	bjson, err := json.Marshal(anyData)
	if err != nil {
		log.Panicln("to json error", anyData, "err:", err)
	}
	return string(bjson)
}

// 从 User-Agent 解析设备描述（用于登录设备管理）
// 返回类似 "Windows Chrome" / "iPhone Safari" / "Mac OS Firefox"
// DeviceInfo 设备解析结果（解析自 User-Agent）
type DeviceInfo struct {
	OsName         string // 操作系统名称（Windows / Android / iPhone 等）
	OsVersion      string // 操作系统版本（Android 14 / Windows 10 等，可能为空）
	DeviceModel    string // 设备型号（Pixel 8 Pro 等，电脑通常为空）
	Browser        string // 浏览器名称（Chrome / Edge 等）
	BrowserVersion string // 浏览器版本（120 等，可能为空）
}

// ParseDevice 解析 User-Agent，返回结构化的设备信息
func ParseDevice(userAgent string) DeviceInfo {
	info := DeviceInfo{
		OsName:  "未知系统",
		Browser: "未知浏览器",
	}
	if userAgent == "" {
		return info
	}

	// 操作系统 + 版本 + 型号
	switch {
	case strings.Contains(userAgent, "Windows NT"):
		info.OsName = "Windows"
		// Windows NT 版本映射：10.0 对应 Win10/Win11（UA 无法区分），其余按 NT 版本
		if v := extractWindowsVersion(userAgent); v != "" {
			info.OsVersion = v
		}
	case strings.Contains(userAgent, "iPhone"):
		info.OsName = "iPhone"
		if v := extractAppleVersion(userAgent, "iPhone OS"); v != "" {
			info.OsVersion = strings.ReplaceAll(v, "_", ".")
		}
	case strings.Contains(userAgent, "iPad"):
		info.OsName = "iPad"
		if v := extractAppleVersion(userAgent, "CPU OS"); v != "" {
			info.OsVersion = strings.ReplaceAll(v, "_", ".")
		}
	case strings.Contains(userAgent, "Android"):
		info.OsName = "Android"
		if v := extractAndroidVersion(userAgent); v != "" {
			info.OsVersion = v
		}
		if m := extractAndroidModel(userAgent); m != "" {
			info.DeviceModel = m
		}
	case strings.Contains(userAgent, "Mac OS X") || strings.Contains(userAgent, "Macintosh"):
		info.OsName = "Mac OS"
		if v := extractAppleVersion(userAgent, "Mac OS X"); v != "" {
			info.OsVersion = strings.ReplaceAll(v, "_", ".")
		}
	case strings.Contains(userAgent, "Linux"):
		info.OsName = "Linux"
	}

	// 浏览器 + 版本
	switch {
	case strings.Contains(userAgent, "Edg/"):
		info.Browser = "Edge"
		info.BrowserVersion = extractBrowserVersion(userAgent, "Edg/")
	case strings.Contains(userAgent, "OPR/"):
		info.Browser = "Opera"
		info.BrowserVersion = extractBrowserVersion(userAgent, "OPR/")
	case strings.Contains(userAgent, "MicroMessenger"):
		info.Browser = "微信"
		info.BrowserVersion = extractBrowserVersion(userAgent, "MicroMessenger/")
	case strings.Contains(userAgent, "Firefox/"):
		info.Browser = "Firefox"
		info.BrowserVersion = extractBrowserVersion(userAgent, "Firefox/")
	case strings.Contains(userAgent, "Chrome/"):
		info.Browser = "Chrome"
		info.BrowserVersion = extractBrowserVersion(userAgent, "Chrome/")
	case strings.Contains(userAgent, "Safari/"):
		info.Browser = "Safari"
	}

	return info
}

// extractWindowsVersion 从 UA 中提取 Windows NT 版本并映射为友好版本后缀（不含 "Windows" 前缀，前端会拼 osName）
func extractWindowsVersion(ua string) string {
	idx := strings.Index(ua, "Windows NT ")
	if idx < 0 {
		return ""
	}
	ver := strings.TrimSpace(extractTokenAfter(ua[idx:], "Windows NT "))
	switch ver {
	case "10.0":
		return "10/11"
	case "6.3":
		return "8.1"
	case "6.2":
		return "8"
	case "6.1":
		return "7"
	default:
		return ver
	}
}

// extractAndroidVersion 提取 Android 版本号（如 "Android 14"）
func extractAndroidVersion(ua string) string {
	idx := strings.Index(ua, "Android ")
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(extractTokenAfter(ua[idx:], "Android "))
}

// extractAndroidModel 提取 Android 设备型号（位于 "Android x;" 与下一个 ";" 之间，如 "Pixel 8 Pro"）
func extractAndroidModel(ua string) string {
	idx := strings.Index(ua, "Android ")
	if idx < 0 {
		return ""
	}
	rest := ua[idx:]
	// 跳过版本号，找到第一个 ';'
	semi := strings.Index(rest, ";")
	if semi < 0 {
		return ""
	}
	rest = rest[semi+1:]
	// 型号到下一个 ';' 或 ')' 为止
	end := strings.IndexAny(rest, ";)")
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}

// extractAppleVersion 提取 Apple 系统版本（如 iPhone OS 17_1、Mac OS X 10_15_7）
// marker 形如 "iPhone OS" / "Mac OS X"，版本号紧跟在 marker 后的空格之后
func extractAppleVersion(ua, marker string) string {
	idx := strings.Index(ua, marker)
	if idx < 0 {
		return ""
	}
	rest := ua[idx+len(marker):]
	// 跳过 marker 后的空格，取到下一个空格/分号/括号为止
	rest = strings.TrimSpace(rest)
	end := strings.IndexAny(rest, " );,")
	if end < 0 {
		return rest
	}
	return rest[:end]
}

// extractBrowserVersion 提取浏览器版本号（取第一段数字，如 "120.0.0.0" -> "120"）
func extractBrowserVersion(ua, marker string) string {
	idx := strings.Index(ua, marker)
	if idx < 0 {
		return ""
	}
	ver := strings.TrimSpace(extractTokenAfter(ua[idx:], marker))
	// 只取主版本号
	if dot := strings.Index(ver, "."); dot > 0 {
		ver = ver[:dot]
	}
	return ver
}

// extractTokenAfter 返回 marker 之后到下一个分隔符（空格/分号/右括号/逗号）的子串
func extractTokenAfter(s, marker string) string {
	rest := s[len(marker):]
	end := strings.IndexAny(rest, " );,")
	if end < 0 {
		return rest
	}
	return rest[:end]
}
