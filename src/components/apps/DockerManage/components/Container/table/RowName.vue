<script setup lang="ts">
import { NEllipsis } from 'naive-ui'
import { computed } from 'vue'
import { useDockerStore } from '../../../store/docker'

const props = defineProps<{
  value: Docker.Container.Info
}>()

const dockerStore = useDockerStore()

// 显示名称：本机容器显示 local:容器名称，远程容器显示 服务器名称:容器名称
const displayName = computed(() => dockerStore.getContainerDisplayName(props.value))
</script>

<template>
  <NEllipsis :line-clamp="2">
    <div>
      {{ displayName }}
    </div>
    <div class="text-xs text-slate-400">
      {{ value.image }}
    </div>
  </NEllipsis>
</template>
