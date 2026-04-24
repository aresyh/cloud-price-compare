// 价格格式化
export const formatPrice = (price: number, currency: string = 'CNY'): string => {
  if (price === 0) {
    return '-'
  }
  
  if (currency === 'CNY') {
    return `¥${price.toFixed(4)}`
  } else if (currency === 'USD') {
    return `$${price.toFixed(4)}`
  }
  
  return price.toFixed(4)
}

// 简化价格显示，去掉末尾多余的零
export const formatPriceClean = (price: number, currency: string = 'CNY'): string => {
  if (price === 0) {
    return '-'
  }
  
  let formatted: string
  if (price < 0.001) {
    formatted = price.toFixed(6)
  } else if (price < 0.01) {
    formatted = price.toFixed(4)
  } else if (price < 1) {
    formatted = price.toFixed(3)
  } else if (price < 1000) {
    formatted = price.toFixed(2)
  } else {
    formatted = price.toFixed(0)
  }
  
  // 去掉末尾多余的零和不必要的小数点
  formatted = formatted.replace(/\.?0+$/, '')
  
  if (currency === 'CNY') {
    return `¥${formatted}`
  } else if (currency === 'USD') {
    return `$${formatted}`
  }
  
  return formatted
}

// 厂商名称映射
export const getVendorName = (vendorId: string): string => {
  const vendorMap: Record<string, string> = {
    'huawei': '华为云',
    'alibaba': '阿里云',
    'aws': 'AWS',
    'openai': 'OpenAI',
    'anthropic': 'Anthropic',
    'baidu': '百度文心',
    'aliyun': '阿里通义',
    'tencent': '腾讯混元',
    'bytedance': '字节豆包',
  }
  return vendorMap[vendorId] || vendorId
}

// 内存大小格式化
export const formatMemory = (gb: number): string => {
  if (gb >= 1024) {
    return `${(gb / 1024).toFixed(1)} TB`
  }
  return `${gb} GB`
}

// CPU核心数格式化
export const formatVCPUs = (vcpus: number): string => {
  return `${vcpus} vCPU${vcpus > 1 ? 's' : ''}`
}

// 带宽格式化
export const formatBandwidth = (gbps: number): string => {
  return `${gbps} Gbps`
}
