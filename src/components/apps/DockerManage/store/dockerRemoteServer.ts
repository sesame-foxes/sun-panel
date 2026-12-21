import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getRemoteServerList } from '@/api/docker/remoteServer'

// 本机Docker服务器名称（与后端约定一致）
export const DOCKER_LOCAL_SERVER_NAME = 'local'

// 远程Docker服务器管理（列表、折叠状态）
export const useDockerRemoteServerStore = defineStore('docker-remote-server', () => {
  const remoteServerList = ref<Docker.RemoteServer.Info[]>([])
  const remoteServerListShow = ref(false)
  const loaded = ref(false)

  // 加载远程服务器列表（成功后覆盖）
  async function refreshRemoteServerList() {
    try {
      const res = await getRemoteServerList<Docker.RemoteServer.Info[]>()
      remoteServerList.value = res.data || []
      loaded.value = true
    }
    catch (e) {
      // 获取失败保持现有列表，不强制覆盖
      loaded.value = true
    }
  }

  // 本地更新（保存成功后调用）
  function setRemoteServerList(list: Docker.RemoteServer.Info[]) {
    remoteServerList.value = list
  }

  return {
    remoteServerList,
    remoteServerListShow,
    loaded,
    refreshRemoteServerList,
    setRemoteServerList,
  }
})
