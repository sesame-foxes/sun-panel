<script setup lang="ts">
import { NAlert, NButton, NButtonGroup, NCard, NCheckbox, NEllipsis, NImage, NImageGroup, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { deletes, getList } from '@/api/system/file'
import { set as savePanelConfig } from '@/api/panel/userConfig'
import { RoundCardModal, SvgIcon } from '@/components/common'
import { copyToClipboard, timeFormat } from '@/utils/cmn'
import { t } from '@/locales'
import { usePanelState } from '@/store'

interface InfoModalState {
  title: string
  show: boolean
  fileInfo: File.Info | null
}
const imageList = ref<File.Info[]>([])
const ms = useMessage()
const dialog = useDialog()
const panelStore = usePanelState()
const loading = ref(false)
const infoModalState = ref<InfoModalState>({
  show: false,
  title: '',
  fileInfo: null,
})

// 批量选择状态
const selectedIds = ref<Set<number>>(new Set())
const isBatchMode = computed(() => selectedIds.value.size > 0)
const selectedCount = computed(() => selectedIds.value.size)

async function getFileList() {
  loading.value = true
  const { data } = await getList<Common.ListResponse<File.Info[]>>().finally(() => {
    loading.value = false
  })
  imageList.value = data.list
  // 刷新后清理已不存在文件的选中状态
  const validIds = new Set(data.list.map(f => f.id))
  selectedIds.value = new Set([...selectedIds.value].filter(id => validIds.has(id)))
}

async function copyImageUrl(text: string) {
  const res = await copyToClipboard(text)
  if (res) {
    ms.success(t('apps.uploadsFileManager.copySuccess'))
    if (window.location.protocol !== 'https:') {
      ms.warning(t('common.noHttpsWarning'))
    }
  }
  else
    ms.error(t('apps.uploadsFileManager.copyFailed'))
}

function handleDelete(id: number) {
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.uploadsFileManager.deleteWarningText'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      deletesImges([id])
    },
  })
}

async function deletesImges(ids: number[]) {
  try {
    const { code, msg } = await deletes(ids)
    if (code === 0) {
      getFileList()
      ms.success(t('common.success'))
    }
    else {
      ms.error(`${t('common.failed')}:${msg}`)
    }
  }
  catch (error) {
    ms.error(t('common.failed'))
  }
}

function handleInfoClick(fileInfo: File.Info) {
  infoModalState.value.fileInfo = fileInfo
  infoModalState.value.show = true
}

function handleSetWallpaper(imgSrc: string) {
  panelStore.panelConfig.backgroundImageSrc = imgSrc
  savePanelConfig({ panel: panelStore.panelConfig }).catch((error) => {
    ms.error(`${t('common.failed')}:${error.msg}`)
  })
}

// 切换单张图片选中状态
function toggleSelect(id: number, checked: boolean) {
  const newSet = new Set(selectedIds.value)
  if (checked) {
    newSet.add(id)
  }
  else {
    newSet.delete(id)
  }
  selectedIds.value = newSet
}

// 全选
function handleSelectAll() {
  selectedIds.value = new Set(imageList.value.map(f => f.id as number))
}

// 反选
function handleInvertSelect() {
  const newSet = new Set<number>()
  for (const file of imageList.value) {
    const id = file.id as number
    if (!selectedIds.value.has(id)) {
      newSet.add(id)
    }
  }
  selectedIds.value = newSet
}

// 取消选择
function handleClearSelect() {
  selectedIds.value = new Set()
}

// 批量删除
function handleBatchDelete() {
  if (selectedCount.value === 0)
    return
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.uploadsFileManager.batchDeleteWarningText', { count: selectedCount.value }),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      const ids = [...selectedIds.value]
      selectedIds.value = new Set()
      deletesImges(ids)
    },
  })
}

onMounted(() => {
  getFileList()
})
</script>

<template>
  <div class="h-full overflow-auto p-2">
    <NCard style="border-radius:10px" size="small">
      <NAlert type="info" :bordered="false">
        {{ $t('apps.uploadsFileManager.alertText') }}
      </NAlert>

      <!-- 批量操作栏 -->
      <div v-if="isBatchMode" class="flex items-center gap-2 mt-3 mb-2 flex-wrap">
        <NButton size="small" tertiary @click="handleSelectAll">
          {{ $t('apps.uploadsFileManager.selectAll') }}
        </NButton>
        <NButton size="small" tertiary @click="handleInvertSelect">
          {{ $t('apps.uploadsFileManager.invertSelect') }}
        </NButton>
        <NButton size="small" tertiary @click="handleClearSelect">
          {{ $t('apps.uploadsFileManager.clearSelect') }}
        </NButton>
        <span class="text-sm mx-2">
          {{ $t('apps.uploadsFileManager.batchDelete') }} ({{ selectedCount }})
        </span>
        <NButton size="small" type="error" @click="handleBatchDelete">
          <template #icon>
            <SvgIcon icon="material-symbols-delete" />
          </template>
        </NButton>
      </div>

      <div v-if="loading" class="w-20 h-[100px] mt-10">
        <NSpin description="loading" />
      </div>

      <div class="flex justify-center mt-2">
        <div v-if="imageList.length === 0 && !loading" class="flex">
          {{ $t('apps.uploadsFileManager.nothingText') }}
        </div>
        <NImageGroup v-else>
          <div class="img-group">
            <NCard
              v-for=" item, index in imageList" :key="index"
              size="small" style="border-radius: 5px;" :bordered="true" hoverable
              :class="{ 'selected-card': selectedIds.has(item.id as number) }"
            >
              <template #cover>
                <div class="img-card transparent-grid dark:brightness-75 relative">
                  <NImage lazy style="object-fit: contain;height: 100%;" :src="item.src" />
                  <!-- 左上角勾选框 -->
                  <div class="absolute top-1 left-1 z-10 bg-white/80 rounded px-0.5" @pointerdown.stop @click.stop>
                    <NCheckbox
                      :checked="selectedIds.has(item.id as number)"
                      @update:checked="(v: boolean) => toggleSelect(item.id as number, v)"
                    />
                  </div>
                </div>
              </template>
              <template #footer>
                <span class="text-xs">
                  <NEllipsis>
                    {{ item.fileName }}
                  </NEllipsis>
                </span>
                <div class="flex justify-center mt-[10px]">
                  <NButtonGroup>
                    <NButton size="tiny" tertiary style="cursor: pointer;" :title="$t('apps.uploadsFileManager.copyLink')" @click="copyImageUrl(item.src)">
                      <template #icon>
                        <SvgIcon icon="ion-copy" />
                      </template>
                    </NButton>
                    <NButton size="tiny" tertiary style="cursor: pointer;" :title="timeFormat(item.createTime)" @click="handleInfoClick(item)">
                      <template #icon>
                        <SvgIcon icon="mdi-information-box-outline" />
                      </template>
                    </NButton>
                    <NButton size="tiny" tertiary style="cursor: pointer;" :title="$t('apps.uploadsFileManager.setWallpaper')" @click="handleSetWallpaper(item.src)">
                      <template #icon>
                        <SvgIcon icon="lucide:wallpaper" />
                      </template>
                    </NButton>
                    <NButton size="tiny" tertiary type="error" style="cursor: pointer;" :title="$t('common.delete')" @click="handleDelete(item.id as number)">
                      <template #icon>
                        <SvgIcon icon="material-symbols-delete" />
                      </template>
                    </NButton>
                  </NButtonGroup>
                </div>
              </template>
            </NCard>
          </div>
        </NImageGroup>
      </div>
    </NCard>

    <RoundCardModal v-model:show="infoModalState.show" style="max-width: 300px;" size="small" :title="$t('apps.uploadsFileManager.infoTitle')">
      <div>
        <div>
          <div class="mb-2">
            <span class="text-slate-500">
              {{ $t('apps.uploadsFileManager.fileName') }}
            </span>
            <div class="text-xs">
              {{ infoModalState.fileInfo?.fileName }}
            </div>
          </div>
          <div class="mb-2">
            <span class="text-slate-500">
              {{ $t('apps.uploadsFileManager.path') }}
            </span>
            <div class="text-xs">
              {{ infoModalState.fileInfo?.src }}
            </div>
          </div>
          <div class="mb-2">
            <span class="text-slate-500">
              {{ $t('apps.uploadsFileManager.uploadTime') }}
            </span>
            <div class="text-xs">
              {{ timeFormat(infoModalState.fileInfo?.createTime) }}
            </div>
          </div>
        </div>
      </div>
    </RoundCardModal>
  </div>
</template>

<style scoped>
.img-card {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 80px;
}

.img-group {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  gap: 18px;
}

/* 确保勾选框区域不拦截 NImage 的点击事件 */
.img-card > div[class*="absolute"] {
  pointer-events: auto;
}

.selected-card {
  outline: 2px solid var(--n-color-primary, #646cff);
  outline-offset: -2px;
}
</style>
