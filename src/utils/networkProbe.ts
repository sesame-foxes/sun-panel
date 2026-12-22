import { usePanelState } from '@/store'
import { PanelStateNetworkModeEnum } from '@/enums'

// 缓存时间（分钟）存储在 localStorage，仅当前设备浏览器有效，不随账号同步
const CACHE_TTL_LOCAL_KEY = 'sunPanelNetCacheTTLMinutes'
const DEFAULT_CACHE_TTL_MINUTES = 10

// 内存缓存：探测结果 + 时间戳，页面刷新即清空
interface ProbeCache {
  lanReachable: boolean
  timestamp: number
}
let probeCache: ProbeCache | null = null

// TTL 定时器句柄
let ttlTimer: ReturnType<typeof setTimeout> | null = null

// 探测超时（毫秒），来自设置项 netModeChangeAutoMaxPingMs
function getProbeTimeout(): number {
  const panelState = usePanelState()
  const ms = panelState.panelConfig.netModeChangeAutoMaxPingMs
  return (typeof ms === 'number' && ms > 0) ? ms : 200
}

// 读取缓存时间（分钟），未设置或非法时按默认 10 分钟
export function getCacheTTLMinutes(): number {
  const raw = localStorage.getItem(CACHE_TTL_LOCAL_KEY)
  if (raw === null)
    return DEFAULT_CACHE_TTL_MINUTES
  const num = Number(raw)
  if (Number.isNaN(num) || num < 0)
    return DEFAULT_CACHE_TTL_MINUTES
  return num
}

// 设置缓存时间（分钟），存入 localStorage
export function setCacheTTLMinutes(minutes: number): void {
  if (Number.isNaN(minutes) || minutes < 0)
    minutes = DEFAULT_CACHE_TTL_MINUTES
  localStorage.setItem(CACHE_TTL_LOCAL_KEY, String(minutes))
}

// 清除内存缓存与定时器（页面卸载或配置变更时调用）
export function resetProbe(): void {
  probeCache = null
  if (ttlTimer !== null) {
    clearTimeout(ttlTimer)
    ttlTimer = null
  }
}

// 判断内存缓存是否仍在有效期内
function isCacheValid(): boolean {
  if (!probeCache)
    return false
  const ttlMinutes = getCacheTTLMinutes()
  if (ttlMinutes === 0)
    return true // 0 表示不过期
  const ttlMs = ttlMinutes * 60 * 1000
  return Date.now() - probeCache.timestamp < ttlMs
}

// 当前是否应走内网（同步读取，供卡片点击时使用）
// 缓存有效则返回缓存结果；否则返回 false（走默认地址）
export function isLanReachable(): boolean {
  return isCacheValid() ? (probeCache?.lanReachable ?? false) : false
}

// 对探测地址发起一次连通测试
async function probeOnce(url: string): Promise<boolean> {
  const timeout = getProbeTimeout()
  return new Promise<boolean>((resolve) => {
    const timer = setTimeout(() => resolve(false), timeout)
    fetch(url, { method: 'HEAD', mode: 'no-cors' })
      .then(() => {
        clearTimeout(timer)
        resolve(true)
      })
      .catch(() => {
        clearTimeout(timer)
        resolve(false)
      })
  })
}

// 读取探测地址列表，并兼容迁移旧版单地址配置 netProbeUrl
export function getProbeUrls(): string[] {
  const panelState = usePanelState()
  const cfg = panelState.panelConfig
  if (!Array.isArray(cfg.netProbeUrls))
    cfg.netProbeUrls = []
  if (cfg.netProbeUrls.length === 0 && cfg.netProbeUrl) {
    cfg.netProbeUrls = [cfg.netProbeUrl]
    cfg.netProbeUrl = ''
  }
  return cfg.netProbeUrls.map(url => (url || '').trim()).filter(Boolean)
}

// 执行一次探测：并行探测所有地址，任一成功即判为内网；更新内存缓存、按需切换 networkMode、重启 TTL 定时器
async function runProbe(): Promise<void> {
  const panelState = usePanelState()
  const probeUrls = getProbeUrls()
  if (probeUrls.length === 0) {
    resetProbe()
    return
  }

  // HTTPS 页面下 HTTP 地址会被浏览器拦截（Mixed Content），跳过以免产生无意义报错
  const candidates = window.location.protocol === 'https:'
    ? probeUrls.filter(url => !url.startsWith('http://'))
    : probeUrls
  const reachable = candidates.length > 0
    ? (await Promise.all(candidates.map(url => probeOnce(url)))).some(Boolean)
    : false
  probeCache = { lanReachable: reachable, timestamp: Date.now() }

  // 探测结果变化时自动切换内外网模式（手动图标状态随之更新）
  const targetMode = reachable
    ? PanelStateNetworkModeEnum.lan
    : PanelStateNetworkModeEnum.wan
  if (panelState.networkMode !== targetMode)
    panelState.setNetworkMode(targetMode)

  // 启动 TTL 定时器，到期自动重新探测；TTL=0 不过期，不启动定时器
  if (ttlTimer !== null) {
    clearTimeout(ttlTimer)
    ttlTimer = null
  }
  const ttlMinutes = getCacheTTLMinutes()
  if (ttlMinutes > 0) {
    ttlTimer = setTimeout(() => {
      ttlTimer = null
      runProbe()
    }, ttlMinutes * 60 * 1000)
  }
}

// 配置就绪检查：自动选择 + 高级探测 + 探测地址 均已配置
function isProbeConfigReady(): boolean {
  const panelState = usePanelState()
  return !!panelState.panelConfig.netModeChangeAuto
    && !!panelState.panelConfig.netAdvancedProbe
    && getProbeUrls().length > 0
}

// 启动探测（页面加载完成后调用）。
// 配置可能尚未从云端加载完成（首次登录时尤为明显），故就绪前轮询等待，而非读一次即放弃。
export function startNetworkProbe(retryCount = 0): void {
  // 配置未就绪：轮询等待云端配置加载（最多约 5 秒），避免首次登录时静默跳过探测
  if (!isProbeConfigReady()) {
    if (retryCount >= 25)
      return
    setTimeout(() => startNetworkProbe(retryCount + 1), 200)
    return
  }

  // 已有有效缓存则直接复用，并确保持有定时器
  if (isCacheValid()) {
    const ttlMinutes = getCacheTTLMinutes()
    if (ttlMinutes > 0 && ttlTimer === null) {
      ttlTimer = setTimeout(() => {
        ttlTimer = null
        runProbe()
      }, ttlMinutes * 60 * 1000)
    }
    return
  }

  runProbe()
}
