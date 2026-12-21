import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getContainersStats as getContainersStatsApi, getList } from '@/api/docker/container'
import { DockerContainerInfoState } from '@/enums/docker'
import { t } from '@/locales'

export const useDockerStore = defineStore('docker-store', () => {
  const containerList = ref<Docker.Container.Info[]>([])
  const actionMenuBar = ref('container')
  const isLoading = ref(false)

  const containerRuningIds = ref<string[]>([])
  const containerRuningStats = ref<{ [key: string]: Docker.Container.Stats }>({})

  // const ms = useMessage()
  const refreshContainerListErrorMsg = ref('')

  // 本机容器id集合（用于区分本机与远程容器）
  const localContainerIds = ref<Set<string>>(new Set())
  // 容器id -> 服务器名称
  const containerServerMap = ref<{ [key: string]: string }>({})

  async function refreshContainerList() {
    containerRuningIds.value = []
    await getList<Common.ListResponse<Docker.Container.Info[]>>().then((res) => {
      containerList.value = res.data.list
      const runningIds: string[] = []
      const localIds: Set<string> = new Set()
      const serverMap: { [key: string]: string } = {}
      for (let i = 0; i < res.data.list.length; i++) {
        const element = res.data.list[i]
        containerRuningStats.value[element.id] = {
        } as Docker.Container.Stats
        if (element.state === DockerContainerInfoState.running)
          runningIds.push(element.id)
        // 本机容器（无server字段或server为local）
        const server = element.server || 'local'
        serverMap[element.id] = server
        if (server === 'local')
          localIds.add(element.id)
      }
      containerRuningIds.value = runningIds
      localContainerIds.value = localIds
      containerServerMap.value = serverMap
      refreshContainerListErrorMsg.value = ''
      refreshContainerListStats()
    }).catch((res) => {
      refreshContainerListErrorMsg.value = `${t('apps.dockerManage.dockerError')}: ${res.msg}`
      // if (res.code === -1) {
      //   ms.error(`${t('apps.dockerManage.dockerError')}: ${res.msg}`, {
      //     closable: true,
      //     duration: 10000,
      //     keepAliveOnHover: true,
      //   })
      // }
    })
  }

  // 判断容器是否为本机容器
  function isLocalContainer(id: string): boolean {
    return localContainerIds.value.has(id)
  }

  // 获取容器的显示名称：本机容器显示 local:容器名称，远程容器显示 服务器名称:容器名称
  function getContainerDisplayName(info: Docker.Container.Info): string {
    const server = info.server || 'local'
    return `${server}:${info.name}`
  }

  async function refreshContainerListStats() {
    await getContainersStatsApi<{ [key: string]: Docker.Container.Stats }>(containerRuningIds.value, containerServerMap.value).then((res) => {
      containerRuningStats.value = res.data
    }).catch((res) => {
      // if (res.code === -1) {
      //   ms.error(`${t('apps.dockerManage.dockerError')}: ${res.msg}`, {
      //     closable: true,
      //     duration: 10000,
      //     keepAliveOnHover: true,
      //   })
      // }
    })
  }

  return {
    actionMenuBar,
    refreshContainerList,
    containerRuningStats,
    refreshContainerListStats,
    containerList,
    isLoading,
    refreshContainerListErrorMsg,
    isLocalContainer,
    getContainerDisplayName,
  }
})
