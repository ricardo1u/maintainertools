// src/composables/useProbe.js
import { ref, onUnmounted } from 'vue'
import { probeApiClient } from '@/api/apiClient.js'

export function useProbe() {
  const urls = ref('')
  const results = ref([])
  const isRunning = ref(false)

  // 👇 新增：每个 URL 的退避状态 { attempts: number }
  const backoffState = new Map() // url => { attempts: number }
  const urlTimers = new Map()    // url => timeoutId

  const BASE_DELAY = 3000       // 基础间隔 3s
  const MAX_DELAY = 60000       // 最大退避 60s
  const MAX_ATTEMPTS = 10       // 防止 attempts 溢出

  // 单次探测（不变）
 const probeSingle = async (url) => {
  const startTime = Date.now()
  try {
    const res = await probeApiClient.post('/probe', { url })
    console.log('发送请求', JSON.stringify(url))

    const duration = Date.now() - startTime
    const isSuccess = res.data.status === 'success'

    return {
      url,
      status: res.data.status,
      duration,
      error: isSuccess ? null : '服务返回失败状态',
      timestamp: new Date().toLocaleTimeString(),
      success: isSuccess,
      // 👇 新增：如果后端返回了 tlstime，就带上
      tlstime: res.data.tlstime || null
    }
  } catch (err) {
    const duration = Date.now() - startTime
    let errorMsg = '未知错误'

    if (err.code === 'ECONNABORTED') {
      errorMsg = '请求超时（后端未在 6 秒内响应）'
    } else if (err.response) {
      errorMsg = `后端错误 ${err.response.status}: ${err.response.data?.message || '无详情'}`
    } else if (err.request) {
      errorMsg = '网络错误：请求已发出但未收到响应（检查后端是否运行）'
    } else {
      errorMsg = err.message || '请求配置错误'
    }

    console.error('💥 探测失败:', url, errorMsg)

    return {
      url,
      status: 'error',
      duration,
      error: errorMsg,
      timestamp: new Date().toLocaleTimeString(),
      success: false,
      tlstime: null // 失败时没有证书信息
    }
  }
}

  // 👇 新增：为单个 URL 安排下一次探测（带指数退避）
  const scheduleNextProbeForUrl = (url, isSuccess) => {
    // 清除旧定时器（防止重复）
    if (urlTimers.has(url)) {
      clearTimeout(urlTimers.get(url))
      urlTimers.delete(url)
    }

    let delay
    if (isSuccess) {
      // 成功：重置退避，使用基础延迟
      backoffState.set(url, { attempts: 0 })
      delay = BASE_DELAY
    } else {
      // 失败：指数退避
      const state = backoffState.get(url) || { attempts: 0 }
      const nextAttempts = Math.min(state.attempts + 1, MAX_ATTEMPTS)
      backoffState.set(url, { attempts: nextAttempts })
      delay = Math.min(BASE_DELAY * Math.pow(2, nextAttempts - 1), MAX_DELAY)
    }

    // 安排下一次探测
    const timerId = setTimeout(() => {
      probeAndReschedule(url)
    }, delay)

    urlTimers.set(url, timerId)
  }

  // 👇 新增：探测单个 URL 并安排下一次
  const probeAndReschedule = async (url) => {
    const result = await probeSingle(url)
    // 更新 results（保持其他 URL 结果不变）
    const idx = results.value.findIndex(r => r.url === url)
    if (idx >= 0) {
      results.value.splice(idx, 1, result)
    } else {
      results.value.push(result)
    }

    // 重新排序：失败在前
    results.value.sort((a, b) => (a.success === b.success ? 0 : a.success ? 1 : -1))

    // 安排下一次探测（如果还在运行）
    if (isRunning.value) {
      scheduleNextProbeForUrl(url, result.success)
    }
  }

  // 探测所有 URL（首次触发）
  const runAllProbes = async () => {
    const raw = urls.value
    const urlList = raw
      .split(/\r?\n/)
      .map(u => u.trim())
      .filter(u => u && !u.startsWith('#'))

    console.log('📝 原始输入:', JSON.stringify(raw))
    console.log('📋 解析后的 URL 列表:', urlList)

    if (urlList.length === 0) {
      console.warn('⚠️ 没有有效 URL，跳过探测')
      return
    }

    // 初始化所有 URL 的退避状态（可选：也可不清，靠默认处理）
    urlList.forEach(url => {
      if (!backoffState.has(url)) {
        backoffState.set(url, { attempts: 0 })
      }
    })

    // 首次并发探测
    const promises = urlList.map(url => probeSingle(url))
    const probeResults = await Promise.all(promises)

    // 排序
    probeResults.sort((a, b) => (a.success === b.success ? 0 : a.success ? 1 : -1))
    results.value = probeResults

    // 为每个 URL 安排下一次探测（基于结果）
    if (isRunning.value) {
      probeResults.forEach(result => {
        scheduleNextProbeForUrl(result.url, result.success)
      })
    }
  }

  // 开始轮询
  const startProbing = () => {
    if (!urls.value.trim()) return
    if (isRunning.value) return

    isRunning.value = true
    runAllProbes() // 首次探测会启动各自的定时器
  }

  // 停止轮询
  const stopProbing = () => {
    isRunning.value = false
    // 清理所有 URL 定时器
    for (const timer of urlTimers.values()) {
      clearTimeout(timer)
    }
    urlTimers.clear()
    backoffState.clear()
  }

  // 清空结果
  const clearResults = () => {
    results.value = []
    urls.value = ''
    stopProbing()
  }

  // 组件卸载清理
  onUnmounted(() => {
    stopProbing()
  })

  return {
    urls,
    results,
    isRunning,
    startProbing,
    stopProbing,
    clearResults
  }
}