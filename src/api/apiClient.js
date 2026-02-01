import axios from 'axios'

/**
 * 创建专用的探测 API 客户端
 * - baseURL 指向你的 Go 后端
 * - 超时 6 秒（略小于前端 10 秒，留出余量）
 */
export const probeApiClient = axios.create({
  baseURL: 'http://192.168.81.10:8080',
  timeout: 6000,
  headers: {
    'Content-Type': 'application/json'
  }
})