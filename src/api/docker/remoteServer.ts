import { post } from '@/utils/request'

// 获取远程Docker服务器列表
export function getRemoteServerList<T>() {
  return post<T>({
    url: '/docker/remoteServer/getList',
  })
}

// 保存远程Docker服务器列表
export function saveRemoteServerList<T>(servers: Docker.RemoteServer.Info[]) {
  return post<T>({
    url: '/docker/remoteServer/save',
    data: { servers },
  })
}
