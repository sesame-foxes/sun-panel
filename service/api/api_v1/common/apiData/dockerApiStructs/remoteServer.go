package dockerApiStructs

// 远程Docker服务器信息
type RemoteServer struct {
	Name string `json:"name"`
	Addr string `json:"addr"`
}

// 远程Docker服务器列表
type RemoteServerList []RemoteServer

// 保存远程Docker服务器请求（整体覆盖保存）
type SaveRemoteServerReq struct {
	Servers RemoteServerList `json:"servers"`
}