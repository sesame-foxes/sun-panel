<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { FormInst, FormRules } from 'naive-ui'
import { NAlert, NButton, NForm, NFormItem, NInput, NSelect, useMessage } from 'naive-ui'
import { copy as userCopy } from '@/api/panel/users'
import { RoundCardModal } from '@/components/common'
import { t } from '@/locales'

interface Props {
  visible: boolean
  sourceUserId?: number
  sourceUserName?: string
}

const props = defineProps<Props>()
const emit = defineEmits<Emit>()
const message = useMessage()

interface Emit {
  (e: 'update:visible', visible: boolean): void
  (e: 'done'): void
}

const model = ref({
  username: '',
  name: '',
  role: 2,
  password: '',
})
const formRef = ref<FormInst | null>(null)

const roleOptions = [
  {
    label: t('common.role.regularUser'),
    value: 2,
  },
  {
    label: t('common.role.admin'),
    value: 1,
  },
]

const rules: FormRules = {
  username: [
    {
      required: true,
      trigger: 'blur',
      message: t('adminSettingUsers.formRules.usernameRequired'),
      min: 5,
    },
  ],
  role: {
    required: true,
    trigger: 'blur',
    type: 'number',
    message: t('adminSettingUsers.formRules.roleRequired'),
  },
  password: [
    {
      required: true,
      trigger: 'blur',
      message: t('adminSettingUsers.formRules.passwordRequired'),
      min: 6,
      max: 20,
    },
  ],
}

const show = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
  },
})

// 打开时重置表单，并预填昵称（被复制账号昵称 + 副本）
watch(show, (newValue) => {
  if (newValue) {
    model.value = {
      username: '',
      name: props.sourceUserName ? `${props.sourceUserName}-copy` : '',
      role: 2,
      password: '',
    }
  }
})

const handleCopy = async () => {
  if (!props.sourceUserId)
    return
  const res = await userCopy<null>({
    sourceUserId: props.sourceUserId,
    username: model.value.username,
    password: model.value.password,
    name: model.value.name,
    role: model.value.role,
  })
  if (res.code === 0) {
    message.success(t('adminSettingUsers.copySuccess'))
    emit('done')
  }
  else if (res.code !== -1) {
    message.warning(t('common.failed'))
  }
}

const handleValidateButtonClick = (e: MouseEvent) => {
  e.preventDefault()
  formRef.value?.validate((errors) => {
    if (!errors)
      handleCopy()
  })
}
</script>

<template>
  <RoundCardModal v-model:show="show" size="small" preset="card" style="width: 400px" :title="$t('adminSettingUsers.copyUser')">
    <NAlert type="info" :bordered="false" class="mb-[10px]">
      {{ $t('adminSettingUsers.copyUserTip') }}
    </NAlert>
    <NForm ref="formRef" :model="model" :rules="rules">
      <NFormItem path="username" :label="$t('common.username')">
        <NInput v-model:value="model.username" type="text" :placeholder="$t('common.inputPlaceholder')" />
      </NFormItem>

      <NFormItem path="name" :label="$t('common.nikeName')">
        <NInput v-model:value="model.name" type="text" :placeholder="$t('common.inputPlaceholder')" />
      </NFormItem>

      <NFormItem path="role" :label="$t('adminSettingUsers.role')">
        <NSelect v-model:value="model.role" :options="roleOptions" />
      </NFormItem>

      <NFormItem path="password" :label="$t('common.password')">
        <NInput v-model:value="model.password" :maxlength="20" type="password" :placeholder="$t('adminSettingUsers.passwordPlaceholder')" />
      </NFormItem>
    </NForm>

    <template #footer>
      <div class="float-right">
        <NButton type="success" size="small" @click="handleValidateButtonClick">
          {{ $t('common.save') }}
        </NButton>
      </div>
    </template>
  </RoundCardModal>
</template>
