package biz

import (
	"errors"
	"strings"
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/global"
)

const (
	// 本机Docker服务器名称
	DockerLocalServerName = "local"
	// 远程Docker服务器列表系统配置Key
	DockerRemoteServerSettingKey = "docker_remote_servers"
)

type DockerRemoteType struct {
}

// GetRemoteServers 获取远程Docker服务器列表
func (g *DockerRemoteType) GetRemoteServers() (dockerApiStructs.RemoteServerList, error) {
	servers := dockerApiStructs.RemoteServerList{}
	if err := global.SystemSetting.GetValueByInterface(DockerRemoteServerSettingKey, &servers); err != nil {
		return dockerApiStructs.RemoteServerList{}, nil
	}
	return servers, nil
}

// SaveRemoteServers 保存远程Docker服务器列表（整体覆盖）
func (g *DockerRemoteType) SaveRemoteServers(servers dockerApiStructs.RemoteServerList) error {
	if servers == nil {
		servers = dockerApiStructs.RemoteServerList{}
	}

	for _, s := range servers {
		if strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Addr) == "" {
			return errors.New("服务器名称和地址不能为空")
		}
	}

	return global.SystemSetting.Set(DockerRemoteServerSettingKey, servers)
}

// FindRemoteServerByName 根据名称查找远程服务器
func (g *DockerRemoteType) FindRemoteServerByName(name string) (dockerApiStructs.RemoteServer, error) {
	servers, err := g.GetRemoteServers()
	if err != nil {
		return dockerApiStructs.RemoteServer{}, err
	}
	for _, s := range servers {
		if s.Name == name {
			return s, nil
		}
	}
	return dockerApiStructs.RemoteServer{}, errors.New("not found")
}