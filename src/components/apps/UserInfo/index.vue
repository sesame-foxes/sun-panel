<script setup lang="ts">
import type { FormInst, FormRules } from 'naive-ui'
import { NButton, NCard, NDivider, NFlex, NForm, NFormItem, NInput, NInputNumber, NPopconfirm, NSelect, NSpin, useMessage } from 'naive-ui'
import { onMounted, ref } from 'vue'
import { useAppStore, useAuthStore } from '@/store'
import { languageOptions } from '@/utils/defaultData'
import type { Language, Theme } from '@/store/modules/app/helper'
import { AccountSwitcherManager, RoundCardModal, STip } from '@/components/common/'
import { deleteOtherSessions, deleteSession, getSessionCleanConfig, getSessionList, setSessionCleanConfig, updateInfo, updatePassword } from '@/api/system/user'
import { updateLocalUserInfo } from '@/utils/cmn'
import { t } from '@/locales'

// 登录设备（会话）项
interface UserSessionItem {
  id: number
  ctsToken: string
  device: string
  osName: string
  osVersion: string
  deviceModel: string
  browserVersion: string
  ip: string
  loginTime: string
  lastTime: string
  isCurrent: boolean
}

// const userStore = useUserStore()
const authStore = useAuthStore()
const appStore = useAppStore()
// const panelState = usePanelState()
// const accountManagerStore = useAccountManagerStore()

const ms = useMessage()
// const dialog = useDialog()

const languageValue = ref(appStore.language)
const themeValue = ref(appStore.theme)
const nickName = ref(authStore.userInfo?.name || '')
const isEditNickNameStatus = ref(false)
const formRef = ref<FormInst | null>(null)
const themeOptions: { label: string; key: string; value: Theme }[] = [
  { label: t('apps.userInfo.themeStyle.dark'), key: 'dark', value: 'dark' },
  { label: t('apps.userInfo.themeStyle.light'), key: 'light', value: 'light' },
  { label: t('apps.userInfo.themeStyle.auto'), key: 'Auto', value: 'auto' },
]
const updatePasswordModalState = ref({
  show: false,
  loading: false,
  form: {
    password: '',
    oldPassword: '',
    confirmPassword: '',
  },
})

const updatePasswordModalFormRules: FormRules = {
  oldPassword: {
    required: true,
    trigger: 'blur',
    min: 6,
    max: 20,
    message: t('adminSettingUsers.formRules.passwordLimit'),
  },
  password: {
    required: true,
    trigger: 'blur',
    min: 6,
    max: 20,
    message: t('adminSettingUsers.formRules.passwordLimit'),
  },
  confirmPassword: {
    required: true,
    trigger: 'blur',
    min: 6,
    max: 20,
    message: t('adminSettingUsers.formRules.passwordLimit'),
  },
}

// async function logoutApi() {
//   // await logout()
//   if (panelState.panelConfig.accountSwitcherShow) {
//     for (let i = 0; i < accountManagerStore.accounts.length; i++) {
//       const element = accountManagerStore.accounts[i]
//       await logout(element.cToken).then(() => {
//         accountManagerStore.deleteAccount(element)
//       }).catch((res) => {
//         apiRespErrMsg(res)
//       })
//     }
//     accountManagerStore.clearAccount()
//   }

//   userStore.resetUserInfo()
//   authStore.removeToken()
//   panelState.removeState()
//   // appStore.removeToken()
//   ms.success(t('settingUserInfo.logoutSuccess'))
//   // router.push({ path: '/login' })
//   location.href = '/'// 强制刷新一下页面
// }

function handleSaveInfo() {
  updateInfo(nickName.value).then(({ code, msg }) => {
    updateLocalUserInfo()
    isEditNickNameStatus.value = false
  }).catch((error) => {
    ms.error(`${t('common.editFail')}:${error.msg}`)
  })
}

function handleUpdatePassword(e: MouseEvent) {
  e.preventDefault()
  formRef.value?.validate((errors) => {
    if (errors) {
      console.log(errors)
      return
    }

    if (updatePasswordModalState.value.form.password !== updatePasswordModalState.value.form.confirmPassword) {
      ms.error(t('settingUserInfo.confirmPasswordInconsistentMsg'))
      return
    }
    updatePasswordModalState.value.loading = true
    updatePassword(updatePasswordModalState.value.form.oldPassword, updatePasswordModalState.value.form.password).then(({ code, msg }) => {
      // 成功
      updatePasswordModalState.value.show = false
      ms.success(t('common.success'))
    }).finally(() => {
      updatePasswordModalState.value.loading = false
    }).catch((error) => {
      ms.error(`${t('common.serverError')}:${error.msg}`)
    })
  })
}

// function handleLogout() {
//   dialog.warning({
//     title: t('common.warning'),
//     content: t('settingUserInfo.confirmLogoutText'),
//     positiveText: t('common.confirm'),
//     negativeText: t('common.cancel'),
//     onPositiveClick: () => {
//       logoutApi()
//     },
//   })
// }

function handleChangeLanuage(value: Language) {
  languageValue.value = value
  appStore.setLanguage(value)
  location.reload()
}

function handleChangeTheme(value: Theme) {
  themeValue.value = value
  appStore.setTheme(value)
  // location.reload()
}

// ===== 登录设备管理 =====
const sessions = ref<UserSessionItem[]>([])
const sessionsLoading = ref(false)

// 在线状态判断：最后活跃 < 5 分钟为在线
function isOnline(lastTime: string): boolean {
  if (!lastTime) return false
  const last = new Date(lastTime).getTime()
  const now = Date.now()
  const diffMinutes = (now - last) / (1000 * 60)
  return diffMinutes < 5
}

// 组装设备主标题：系统名+版本 · 设备型号 · 浏览器名+版本（空字段自动跳过）
// 例：Android 14 · Pixel 8 Pro · Chrome 120 / Windows 10/11 · Chrome 120
function formatDeviceTitle(item: UserSessionItem): string {
  const parts: string[] = []
  // 系统名 + 版本
  const os = [item.osName, item.osVersion].filter(Boolean).join(' ').trim()
  if (os) {
    parts.push(os)
  }
  // 设备型号
  if (item.deviceModel) {
    parts.push(item.deviceModel)
  }
  // 浏览器名 + 版本
  const browser = [item.device, item.browserVersion].filter(Boolean).join(' ').trim()
  if (browser) {
    parts.push(browser)
  }
  // 全部为空时回退
  if (parts.length === 0) {
    return t('apps.userInfo.deviceManagement.device')
  }
  return parts.join(' · ')
}

// 格式化最后活跃时间
function formatLastActive(lastTime: string): string {
  if (!lastTime) return ''
  const last = new Date(lastTime).getTime()
  const now = Date.now()
  const diffMs = now - last
  const diffMinutes = Math.floor(diffMs / (1000 * 60))
  const diffHours = Math.floor(diffMs / (1000 * 60 * 60))
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))

  if (diffMinutes < 1) return t('apps.userInfo.deviceManagement.justNow')
  if (diffMinutes < 60) return t('apps.userInfo.deviceManagement.minutesAgo', { n: diffMinutes })
  if (diffHours < 24) return t('apps.userInfo.deviceManagement.hoursAgo', { n: diffHours })
  return t('apps.userInfo.deviceManagement.daysAgo', { n: diffDays })
}

function loadSessions() {
  sessionsLoading.value = true
  getSessionList<UserSessionItem[]>().then((res) => {
    sessions.value = res.data || []
  }).catch((error) => {
    ms.error(`${t('common.serverError')}:${error.msg}`)
  }).finally(() => {
    sessionsLoading.value = false
  })
}

function handleKickSession(item: UserSessionItem) {
  deleteSession(item.ctsToken).then(() => {
    ms.success(t('apps.userInfo.deviceManagement.kickSuccess'))
    loadSessions()
  }).catch((error) => {
    ms.error(`${t('common.serverError')}:${error.msg}`)
  })
}

function handleKickOthers() {
  deleteOtherSessions().then(() => {
    ms.success(t('apps.userInfo.deviceManagement.kickOthersSuccess'))
    loadSessions()
  }).catch((error) => {
    ms.error(`${t('common.serverError')}:${error.msg}`)
  })
}

// ===== 自动清理天数设置 =====
const expireDays = ref<number | null>(null)
const expireDaysLoading = ref(false)
const expireDaysSaving = ref(false)

function loadCleanConfig() {
  expireDaysLoading.value = true
  getSessionCleanConfig<{ expireDays: number }>().then((res) => {
    expireDays.value = res.data?.expireDays ?? 30
  }).catch((error) => {
    ms.error(`${t('common.serverError')}:${error.msg}`)
  }).finally(() => {
    expireDaysLoading.value = false
  })
}

function handleSaveCleanConfig() {
  if (expireDays.value === null || expireDays.value < 0) {
    ms.error(t('common.inputPlaceholder'))
    return
  }
  expireDaysSaving.value = true
  setSessionCleanConfig(expireDays.value).then(() => {
    ms.success(expireDays.value === 0 ? t('apps.userInfo.deviceManagement.disabled') : t('apps.userInfo.deviceManagement.saveSuccess'))
  }).catch((error) => {
    ms.error(`${t('common.serverError')}:${error.msg}`)
  }).finally(() => {
    expireDaysSaving.value = false
  })
}

onMounted(() => {
  loadSessions()
  loadCleanConfig()
})
</script>

<template>
  <div class="bg-slate-200 dark:bg-zinc-900 p-2 h-full mb-10 overflow-auto">
    <!-- 账号信息 -->
    <NCard style="border-radius:10px" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          {{ $t('apps.userInfo.currentAccount') }}
        </div>
      </template>
      <div>
        <div class="text-slate-500 font-bold">
          {{ $t('common.username') }}
        </div>
        {{ authStore.userInfo?.username }}
      </div>

      <div class="mt-[10px]">
        <div class="text-slate-500 font-bold">
          {{ $t('common.nikeName') }}
        </div>

        <div v-if="!isEditNickNameStatus">
          {{ authStore.userInfo?.name }}

          <NButton size="small" text type="success" @click="isEditNickNameStatus = !isEditNickNameStatus">
            {{ $t('common.edit') }}
          </NButton>
        </div>

        <div v-else class="flex items-center">
          <div class="max-w-[150px]">
            <NInput v-model:value="nickName" type="text" :placeholder="$t('common.inputPlaceholder')" />
          </div>
          <NButton size="small" quaternary type="success" @click="handleSaveInfo">
            {{ $t('common.save') }}
          </NButton>
        </div>
      </div>

      <NDivider style="margin: 10px 0;" dashed />
      <div>
        <NButton size="small" text type="success" @click="updatePasswordModalState.show = !updatePasswordModalState.show">
          {{ $t('settingUserInfo.updatePassword') }}
        </NButton>
      </div>
    </NCard>

    <!-- 基本设置 -->
    <NCard style="border-radius:10px" class="my-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          <NFlex align="center">
            {{ $t('common.setting') }}
            <STip :content="t('apps.userInfo.settingSaveLocal')" />
          </NFlex>
        </div>
      </template>
      <div>
        <div class="text-slate-500 font-bold">
          {{ $t('common.language') }}
        </div>
        <div class="max-w-[200px]">
          <NSelect v-model:value="languageValue" size="small" :options="languageOptions" @update-value="handleChangeLanuage" />
        </div>
      </div>

      <div class="mt-[10px]">
        <div class="text-slate-500 font-bold">
          {{ $t('apps.userInfo.theme') }}
        </div>
        <div class="max-w-[200px]">
          <NSelect v-model:value="themeValue" size="small" :options="themeOptions" @update-value="handleChangeTheme" />
        </div>
      </div>
    </NCard>

    <!-- 账号切换 -->
    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          <NFlex align="center">
            {{ t('deskModule.accountSwitcher.loggedInAccount') }}
            <STip :content="t('apps.userInfo.settingSaveLocal')" />
          </NFlex>
        </div>
      </template>

      <div>
        <AccountSwitcherManager />
      </div>
    </NCard>

    <!-- 登录设备管理 -->
    <NCard style="border-radius:10px" class="mt-[10px]" size="small">
      <template #header>
        <div class="text-slate-500 font-bold">
          <NFlex align="center">
            {{ $t('apps.userInfo.deviceManagement.title') }}
            <STip :content="$t('apps.userInfo.deviceManagement.tip')" />
          </NFlex>
        </div>
      </template>

      <NSpin :show="sessionsLoading">
        <div v-if="sessions.length === 0 && !sessionsLoading" class="text-slate-400 text-[13px] py-2">
          {{ $t('apps.userInfo.deviceManagement.empty') }}
        </div>

        <div v-else>
          <div v-for="(item, index) in sessions" :key="item.ctsToken" class="py-[8px]" :class="index > 0 ? 'border-t border-dashed border-slate-300 dark:border-zinc-700' : ''">
            <NFlex justify="space-between" align="center">
              <div class="flex-1 min-w-0">
                <NFlex align="center" :size="6">
                  <!-- 在线状态圆点 -->
                  <span class="inline-block w-[8px] h-[8px] rounded-full" :class="isOnline(item.lastTime) ? 'bg-green-500' : 'bg-gray-400'"></span>
                  <span class="font-bold text-[13px] truncate">{{ formatDeviceTitle(item) }}</span>
                  <span v-if="item.isCurrent" class="text-[11px] px-[6px] py-[1px] rounded bg-green-100 dark:bg-green-900/40 text-green-600 dark:text-green-400 whitespace-nowrap">
                    {{ $t('apps.userInfo.deviceManagement.current') }}
                  </span>
                  <span v-else class="text-[11px] whitespace-nowrap" :class="isOnline(item.lastTime) ? 'text-green-600' : 'text-slate-400'">
                    {{ isOnline(item.lastTime) ? $t('apps.userInfo.deviceManagement.online') : $t('apps.userInfo.deviceManagement.offline') }}
                  </span>
                </NFlex>
                <div class="text-slate-400 text-[12px] mt-[2px]">
                  {{ item.ip }} · {{ $t('apps.userInfo.deviceManagement.loginTime') }}: {{ item.loginTime }} · {{ $t('apps.userInfo.deviceManagement.lastActive') }}: {{ formatLastActive(item.lastTime) }}
                </div>
              </div>
              <NPopconfirm v-if="!item.isCurrent" :positive-text="$t('apps.userInfo.deviceManagement.confirm')" :negative-text="$t('apps.userInfo.deviceManagement.cancel')" @positive-click="handleKickSession(item)">
                <template #trigger>
                  <NButton size="tiny" quaternary type="error">
                    {{ $t('apps.userInfo.deviceManagement.kick') }}
                  </NButton>
                </template>
                {{ $t('apps.userInfo.deviceManagement.kickConfirm') }}
              </NPopconfirm>
            </NFlex>
          </div>
        </div>
      </NSpin>

      <NDivider style="margin: 10px 0;" dashed />
      <div>
        <NFlex align="center" justify="space-between">
          <NButton size="small" text type="primary" @click="loadSessions">
            {{ $t('apps.userInfo.deviceManagement.refresh') }}
          </NButton>
          <NPopconfirm v-if="sessions.filter(s => !s.isCurrent).length > 0" :positive-text="$t('apps.userInfo.deviceManagement.confirm')" :negative-text="$t('apps.userInfo.deviceManagement.cancel')" @positive-click="handleKickOthers">
            <template #trigger>
              <NButton size="small" text type="error">
                {{ $t('apps.userInfo.deviceManagement.kickOthers') }}
              </NButton>
            </template>
            {{ $t('apps.userInfo.deviceManagement.kickOthersConfirm') }}
          </NPopconfirm>
        </NFlex>
        <div class="text-slate-400 text-[12px] mt-[6px]">
          {{ $t('apps.userInfo.deviceManagement.autoCleanTip') }}
        </div>
      </div>

      <NDivider style="margin: 10px 0;" dashed />
      <div>
        <NFlex align="center" class="mb-[6px]">
          <span class="text-slate-500 font-bold text-[13px]">
            {{ $t('apps.userInfo.deviceManagement.cleanConfig') }}
          </span>
          <STip :content="$t('apps.userInfo.deviceManagement.cleanConfigTip')" />
        </NFlex>
        <NSpin :show="expireDaysLoading">
          <NFlex align="center" :size="8">
            <span class="text-[13px] whitespace-nowrap">{{ $t('apps.userInfo.deviceManagement.expireDays') }}</span>
            <NInputNumber
              v-model:value="expireDays"
              size="small"
              :min="0"
              :max="365"
              :placeholder="$t('common.inputPlaceholder')"
              style="width: 120px;"
            />
            <span class="text-[12px] text-slate-400">{{ $t('apps.userInfo.deviceManagement.expireDaysTip') }}</span>
          </NFlex>
        </NSpin>
        <div class="mt-[8px]">
          <NButton size="small" type="primary" :loading="expireDaysSaving" @click="handleSaveCleanConfig">
            {{ $t('apps.userInfo.deviceManagement.save') }}
          </NButton>
        </div>
      </div>
    </NCard>
    <!--
    <NCard style="border-radius:10px;margin-bottom: 10px;" class="my-[10px]" size="small">
      <NButton size="small" text type="error" @click="handleLogout">
        <template #icon>
          <SvgIcon icon="tabler:logout" />
        </template>
        {{ $t('settingUserInfo.logout') }}
      </NButton>
    </NCard> -->

    <RoundCardModal v-model:show="updatePasswordModalState.show" size="small" preset="card" style="width: 400px" :title="$t('settingUserInfo.updatePassword')">
      <NForm ref="formRef" :model="updatePasswordModalState.form" :rules="updatePasswordModalFormRules">
        <NFormItem path="oldPassword" :label="$t('settingUserInfo.oldPassword')">
          <NInput v-model:value="updatePasswordModalState.form.oldPassword" :maxlength="20" type="password" :placeholder="$t('settingUserInfo.oldPassword')" />
        </NFormItem>

        <NFormItem path="password" :label="$t('settingUserInfo.newPassword')">
          <NInput v-model:value="updatePasswordModalState.form.password" :maxlength="20" type="password" :placeholder="$t('settingUserInfo.newPassword')" />
        </NFormItem>

        <NFormItem path="confirmPassword" :label="$t('settingUserInfo.confirmPassword')">
          <NInput v-model:value="updatePasswordModalState.form.confirmPassword" :maxlength="20" type="password" :placeholder="$t('settingUserInfo.confirmPassword')" />
        </NFormItem>
      </NForm>

      <template #footer>
        <div class="float-right">
          <NButton type="success" size="small" :loading="updatePasswordModalState.loading" @click="handleUpdatePassword">
            {{ $t('common.save') }}
          </NButton>
        </div>
      </template>
    </RoundCardModal>
  </div>
</template>
