<script setup lang="ts">
import {
  NCheckbox, NCheckboxGroup,
  NFlex, NFormItem, NGrid, NGridItem, NInput, NSelect, NSpace, NSwitch, useMessage,
} from 'naive-ui'

import type { FormRules } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import IconEditor from '../IconEditor.vue'
import UrlAddressInput from './components/UrlAddressInput.vue'
import { t } from '@/locales'
import { AppLoader, RoundCardModal, STip } from '@/components/common/'
import { getList as getContainerListApi } from '@/api/docker/container'
import { DockerContainerInfoState } from '@/enums/docker'
import { DOCKER_LOCAL_SERVER_NAME } from '@/components/apps/DockerManage/store/dockerRemoteServer'

const props = defineProps<{
  itemInfo: Panel.Info
  rules: FormRules
}>()

const emit = defineEmits<{

  (e: 'update:itemInfo', info?: Panel.Info): void
  (e: 'update:rules', info?: FormRules): void
}>()

// const getIconLoading = ref([false, false])
const containerListLoading = ref(false)
const ms = useMessage()
const containers = ref<Docker.Container.Info[]>([])
async function getContainerList() {
  containerListLoading.value = true
  await getContainerListApi<Common.ListResponse<Docker.Container.Info[]>>().then((res) => {
    containers.value = res.data.list
  }).catch((res) => {
    if (res.code === -1) {
      ms.error(`${t('iconItem.dockerGetContainerListFailed')}: ${res.msg}`, {
        closable: true,
        duration: 10000,
        keepAliveOnHover: true,
      })
    }
  })
  containerListLoading.value = false
}

// 容器选择选项（本机: local，远程: 服务器名称）
const containerOptions = computed(() => {
  return containers.value.map(item => ({
    label: `${item.server || DOCKER_LOCAL_SERVER_NAME}:${item.name}`,
    value: item.id,
    container: item,
  }))
})

const item = ref(props.itemInfo)
const builtinAppModalShow = ref(false)

// 打开方式
const options = [
  {
    default: true,
    label: t('iconItem.currentPageOpen'),
    value: 1,
  },
  {
    label: t('iconItem.newWindowOpen'),
    value: 2,
  },
  {
    label: t('iconItem.currentPageLayerOpen'),
    value: 3,
  },
]
const rulesExtends: FormRules = {
  expandParam: {
    containerId: {
      required: true,
      trigger: 'blur',
      type: 'string',
      message: t('form.required'),
    },
  },
}

const extendParam: Panel.ItemCardExpandParam.Docker = {
  containerId: '',
  containerName: '',
  containerServer: '',
  openPageAndStart: false,
  cardType: '',
  showBadgeStatus: [],
  showMetrics: [],
  openPageAndStartDelaySecond: 0,
}

// 按需显示的指标选项
const metricOptions: { label: string; value: DockerMetric }[] = [
  { label: t('iconItem.metricCpu'), value: 'cpu' },
  { label: t('iconItem.metricMemory'), value: 'memory' },
  { label: t('iconItem.metricNetwork'), value: 'network' },
]

const model = ref(props.itemInfo)

watch(model.value, (newVal) => {
  emit('update:itemInfo', newVal)
})

watch(
  () => props.rules,
  () => {
    const newRules = { ...props.rules, ...rulesExtends }
    // 防止重复 emit
    if (JSON.stringify(newRules) !== JSON.stringify(props.rules)) {
      emit('update:rules', newRules)
    }
  },
  { immediate: true },
)

onMounted(() => {
  getContainerList()
  // 设置默认值
  if (!props.itemInfo.expandParam) {
    model.value.expandParam = { ...extendParam }
  }
  else {
    const ep = { ...extendParam }
    // 给子字段赋值，防止无用的字段
    ep.containerId = props.itemInfo.expandParam.containerId
    ep.openPageAndStart = props.itemInfo.expandParam.openPageAndStart
    ep.cardType = props.itemInfo.expandParam.cardType
    ep.showBadgeStatus = props.itemInfo.expandParam.showBadgeStatus
    ep.showMetrics = props.itemInfo.expandParam.showMetrics
    ep.openPageAndStartDelaySecond = props.itemInfo.expandParam.openPageAndStartDelaySecond
    ep.containerName = props.itemInfo.expandParam.containerName
    ep.containerServer = props.itemInfo.expandParam.containerServer

    model.value.expandParam = ep
  }
})

function handleUpdateshowBadgeStatusValue(value: (string | number)[]) {
  model.value.expandParam.showBadgeStatus = value
  // message.info(JSON.stringify(value))
  // console.log(JSON.stringify(value))
}

function handleUpdateShowMetricsValue(value: (string | number)[]) {
  model.value.expandParam.showMetrics = value as DockerMetric[]
}

function handleChange(value: string) {
  // 找到选中的容器
  const container = containerOptions.value.find(item => item.value === value)
  if (!container)
    return

  const itemContainer = container.container
  const containerName = itemContainer.name

  if (model.value.title === '')
    model.value.title = containerName

  model.value.expandParam.containerName = containerName
  model.value.expandParam.containerServer = itemContainer.server || DOCKER_LOCAL_SERVER_NAME
}
</script>

<template>
  <div>
    <NFormItem path="icon">
      <template #label>
        <NFlex align="center">
          <span class="font-bold">
            {{ $t('iconItem.icon.iconStyle') }}
          </span>

          <STip class="cursor-pointer">
            <p>{{ t('iconItem.icon.iconSizeTip') }}</p>
            <p>{{ t('iconItem.icon.iconOnlineTip') }}</p>
          </STip>
        </NFlex>
      </template>
      <!-- <NCard size="small"> -->
      <IconEditor v-model:item-icon="model.icon" />
      <!-- </NCard> -->
    </NFormItem>

    <!-- <NDivider class="!my-2" /> -->

    <NGrid cols="2" :x-gap="10" item-responsive>
      <NGridItem span="2 500:1">
        <NFormItem
          path="expandParam.containerId"
        >
          <template #label>
            <span class="flex items-center font-bold">
              <span>
                {{ $t('iconItem.containerName') }}
              </span>
              <STip class="ml-1">
                {{ t("iconItem.containerFormTip") }}
              </STip>
            </span>
          </template>
          <NSelect
            v-model:value="model.expandParam.containerId"
            :loading="containerListLoading"
            filterable
            :options="containerOptions"
            @update:value="handleChange"
          />
        </NFormItem>
      </NGridItem>

      <NGridItem span="2 500:1">
        <NFormItem path="title">
          <template #label>
            <span class="font-bold">
              {{ $t('common.title') }}
            </span>
          </template>
          <NInput v-model:value="model.title" type="text" show-count :maxlength="20" clearable />
        </NFormItem>
      </NGridItem>
    </NGrid>

    <NFormItem>
      <template #label>
        <span class="font-bold">
          {{ t('iconItem.showBadgeStatus') }}
        </span>
      </template>

      <NCheckboxGroup :value="model.expandParam.showBadgeStatus" @update:value="handleUpdateshowBadgeStatusValue">
        <NSpace item-style="display: flex;" align="center">
          <NCheckbox :value="DockerContainerInfoState.running" :label="t('iconItem.showBadgeStatusRunning')" />
          <NCheckbox :value="DockerContainerInfoState.restarting" :label="t('iconItem.showBadgeStatusRestarting')" />
          <NCheckbox :value="DockerContainerInfoState.exited" :label="t('iconItem.showBadgeStatusExited')" />
        </NSpace>
      </NCheckboxGroup>
    </NFormItem>

    <NFormItem>
      <template #label>
        <NFlex align="center">
          <span class="font-bold">
            {{ $t('iconItem.showMetrics') }}
          </span>
          <STip :content="t('iconItem.showMetricsTip')" />
        </NFlex>
      </template>

      <NCheckboxGroup :value="model.expandParam.showMetrics" @update:value="handleUpdateShowMetricsValue">
        <NSpace item-style="display: flex;" align="center">
          <NCheckbox v-for="opt in metricOptions" :key="opt.value" :value="opt.value" :label="opt.label" />
        </NSpace>
      </NCheckboxGroup>
    </NFormItem>

    <NFormItem path="url">
      <template #label>
        <span class="font-bold">
          {{ $t('iconItem.defaultUrl') }}
        </span>
      </template>

      <div class="w-full">
        <UrlAddressInput v-model:url="model.url" v-model:icon-info="model.icon" placeholder="http(s)://" />
      </div>
    </NFormItem>

    <NFormItem path="lanUrl">
      <template #label>
        <span class="font-bold">
          {{ $t('iconItem.lanUrl') }}
        </span>
      </template>

      <div class="w-full">
        <UrlAddressInput v-model:url="model.lanUrl" v-model:icon-info="model.icon" :placeholder="$t('iconItem.lanUrlInputPlaceholder')" />
      </div>
    </NFormItem>

    <NFormItem path="remark">
      <template #label>
        <NFlex align="center">
          <span class="font-bold">
            {{ $t('iconItem.remark') }}
          </span>
          <STip :content="t('iconItem.remarkTip')" />
        </NFlex>
      </template>
      <div class="w-full">
        <NInput v-model:value="model.remark" type="textarea" :rows="2" show-count :maxlength="200" clearable :placeholder="$t('iconItem.remarkInputPlaceholder')" />
      </div>
    </NFormItem>

    <!-- <NFormItem path="url" :label="$t('iconItem.defaultUrl')">
      <div class="w-full">
        <NInputGroup>
          <NInput v-model:value="model.url" type="text" :maxlength="1000" placeholder="http(s)://" />
          <NButton :disabled="!model.url" :loading="getIconLoading[0]" @click="getIconByUrl(model.url, 0)">
            {{ $t('iconItem.getIcon') }}
          </NButton>
        </NInputGroup>
        <span v-if="!verifyUrlHttp(model.url)" class="text-xs text-orange-400">
          {{ t("iconItem.urlNoHttpStartWarn") }}
        </span>
      </div>
    </NFormItem> -->

    <!-- <NFormItem path="lanUrl" :label="$t('iconItem.lanUrl')">
      <div class="w-full">
        <NInputGroup>
          <NInput v-model:value="model.lanUrl" type="text" :maxlength="1000" :placeholder="$t('iconItem.lanUrlInputPlaceholder')" />
          <NButton :disabled="!model.lanUrl" :loading="getIconLoading[1]" @click="getIconByUrl(model.lanUrl || '', 1)">
            {{ $t('iconItem.getIcon') }}
          </NButton>
        </NInputGroup>
        <span v-if="!verifyUrlHttp(model.lanUrl || '')" class="text-xs text-orange-400">
          {{ t("iconItem.urlNoHttpStartWarn") }}
        </span>
      </div>
    </NFormItem> -->

    <!-- <NFormItem path="description" :label="$t('common.description')">
      <NInput v-model:value="model.description" type="text" show-count :maxlength="100" clearable />
    </NFormItem> -->
    <NFormItem>
      <template #label>
        <span class="font-bold">
          {{ $t('iconItem.openPageAndStartContainer') }}
        </span>
      </template>

      <NSwitch v-model:value="model.expandParam.openPageAndStart" />
      <!-- <div v-if="model.expandParam.openPageAndStart" class="flex items-center">
      <span class="mr-2 ml-5">容器启动后延时打开页面</span>
      <NInputNumber
        v-model:value="model.expandParam.openPageAndStartDelaySecond"
        style="width: 80px;"
        :min="0"
        :max="60"
      />
      <span class="ml-2">s</span>
    </div> -->
    </NFormItem>

    <NFormItem path="openMethod">
      <template #label>
        <span class="font-bold">
          {{ $t('iconItem.openMethod') }}
        </span>
      </template>

      <NSelect v-model:value="model.openMethod" :options="options" />
    </NFormItem>
    <!-- <NGrid cols="2" :x-gap="10" item-responsive>
      <NGridItem span="2 500:1">

      </NGridItem>
      <NGridItem span="2 500:1">
        <NFormItem path="openMethod" :label="$t('iconItem.openMethod')">
          <NSelect v-model:value="model.openMethod" :options="options" />
        </NFormItem>
      </NGridItem>
    </NGrid> -->

    <RoundCardModal v-model:show="builtinAppModalShow">
      <AppLoader :component-name="item.expandParam.systemAppName" />
      <!--  -->
    </RoundCardModal>
  </div>
</template>
