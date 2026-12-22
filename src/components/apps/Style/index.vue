<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { UploadFileInfo } from 'naive-ui'
import {
  NButton, NCard, NColorPicker, NFlex, NGrid,
  NGridItem, NIcon, NInput, NInputGroup,
  NInputNumber, NPopconfirm,
  NSelect, NSlider, NSwitch, NTag, NUpload,
  NUploadDragger,
  useDialog, useMessage,
} from 'naive-ui'
import { useAuthStore, usePanelState } from '@/store'
import { defaultStatePanelConfig } from '@/store/modules/panel/helper'
import { set as setUserConfig } from '@/api/panel/userConfig'
// import { PanelPanelConfigStyleEnum } from '@/enums/panel'
import { t } from '@/locales'
import { apiRespErrMsg } from '@/utils/cmn/apiMessage'
import { FileType, PanelPanelConfigStyleEnum } from '@/enums'
import { STip, SvgIcon } from '@/components/common'
import { verifyUrlHttp } from '@/views/home/components/EditItem/itemCards/common'
import { getCacheTTLMinutes, getProbeUrls, setCacheTTLMinutes } from '@/utils/networkProbe'

const authStore = useAuthStore()
const panelState = usePanelState()
const ms = useMessage()
const dialog = useDialog()
const showWallpaperInput = ref(false)

const isSaveing = ref(false)

const iconTypeOptions = [
  {
    label: t('apps.baseSettings.detailIcon'),
    value: PanelPanelConfigStyleEnum.info,
  },
  {
    label: t('apps.baseSettings.smallIcon'),
    value: PanelPanelConfigStyleEnum.icon,
  },
]

const maxWidthUnitOption = [
  {
    label: 'px',
    value: 'px',
  },
  {
    label: '%',
    value: '%',
  },
]

watch(panelState.panelConfig, () => {
  if (!isSaveing.value) {
    isSaveing.value = true

    setTimeout(() => {
      panelState.recordState()// 本地记录
      isSaveing.value = false
      uploadCloud()
    }, 1000)
  }
})

function handleUploadBackgroundFinish({
  file,
  event,
}: {
  file: UploadFileInfo
  event?: ProgressEvent
}) {
  const res = JSON.parse((event?.target as XMLHttpRequest).response)
  if (res.code === 0)
    panelState.panelConfig.backgroundImageSrc = res.data.imageUrl

  else
    apiRespErrMsg(res)

  return file
}

function uploadCloud() {
  setUserConfig({ panel: panelState.panelConfig }).then((res) => {
    ms.success(t('apps.baseSettings.configSaved'))
  }).catch((error) => {
    ms.error(t('apps.baseSettings.configFailed', { message: error.msg }))
  })
}

function handleResetSearchBox() {
  panelState.panelConfig.searchBoxShow = defaultStatePanelConfig().searchBoxShow
  panelState.panelConfig.searchBoxSearchIcon = defaultStatePanelConfig().searchBoxSearchIcon
  panelState.panelConfig.searchBoxBackground = defaultStatePanelConfig().searchBoxBackground
  panelState.panelConfig.searchBoxBorderColor = defaultStatePanelConfig().searchBoxBorderColor
  panelState.panelConfig.searchBoxTextColor = defaultStatePanelConfig().searchBoxTextColor
}

function resetPanelConfig() {
  dialog.warning({
    title: t('common.warning'),
    content: t('apps.baseSettings.resetAllStyleWarnText'),
    positiveText: t('common.confirm'),
    negativeText: t('common.cancel'),
    onPositiveClick: () => {
      panelState.resetPanelConfig()
      uploadCloud()
    },
  })
}

function handleNetModeChangeAutoMaxPingMsChange(value: number) {
  if (value === null || value < 1) {
    panelState.panelConfig.netModeChangeAutoMaxPingMs = 1
  }
}

// 缓存时间（分钟）存储在 localStorage，仅当前设备浏览器有效
const netCacheTTLMinutes = ref<number>(getCacheTTLMinutes())

function handleNetCacheTTLChange(value: number | null) {
  const minutes = (value === null || Number.isNaN(value) || value < 0) ? 0 : value
  netCacheTTLMinutes.value = minutes
  setCacheTTLMinutes(minutes)
}

// 初始化时兼容迁移旧版单地址配置 netProbeUrl
getProbeUrls()

const newProbeUrl = ref('')
const probeUrlListShow = ref(false)
const probeUrls = computed(() => (panelState.panelConfig.netProbeUrls || [])
  .map(url => (url || '').trim())
  .filter(Boolean))

// 添加探测地址（格式只提示不阻拦，允许重复以外任意输入）
function handleAddProbeUrl() {
  const url = newProbeUrl.value.trim()
  if (!url)
    return
  if (probeUrls.value.includes(url)) {
    ms.warning(t('apps.baseSettings.netProbeUrlExists'))
    return
  }
  if (!Array.isArray(panelState.panelConfig.netProbeUrls))
    panelState.panelConfig.netProbeUrls = []
  panelState.panelConfig.netProbeUrls.push(url)
  newProbeUrl.value = ''
  probeUrlListShow.value = true
}

// 删除探测地址（允许删空）
function handleDeleteProbeUrl(index: number) {
  const urls = panelState.panelConfig.netProbeUrls
  if (!Array.isArray(urls))
    return
  urls.splice(index, 1)
  if (urls.length === 0)
    probeUrlListShow.value = false
}

// 高级探测开启但探测地址为空时，提示必填
function isProbeUrlInvalid(): boolean {
  return !!panelState.panelConfig.netAdvancedProbe && probeUrls.value.length === 0
}
</script>

<template>
  <div class="bg-slate-200 dark:bg-zinc-900 rounded-[10px] p-[8px] overflow-auto">
    <NCard style="border-radius:10px" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          LOGO
        </div>
      </template>

      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('common.show') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.logoShow" size="small" />
      </div>

      <div class="items-center mt-[5px]">
        <div>
          {{ $t('apps.baseSettings.textContent') }}
        </div>
        <div class="flex items-center mt-[5px]">
          <NInput v-model:value="panelState.panelConfig.logoText" :disabled="!panelState.panelConfig.logoShow" type="text" show-count :maxlength="20" placeholder="请输入文字" />
        </div>
      </div>
    </NCard>

    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          {{ $t('apps.baseSettings.clock') }}
        </div>
      </template>

      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('common.show') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.clockShow" size="small" />
      </div>

      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.clockSecondShow') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.clockShowSecond" size="small" :disabled="!panelState.panelConfig.clockShow" />
      </div>
    </NCard>

    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold flex">
          <span>
            {{ $t('apps.baseSettings.searchBar') }}
          </span>

          <span class="ml-auto">
            <NPopconfirm
              @positive-click="handleResetSearchBox"
            >
              <template #trigger>
                <NButton size="tiny" quaternary type="warning">{{ t('common.reset') }}</NButton>
              </template>
              {{ $t('apps.baseSettings.resetWarnText') }}
            </NPopconfirm>
          </span>
        </div>
      </template>
      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('common.show') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.searchBoxShow" size="small" />
      </div>
      <template v-if="panelState.panelConfig.searchBoxShow">
        <div class="flex items-center mt-[5px]">
          <span class="mr-[10px]">{{ $t('apps.baseSettings.searchBarSearchItem') }}</span>
          <NSwitch v-model:value="panelState.panelConfig.searchBoxSearchIcon" size="small" />
        </div>

        <NFlex class="mt-[5px]" align="center">
          <div>
            {{ $t('common.backgroundColor') }}
          </div>
          <div class="flex items-center mt-[5px] w-[100px]">
            <NColorPicker
              v-model:value="panelState.panelConfig.searchBoxBackground"
              size="small"
              :modes="['hex']"
              :swatches="[
                '#00000000',
                '#000000',
                '#ffffff',
                '#18A058',
                '#2080F0',
                '#F0A020',
              ]"
            />
          </div>
        </NFlex>

        <NFlex class="mt-[5px]" align="center">
          <div>
            {{ $t('common.textColor') }}
          </div>
          <div class="flex items-center mt-[5px] w-[100px]">
            <NColorPicker
              v-model:value="panelState.panelConfig.searchBoxTextColor"
              size="small"
              :modes="['hex']"
              :swatches="[
                '#00000000',
                '#000000',
                '#ffffff',
                '#18A058',
                '#2080F0',
                '#F0A020',
              ]"
            />
          </div>
        </NFlex>

        <NFlex class="mt-[5px]" align="center">
          <div>
            {{ $t('apps.baseSettings.searchBarBorderColor') }}
          </div>
          <div class="flex items-center mt-[5px] w-[100px]">
            <NColorPicker
              v-model:value="panelState.panelConfig.searchBoxBorderColor"
              size="small"
              :modes="['hex']"
              :swatches="[
                '#00000000',
                '#000000',
                '#ffffff',
                '#18A058',
                '#2080F0',
                '#F0A020',
              ]"
            />
          </div>
        </NFlex>

        <!-- <NFlex class="mt-[5px]" align="center">
          <div>
            {{ $t('apps.baseSettings.searchBarPlaceholderColor') }}
          </div>
          <div class="flex items-center mt-[5px] w-[100px]">
            <NColorPicker
              v-model:value="panelState.panelConfig.searchBoxPlaceholderColor"
              :show-alpha="false"
              size="small"
              :modes="['hex']"
              :swatches="[
                '#000000',
                '#ffffff',
                '#18A058',
                '#2080F0',
                '#F0A020',
              ]"
            />
          </div>
        </NFlex> -->
      </template>
    </NCard>

    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          {{ $t('apps.baseSettings.systemMonitorStatus') }}
        </div>
      </template>

      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('common.show') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.systemMonitorShow" size="small" />
      </div>
      <div v-if="panelState.panelConfig.systemMonitorShow" class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.showTitle') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.systemMonitorShowTitle" size="small" />
      </div>
      <div v-if="panelState.panelConfig.systemMonitorShow" class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.publicVisitModeShow') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.systemMonitorPublicVisitModeShow" size="small" />
      </div>

      <div class="flex items-center mt-[5px]">
        <div>
          {{ t('apps.itemGroupManage.cardStyle') }}
        </div>
        <div class="w-[200px] ml-[5px]">
          <NSelect v-model:value="panelState.panelConfig.iconStyle" size="small" :options="iconTypeOptions" />
        </div>
      </div>
    </NCard>

    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          {{ $t('apps.baseSettings.netModeChangeButtonShow') }}
        </div>
      </template>

      <!-- <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('common.auto') }}</span>
        <STip :content="t('apps.baseSettings.autoNetModeLinkOnOpen')" class="mr-2" />
        <NSwitch v-model:value="panelState.panelConfig.netModeChangeAuto" />
      </div> -->

      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.netModeChangeAuto') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.netModeChangeAuto" />

        <span class="ml-2">
          <STip>
            <div class=" max-w-[500px]">
              <NTag type="warning" size="small">BETA</NTag>
              {{ t('apps.baseSettings.netModeChangeAutoTip') }}
            </div>
          </STip>
        </span>
      </div>

      <div v-if="panelState.panelConfig.netModeChangeAuto" class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ `${$t('apps.baseSettings.netModeChangeAutoMaxPingMs')} (ms)` }}</span>
        <NInputNumber
          v-model:value="panelState.panelConfig.netModeChangeAutoMaxPingMs"
          :step="5" size="small"
          :max="2000" :min="1"
          :style="{ width: '100px' }" placeholder="150"
          @update:value="handleNetModeChangeAutoMaxPingMsChange"
        />
      </div>

      <!-- 高级探测开关 -->
      <div v-if="panelState.panelConfig.netModeChangeAuto" class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.netAdvancedProbe') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.netAdvancedProbe" />

        <span class="ml-2">
          <STip>
            <div class="max-w-[500px]">
              {{ t('apps.baseSettings.netAdvancedProbeTip') }}
            </div>
          </STip>
        </span>
      </div>

      <!-- 内网探测地址（高级探测开启时显示，可添加多个） -->
      <div v-if="panelState.panelConfig.netModeChangeAuto && panelState.panelConfig.netAdvancedProbe" class="mt-[5px]">
        <div class="flex items-center">
          <span class="mr-[10px]">{{ $t('apps.baseSettings.netProbeUrl') }}</span>
          <NInput
            v-model:value="newProbeUrl"
            size="small"
            :style="{ width: '220px' }"
            placeholder="http://192.168.x.x:port"
            :status="isProbeUrlInvalid() ? 'error' : undefined"
            @keyup.enter="handleAddProbeUrl"
          />
          <NButton size="small" type="primary" class="ml-2" @click="handleAddProbeUrl">
            <template #icon>
              <NIcon>
                <SvgIcon icon="mingcute--add-fill" />
              </NIcon>
            </template>
          </NButton>
          <span v-if="isProbeUrlInvalid()" class="ml-2 text-[12px]" style="color: var(--status-danger)">
            {{ t('apps.baseSettings.netProbeUrlRequired') }}
          </span>
          <span class="ml-2">
            <STip>
              <div class="max-w-[400px]">
                {{ t('apps.baseSettings.netProbeUrlTip') }}
              </div>
            </STip>
          </span>
        </div>
        <div v-if="!verifyUrlHttp(newProbeUrl || '')" class="text-xs text-orange-400">
          {{ t('iconItem.urlNoHttpStartWarn') }}
        </div>

        <!-- 已添加的探测地址（默认收起） -->
        <template v-if="probeUrls.length > 0">
          <div
            class="mt-1 flex items-center text-xs text-slate-500 cursor-pointer select-none"
            @click="probeUrlListShow = !probeUrlListShow"
          >
            <span class="mr-1 inline-block transition-transform" :class="probeUrlListShow ? 'rotate-90' : ''">▸</span>
            {{ t('apps.baseSettings.netProbeUrlCount', { count: probeUrls.length }) }}
          </div>
          <div
            v-if="probeUrlListShow"
            class="mt-1 rounded-lg border border-slate-300 dark:border-zinc-700 bg-slate-50 dark:bg-zinc-800/50 overflow-hidden"
          >
            <div
              v-for="(url, index) in probeUrls" :key="index"
              class="flex items-center px-2 py-1 text-xs border-b border-slate-200 dark:border-zinc-700 last:border-b-0"
            >
              <span class="break-all">{{ url }}</span>
              <div
                class="ml-auto cursor-pointer text-slate-400 hover:text-red-500 transition-colors"
                :title="t('common.delete')" @click.stop="handleDeleteProbeUrl(index)"
              >
                <SvgIcon icon="mingcute--close-line" style="width: 14px;height: 14px;" />
              </div>
            </div>
          </div>
        </template>
      </div>

      <!-- 缓存时间（分钟，存 localStorage） -->
      <div v-if="panelState.panelConfig.netModeChangeAuto && panelState.panelConfig.netAdvancedProbe" class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ `${$t('apps.baseSettings.netCacheTTL')} (min)` }}</span>
        <NInputNumber
          :value="netCacheTTLMinutes"
          :step="1" size="small"
          :max="100000" :min="0"
          :style="{ width: '100px' }" placeholder="10"
          @update:value="handleNetCacheTTLChange"
        />
        <span class="ml-2">
          <STip>
            <div class="max-w-[400px]">
              {{ t('apps.baseSettings.netCacheTTLTip') }}
            </div>
          </STip>
        </span>
      </div>

      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('common.show') }}</span>
        <NSwitch v-model:value="panelState.panelConfig.netModeChangeButtonShow" size="small" />
      </div>
    </NCard>

    <!-- 1.5.0取消此设置 -->
    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <div class="text-slate-500 mb-[5px] font-bold">
        <NFlex align="center">
          {{ $t('common.icon') }}

          <STip :content="t('apps.baseSettings.iconMigrateDescribe')" class="text-cyan-600 text-xl" />
        </NFlex>
      </div>
    </NCard>
    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          {{ $t('apps.baseSettings.wallpaper') }}
        </div>
      </template>

      <NUpload
        action="/api/file/uploadImg"
        :show-file-list="false"
        name="imgfile"
        :headers="{
          token: authStore.token as string,
        }"
        :data="{ type: FileType.Wallpaper }"
        :directory-dnd="true"
        @finish="handleUploadBackgroundFinish"
      >
        <NUploadDragger style="width: 100%;">
          <div
            class="h-[200px] w-full border bg-slate-100 flex justify-center items-center cursor-pointer rounded-[10px]"
            :style="{ background: `url(${panelState.panelConfig.backgroundImageSrc}) no-repeat`, backgroundSize: 'cover' }"
          >
            <div class="text-shadow text-white">
              {{ $t('apps.baseSettings.uploadOrDragText') }}
            </div>
          </div>
        </NUploadDragger>
      </NUpload>

      <div class="flex items-center mt-[5px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.editImageURL') }}</span>
        <NSwitch v-model:value="showWallpaperInput" size="small" />
      </div>
      <div v-if="showWallpaperInput" class="mt-1">
        <NInput v-model:value="panelState.panelConfig.backgroundImageSrc" type="text" size="small" clearable />
      </div>

      <div class="flex items-center mt-[10px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.vague') }}</span>
        <NSlider v-model:value="panelState.panelConfig.backgroundBlur" class="max-w-[200px]" :step="2" :max="20" />
      </div>

      <div class="flex items-center mt-[10px]">
        <span class="mr-[10px]">{{ $t('apps.baseSettings.mask') }}</span>
        <NSlider v-model:value="panelState.panelConfig.backgroundMaskNumber" class="max-w-[200px]" :step="0.1" :max="1" />
      </div>
    </NCard>

    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          {{ $t('apps.baseSettings.contentArea') }}
        </div>
      </template>

      <NGrid cols="2">
        <NGridItem span="12 400:12">
          <div class="flex items-center mt-[10px]">
            <span class="mr-[10px]">{{ $t('apps.baseSettings.maxWidth') }}</span>
            <div class="flex">
              <NInputGroup>
                <NInputNumber v-model:value="panelState.panelConfig.maxWidth" size="small" :maxlength="10" :style="{ width: '100px' }" placeholder="1200" />
                <NSelect v-model:value="panelState.panelConfig.maxWidthUnit" :style="{ width: '80px' }" :options="maxWidthUnitOption" size="small" />
              </NInputGroup>
            </div>
          </div>
        </NGridItem>
        <NGridItem span="12 400:12">
          <div class="flex items-center mt-[10px]">
            <span class="mr-[10px]">{{ $t('apps.baseSettings.leftRightMargin') }}</span>
            <NSlider v-model:value="panelState.panelConfig.marginX" class="max-w-[200px]" :step="1" :max="100" />
          </div>
        </NGridItem>
        <NGridItem span="12 400:12">
          <div class="flex items-center mt-[10px]">
            <span class="mr-[10px]">{{ $t('apps.baseSettings.topMargin') }} (%)</span>
            <NSlider v-model:value="panelState.panelConfig.marginTop" class="max-w-[200px]" :step="1" :max="50" />
          </div>
        </NGridItem>
        <NGridItem span="12 400:6">
          <div class="flex items-center mt-[10px]">
            <span class="mr-[10px]">{{ $t('apps.baseSettings.bottomMargin') }} (%)</span>
            <NSlider v-model:value="panelState.panelConfig.marginBottom" class="max-w-[200px]" :step="1" :max="50" />
          </div>
        </NGridItem>
      </NGrid>
    </NCard>

    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold flex items-center">
          <span>
            {{ $t('apps.baseSettings.customFooter') }}
          </span>
          <span class="mx-2">
            <STip class="text-base text-orange-500">
              <div style="max-width: 400px">
                {{ t('apps.baseSettings.customFooterAlert') }}
              </div>
            </STip>
          </span>
        </div>
      </template>

      <NInput
        v-model:value="panelState.panelConfig.footerHtml"
        type="textarea"
        clearable
      />
    </NCard>

    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <NButton size="small" quaternary type="error" @click="resetPanelConfig">
        {{ $t('common.reset') }}
      </NButton>

      <NButton size="small" quaternary type="success" class="ml-[10px]" @click="uploadCloud">
        {{ $t('common.save') }}
      </NButton>
    </NCard>
  </div>
</template>

<style scoped>
.text-shadow{
  text-shadow: 0px 0px 5px gray;
}
</style>
