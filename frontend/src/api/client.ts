
import axios from 'axios'
import {
  ConfigResponse,
  CompareRequest,
  CompareResponse,
  ApiResponse,
} from '../types'

const api = axios.create({
  baseURL: 'http://localhost:8080/api',
  timeout: 30000,
})

// 获取配置信息
export async function getConfig(): Promise<ConfigResponse> {
  const res = await api.get<ApiResponse<ConfigResponse>>('/config')
  console.log('getConfig response:', res)
  console.log('res.data:', res.data)
  console.log('res.data.success:', res.data.success)
  if (res.data.success) {
    console.log('getConfig success, returning data')
    return res.data.data
  }
  console.log('getConfig failed, throwing error')
  throw new Error(res.data.message || '获取配置失败')
}

// 对比查询
export async function compare(
  params: CompareRequest
): Promise<CompareResponse> {
  const res = await api.post<ApiResponse<CompareResponse>>('/compare', params)
  if (res.data.success) {
    return res.data.data
  }
  throw new Error(res.data.message || '查询失败')
}

// 获取新闻列表
export async function getNews(): Promise<any[]> {
  const res = await api.get<ApiResponse<any[]>>('/news')
  if (res.data.success) {
    return res.data.data
  }
  throw new Error(res.data.message || '获取新闻失败')
}

// 刷新数据
export async function refresh(params: { vendor?: string; serviceType?: string }): Promise<{ success: true }> {
  // 转换为后端期望的蛇形命名格式
  const requestBody: any = {}
  if (params.vendor !== undefined) {
    requestBody.vendor = params.vendor
  }
  if (params.serviceType !== undefined) {
    requestBody.service_type = params.serviceType
  }
  const res = await api.post<ApiResponse<any>>('/refresh', requestBody)
  if (res.data.success) {
    return { success: true }
  }
  throw new Error(res.data.message || '刷新失败')
}

export default api
