import { defineStore } from 'pinia'
import { ref } from 'vue'
import { proIsExpired as proIsExpiredApi } from '@/api/openness'

interface ProIsExpired {
  isExpired: boolean
}

export const useGlobalSitesettingStore = defineStore('globalSitesetting', () => {
  // 已解除 PRO 版本限制，默认视为已授权
  const proIsExpired = ref(false)
  async function getIsExpired() {
    try {
      const { data } = await proIsExpiredApi<ProIsExpired>()
      proIsExpired.value = data.isExpired
    }
    catch (error) {

    }
  }
  getIsExpired()
  return { proIsExpired }
})
