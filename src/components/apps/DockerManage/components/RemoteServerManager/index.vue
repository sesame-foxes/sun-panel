<script setup lang="ts">
import { NButton, NIcon, NInput, NSpace, useMessage } from 'naive-ui'
import { ref } from 'vue'
import { useDockerRemoteServerStore } from '../../store/dockerRemoteServer'
import { t } from '@/locales'
import { SvgIcon } from '@/components/common'
import { saveRemoteServerList } from '@/api/docker/remoteServer'

const emit = defineEmits<{
  (e: 'changed'): void
}>()

const ms = useMessage()
const remoteServerStore = useDockerRemoteServerStore()

const serverName = ref('')
const serverAddr = ref('')
const saving = ref(false)

// 添加远程服务器
async function handleAddServer() {
  const name = serverName.value.trim()
  const addr = serverAddr.value.trim()

  if (name === '' || addr === '') {
    ms.warning(t('apps.dockerManage.remoteServerInputRequired'))
    return
  }

  // 名称不能重复
  const exists = remoteServerStore.remoteServerList.some(item => item.name === name)
  if (exists) {
    ms.warning(t('apps.dockerManage.remoteServerNameExists'))
    return
  }

  saving.value = true
  try {
    const list = [...remoteServerStore.remoteServerList, { name, addr }]
    await saveRemoteServerList<Docker.RemoteServer.Info[]>(list)
    remoteServerStore.setRemoteServerList(list)
    serverName.value = ''
    serverAddr.value = ''
    ms.success(t('apps.dockerManage.remoteServerAddSuccess'))
    emit('changed')
  }
  catch (err) {
    ms.error(`${t('common.failed')}: ${errMsg(err)}`)
  }
  finally {
    saving.value = false
  }
}

// 删除远程服务器
async function handleDeleteServer(index: number) {
  const list = [...remoteServerStore.remoteServerList]
  list.splice(index, 1)

  saving.value = true
  try {
    await saveRemoteServerList<Docker.RemoteServer.Info[]>(list)
    remoteServerStore.setRemoteServerList(list)
    if (remoteServerStore.remoteServerList.length === 0)
      remoteServerStore.remoteServerListShow = false
    ms.success(t('apps.dockerManage.remoteServerDeleteSuccess'))
    emit('changed')
  }
  catch (err) {
    ms.error(`${t('common.failed')}: ${errMsg(err)}`)
  }
  finally {
    saving.value = false
  }
}

// 提取错误信息
function errMsg(err: unknown): string {
  if (err instanceof Error)
    return err.message
  if (typeof err === 'object' && err !== null && 'msg' in err)
    return (err as { msg: string }).msg
  return String(err)
}

// 切换折叠
function handleToggleShow() {
  remoteServerStore.remoteServerListShow = !remoteServerStore.remoteServerListShow
}
</script>

<template>
  <div class="mb-2">
    <!-- 添加远程服务器输入行 -->
    <NSpace class="items-center" :size="8">
      <NInput
        v-model:value="serverName" class="!w-[160px]" size="small" clearable
        :placeholder="t('apps.dockerManage.remoteServerNamePlaceholder')"
      />
      <NInput
        v-model:value="serverAddr" class="!w-[260px]" size="small" clearable
        :placeholder="t('apps.dockerManage.remoteServerAddrPlaceholder')"
        @keyup.enter="handleAddServer"
      />
      <NButton size="small" type="primary" :loading="saving" @click="handleAddServer">
        <template #icon>
          <NIcon>
            <SvgIcon icon="mingcute--add-fill" />
          </NIcon>
        </template>
        {{ t('common.add') }}
      </NButton>
    </NSpace>

    <!-- 远程服务器数量（点击展开/收起） -->
    <div
      v-if="remoteServerStore.remoteServerList.length > 0" class="mt-1 flex items-center text-xs text-slate-500 cursor-pointer select-none"
      @click="handleToggleShow"
    >
      <span class="mr-1 inline-block transition-transform" :class="remoteServerStore.remoteServerListShow ? 'rotate-90' : ''">▸</span>
      {{ t('apps.dockerManage.remoteServerCount', { count: remoteServerStore.remoteServerList.length }) }}
    </div>

    <!-- 展开的远程服务器列表 -->
    <div
      v-if="remoteServerStore.remoteServerList.length > 0 && remoteServerStore.remoteServerListShow"
      class="mt-1 rounded-lg border border-slate-300 dark:border-zinc-700 bg-slate-50 dark:bg-zinc-800/50 overflow-hidden"
    >
      <div
        v-for="(server, index) in remoteServerStore.remoteServerList" :key="index"
        class="flex items-center px-2 py-1 text-xs border-b border-slate-200 dark:border-zinc-700 last:border-b-0"
      >
        <span class="font-medium">{{ server.name }}</span>
        <span class="ml-2 text-slate-400">{{ server.addr }}</span>
        <div
          class="ml-auto cursor-pointer text-slate-400 hover:text-red-500 transition-colors"
          :title="t('common.delete')" @click.stop="handleDeleteServer(index)"
        >
          <SvgIcon icon="mingcute--close-line" style="width: 14px;height: 14px;" />
        </div>
      </div>
    </div>
  </div>
</template>
