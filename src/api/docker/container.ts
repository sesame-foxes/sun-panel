import { post } from '@/utils/request'

export function getList<T>() {
  return post<T>({
    url: '/docker/container/getList',
  })
}

export function execSwitchAction<T>(param: Docker.Container.ExecSwitchActionReq) {
  return post<T>({
    url: '/docker/container/execSwitchActionByContainerID',
    data: param,
  })
}

export function getContainerStatus<T>(containerId: string, server?: string) {
  return post<T>({
    url: '/docker/container/getContainerStatus',
    data: { id: containerId, server },
  })
}

export function getContainersStats<T>(containerIds: string[], servers?: { [key: string]: string }) {
  return post<T>({
    url: '/docker/container/getContainersStats',
    data: { ids: containerIds, servers },
  })
}
export function getContainerIDByName(name: string, server?: string) {
  return post<Docker.Container.Info>({
    url: '/docker/container/getContainerIDByName',
    data: { name, server },
  })
}
