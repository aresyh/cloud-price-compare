import React, { useState } from 'react'

interface Region {
  id: string
  name: string
}

interface Theme {
  name: string
  bg: string
  card: string
  header: string
  text: string
  accent: string
  border: string
  hover: string
}

interface VendorFilterPanelProps {
  vendorId: string
  vendorName: string
  regions: Region[]
  series: string[]
  selectedRegions: string[]
  selectedSeries: string[]
  selectedTypes: string[] // 新增：选中的类型 CPU/GPU
  onRegionChange: (vendorId: string, regionId: string, checked: boolean) => void
  onSeriesChange: (vendorId: string, series: string, checked: boolean) => void
  onTypeChange: (vendorId: string, type: string, checked: boolean) => void // 新增：类型变化回调
  onRefresh: (vendorId: string) => void // 新增：刷新单个厂商
  isRefreshing: boolean
  theme?: Theme
}

const VendorFilterPanel: React.FC<VendorFilterPanelProps> = ({
  vendorId,
  vendorName,
  regions,
  series,
  selectedRegions,
  selectedSeries,
  selectedTypes,
  onRegionChange,
  onSeriesChange,
  onTypeChange,
  onRefresh,
  isRefreshing,
  theme,
}) => {
  const [showAllRegions, setShowAllRegions] = useState(false)
  
  const t = theme || {
    bg: 'bg-gray-50',
    card: 'bg-white',
    header: 'bg-gray-100',
    text: 'text-gray-800',
    accent: 'bg-blue-600',
    border: 'border-gray-200',
    hover: 'hover:bg-gray-100',
  }

  // 默认只显示前12个区域
  const displayedRegions = showAllRegions ? regions : regions.slice(0, 12)

  // 确定该厂商支持的类型：华为云 / 阿里云 去掉 TPU
  const availableTypes = vendorId === 'huawei' || vendorId === 'alibaba' 
    ? ['CPU', 'GPU'] 
    : ['CPU', 'GPU', 'TPU']

  const handleRegionToggle = (regionId: string, checked: boolean) => {
    onRegionChange(vendorId, regionId, checked)
  }

  const handleSeriesToggle = (seriesItem: string, checked: boolean) => {
    onSeriesChange(vendorId, seriesItem, checked)
  }

  const handleTypeToggle = (type: string, checked: boolean) => {
    onTypeChange(vendorId, type, checked)
  }

  return (
    <div className={`${t.card} rounded-lg shadow p-4 mb-4 ${t.border} border`}>
      <div className="flex justify-between items-center mb-3">
        <h3 className={`text-lg font-medium ${t.text}`}>{vendorName}</h3>
        <button
          onClick={() => onRefresh(vendorId)}
          disabled={isRefreshing}
          className={`px-3 py-1 text-xs rounded-md font-medium text-white transition-colors ${
            isRefreshing
              ? 'bg-gray-400 cursor-not-allowed'
              : 'bg-blue-500 hover:bg-blue-600'
          }`}
        >
          {isRefreshing ? '刷新中...' : '刷新'}
        </button>
      </div>
      
      {/* 区域筛选 */}
      <div className="mb-4">
        <h4 className={`text-sm font-medium ${t.text} mb-2 opacity-80`}>区域</h4>
        <div className="flex flex-wrap gap-2">
          {displayedRegions.map((region) => (
            <label
              key={region.id}
              className={`flex items-center space-x-2 cursor-pointer ${t.hover} px-2 py-1 rounded`}
            >
              <input
                type="checkbox"
                checked={selectedRegions.includes(region.id)}
                onChange={(e) => handleRegionToggle(region.id, e.target.checked)}
                className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <span className={`text-sm ${t.text}`}>{region.name}</span>
            </label>
          ))}
          {regions.length === 0 && (
            <span className={`text-sm ${t.text} opacity-50`}>暂无区域数据</span>
          )}
        </div>
        {/* 展开/折叠按钮 */}
        {regions.length > 12 && (
          <button
            onClick={() => setShowAllRegions(!showAllRegions)}
            className={`mt-2 text-sm text-blue-600 hover:text-blue-800 font-medium`}
          >
            {showAllRegions ? '收起' : `显示更多 (还有 ${regions.length - 12} 个)`}
          </button>
        )}
      </div>

      {/* 类型筛选：CPU / GPU / TPU */}
      <div className="mb-4">
        <h4 className={`text-sm font-medium ${t.text} mb-2 opacity-80`}>类型</h4>
        <div className="flex flex-wrap gap-2">
          {availableTypes.map((type) => (
            <label
              key={type}
              className={`flex items-center space-x-2 cursor-pointer ${t.hover} px-2 py-1 rounded`}
            >
              <input
                type="checkbox"
                checked={selectedTypes.includes(type)}
                onChange={(e) => handleTypeToggle(type, e.target.checked)}
                className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <span className={`text-sm ${t.text}`}>{type}</span>
            </label>
          ))}
        </div>
      </div>

      {/* 系列筛选 */}
      <div>
        <h4 className={`text-sm font-medium ${t.text} mb-2 opacity-80`}>系列</h4>
        <div className="flex flex-wrap gap-2">
          {series.map((seriesItem) => (
            <label
              key={seriesItem}
              className={`flex items-center space-x-2 cursor-pointer ${t.hover} px-2 py-1 rounded`}
            >
              <input
                type="checkbox"
                checked={selectedSeries.includes(seriesItem)}
                onChange={(e) => handleSeriesToggle(seriesItem, e.target.checked)}
                className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <span className={`text-sm ${t.text}`}>{seriesItem}</span>
            </label>
          ))}
          {series.length === 0 && (
            <span className={`text-sm ${t.text} opacity-50`}>暂无系列数据</span>
          )}
        </div>
      </div>
    </div>
  )
}

export default VendorFilterPanel
