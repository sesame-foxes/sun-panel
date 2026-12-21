package docker

import (
	"context"
	"sun-panel/api/api_v1/common/apiData/dockerApiStructs"
	"sun-panel/api/api_v1/common/apiReturn"
	"sun-panel/biz"
	"sun-panel/lib/cmn"
	"sun-panel/lib/docker"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type Container struct {
}

// containerClient 根据服务器名称获取docker客户端，本机返回nil由调用方处理
func (a *Container) getDockerClientByServer(server string) (*client.Client, error) {
	if server == "" || server == biz.DockerLocalServerName {
		return docker.NewDockerClient()
	}

	remote, err := biz.DockerRemote.FindRemoteServerByName(server)
	if err != nil {
		return nil, err
	}

	return docker.NewDockerClientByHost(remote.Addr)
}

func (a *Container) GetList(c *gin.Context) {
	// req := commonApiStructs.RequestPage{}
	// if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
	// 	apiReturn.ErrorParamFomat(c, err.Error())
	// 	return
	// }

	var (
		client docker.Client
		err    error
	)
	client, err = docker.NewClient()
	if err != nil {
		apiReturn.ErrorDockerClientFail(c, err.Error())
		return
	}
	defer client.Close()

	resp := []dockerApiStructs.ContainerInfoResp{}
	if list, err := client.ListAllContainers(); err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	} else {
		for _, v := range list {
			resp = append(resp, dockerApiStructs.ContainerInfoResp{
				ContainerInfo: dockerApiStructs.ContainerInfo{
					ID:         v.ID,
					Name:       v.Names[0][1:],
					Server:     biz.DockerLocalServerName,
					Image:      v.Image,
					State:      v.State,
					Status:     v.Status,
					CreateTime: time.Unix(v.Created, 0).Format(cmn.TimeFormatMode1),
					Ports:      a.respPorts(v.Ports),
				},
			})
		}
	}

	// 追加远程Docker服务器容器
	if remoteServers, err := biz.DockerRemote.GetRemoteServers(); err == nil {
		for _, server := range remoteServers {
			if remoteContainers, err := a.listContainersByServer(server.Name, server.Addr); err == nil {
				for _, v := range remoteContainers {
					resp = append(resp, dockerApiStructs.ContainerInfoResp{
						ContainerInfo: dockerApiStructs.ContainerInfo{
							ID:         v.ID,
							Name:       v.Names[0][1:],
							Server:     server.Name,
							Image:      v.Image,
							State:      v.State,
							Status:     v.Status,
							CreateTime: time.Unix(v.Created, 0).Format(cmn.TimeFormatMode1),
							Ports:      a.respPorts(v.Ports),
						},
					})
				}
			}
		}
	}

	apiReturn.SuccessListData(c, resp, 0)
}

// listContainersByServer 根据服务器名称和地址获取容器列表
func (a *Container) listContainersByServer(serverName, addr string) ([]types.Container, error) {
	cli, err := docker.NewDockerClientByHost(addr)
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	options := container.ListOptions{}
	options.All = true
	return cli.ContainerList(context.Background(), options)
}

func (a *Container) respPorts(ports []types.Port) []dockerApiStructs.ContainerPort {
	respPorts := []dockerApiStructs.ContainerPort{}
	for _, vPort := range ports {
		respPorts = append(respPorts, dockerApiStructs.ContainerPort{
			IP:          vPort.IP,
			PrivatePort: vPort.PrivatePort,
			PublicPort:  vPort.PublicPort,
			Type:        dockerApiStructs.PostType(vPort.Type),
		})
	}
	return respPorts
}

func (a *Container) ExecSwitchActionByContainerID(c *gin.Context) {

	if biz.ProAuth.ProIsExpired() {
		// 没有PRO授权
		apiReturn.ErrorByCode(c, apiReturn.ErrCodeNoPROAuthorization)
		return
	}

	req := dockerApiStructs.ExecSwitchActionByContainerIDReq{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	var (
		cli *client.Client
		err error
	)
	cli, err = a.getDockerClientByServer(req.Server)
	if err != nil {
		apiReturn.ErrorDockerClientFail(c, err.Error())
		return
	}
	defer cli.Close()

	ctx := context.Background()

	if req.Action {
		startOptions := container.StartOptions{}
		err = cli.ContainerStart(ctx, req.ID, startOptions)
	} else {
		startOptions := container.StopOptions{}
		err = cli.ContainerStop(ctx, req.ID, startOptions)
	}

	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	apiReturn.Success(c)

}

// 获取容器状态
func (a *Container) GetContainerStatus(c *gin.Context) {
	req := dockerApiStructs.ExecSwitchActionByContainerIDReq{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	resp := dockerApiStructs.ContainerStats{}

	cli, err := a.getDockerClientByServer(req.Server)
	if err != nil {
		apiReturn.ErrorDockerClientFail(c, err.Error())
		return
	}
	defer cli.Close()

	ctx := context.Background()

	inspectData, err := cli.ContainerInspect(ctx, req.ID)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}
	resp.RunStatus = inspectData.State.Status

	statsData, err := biz.Docker.GetContainerStatsByClient(ctx, cli, req.ID)
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}

	resp.CPUPercent = statsData.CPUPercent
	resp.Memory = statsData.Memory
	resp.Cache = statsData.Cache
	resp.IORead = statsData.IORead
	resp.IOWrite = statsData.IOWrite
	resp.NetworkRX = statsData.NetworkRX
	resp.NetworkTX = statsData.NetworkTX
	resp.ShotTime = time.Now()

	apiReturn.SuccessData(c, resp)
}

// 获取多个容器的状态（支持本机与远程容器）
func (a *Container) GetContainersState(c *gin.Context) {
	// 支持两种请求格式：
	// 1. 兼容旧格式：["id1", "id2"]（仅本机容器）
	// 2. 新格式：{"ids": ["id1", "id2"], "servers": {"id1": "local", "id2": "server-name"}}
	type reqBody struct {
		Ids     []string          `json:"ids"`
		Servers map[string]string `json:"servers"`
	}

	req := reqBody{}
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		// 尝试按旧格式解析（数组）
		var reqIds []string
		if err2 := c.ShouldBindBodyWith(&reqIds, binding.JSON); err2 != nil {
			apiReturn.ErrorParamFomat(c, err.Error())
			return
		}
		req.Ids = reqIds
	}

	resp := map[string]dockerApiStructs.ContainerStats{}

	// 按服务器分组，每个服务器只创建一次客户端
	clientMap := map[string]*client.Client{}
	defer func() {
		for _, cli := range clientMap {
			cli.Close()
		}
	}()

	for _, v := range req.Ids {
		temp := dockerApiStructs.ContainerStats{}
		server := "local"
		if s, ok := req.Servers[v]; ok && s != "" {
			server = s
		}

		// 获取或创建客户端
		cli, ok := clientMap[server]
		if !ok {
			var err error
			cli, err = a.getDockerClientByServer(server)
			if err != nil {
				temp.RunStatus = "error"
				temp.ErrorMassage = err.Error()
				temp.ShotTime = time.Now()
				resp[v] = temp
				continue
			}
			clientMap[server] = cli
		}

		ctx := context.Background()
		inspectData, err := cli.ContainerInspect(ctx, v)
		if err != nil {
			temp.RunStatus = "error"
			temp.ErrorMassage = err.Error()
			temp.ShotTime = time.Now()
			resp[v] = temp
			continue
		}
		temp.RunStatus = inspectData.State.Status
		temp.ShotTime = time.Now()

		if inspectData.State.Status == "running" {
			stateData, err := biz.Docker.GetContainerStatsByClient(ctx, cli, v)
			if err != nil {
				temp.ErrorMassage = err.Error()
			} else {
				temp.CPUPercent = stateData.CPUPercent
				temp.Memory = stateData.Memory
				temp.Cache = stateData.Cache
				temp.IORead = stateData.IORead
				temp.IOWrite = stateData.IOWrite
				temp.NetworkRX = stateData.NetworkRX
				temp.NetworkTX = stateData.NetworkTX
			}
		}
		resp[v] = temp
	}

	apiReturn.SuccessData(c, resp)

}

type ContainerGetContainerIDByNameReq struct {
	Name   string `json:"name"`
	Server string `json:"server"` // 服务器名称，本机为 local，远程为自定义名称
}

// 根据名称重置容器ID
func (a *Container) GetContainerIDByName(c *gin.Context) {
	req := ContainerGetContainerIDByNameReq{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	var (
		cli *client.Client
		err error
	)
	cli, err = a.getDockerClientByServer(req.Server)
	if err != nil {
		apiReturn.ErrorDockerClientFail(c, err.Error())
		return
	}
	defer cli.Close()

	options := container.ListOptions{}
	options.All = true
	containers, err := cli.ContainerList(context.Background(), options)
	if err != nil {
		apiReturn.ErrorDataNotFound(c)
		return
	}

	var info types.Container
	found := false
	for _, con := range containers {
		if con.Names[0] == "/"+req.Name {
			info = con
			found = true
			break
		}
	}

	if !found {
		apiReturn.ErrorDataNotFound(c)
		return
	}

	apiReturn.SuccessData(c, dockerApiStructs.ContainerInfoResp{
		ContainerInfo: dockerApiStructs.ContainerInfo{
			ID:         info.ID,
			Name:       info.Names[0][1:],
			Server:     biz.DockerLocalServerName,
			Image:      info.Image,
			State:      info.State,
			Status:     info.Status,
			CreateTime: time.Unix(info.Created, 0).Format(cmn.TimeFormatMode1),
			Ports:      a.respPorts(info.Ports),
		},
	})
}

// 保存远程Docker服务器列表
func (a *Container) SaveRemoteServers(c *gin.Context) {
	req := dockerApiStructs.SaveRemoteServerReq{}

	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		apiReturn.ErrorParamFomat(c, err.Error())
		return
	}

	if err := biz.DockerRemote.SaveRemoteServers(req.Servers); err != nil {
		apiReturn.Error(c, err.Error())
		return
	}

	apiReturn.Success(c)
}

// 获取远程Docker服务器列表
func (a *Container) GetRemoteServers(c *gin.Context) {
	servers, err := biz.DockerRemote.GetRemoteServers()
	if err != nil {
		apiReturn.ErrorDocker(c, err.Error())
		return
	}

	apiReturn.SuccessData(c, servers)
}