export interface ConfigResponse {
  infra_services: ServiceInfo[]
  llm_category: ServiceInfo
  vendors: VendorInfo[]
  regions_by_vendor: Record<string, RegionInfo[]>
  series_by_vendor_region: Record<string, Record<string, string[]>>
  type_series_by_vendor: Record<string, Record<string, string[]>> // 新增：厂商-类型-系列映射关系
}

export interface ServiceInfo {
  id: string
  name: string
}

export interface VendorInfo {
  id: string
  name: string
}

export interface RegionInfo {
  id: string
  name_cn: string
}

// 云服务器实例
export interface ComputeInstance {
  id: number
  vendor: string
  region: string
  region_name_cn: string
  type: string                    // 新增：CPU / GPU
  series: string
  instance_type: string
  vcpus: number
  memory_gb: number
  accelerator_card: string        // 新增：加速卡信息（GPU用）
  network_bandwidth_gbps: number
  hourly_price: number            // 按需价格 元/小时
  monthly_price: number           // 包月价格 元/月
  one_year_price: number          // 包年1年价格
  two_year_price: number          // 新增：包年2年价格
  three_year_price: number        // 包年3年价格
  created_at: string
}

// 块存储
export interface BlockStorage {
  id: number
  vendor: string
  region: string
  region_name_cn: string
  volume_type: string
  series: string
  price_per_gb_monthly: number
  created_at: string
}

// 对象存储
export interface ObjectStorage {
  id: number
  vendor: string
  region: string
  region_name_cn: string
  storage_class: string
  price_per_gb_monthly: number
  request_price_per_k: number
  created_at: string
}

// LLM Token价格
export interface LLMToken {
  id: number
  vendor: string
  model_name: string
  input_price_per_1k: number
  output_price_per_1k: number
  created_at: string
}

// API请求
export interface CompareRequest {
  filters: CompareFilter[]
}

export interface CompareFilter {
  vendor?: string
  region?: string
  series?: string
  type?: string   // 新增：CPU/GPU类型筛选
  service_type: string
}

// API响应
export interface ApiResponse<T> {
  success: boolean
  code: number
  message?: string
  data: T
}

export interface CompareResponse {
  service_type: string
  results: any[]
}
