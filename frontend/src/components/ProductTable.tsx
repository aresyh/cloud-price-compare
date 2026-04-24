import React, { useState } from 'react'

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

interface ComputeInstance {
  id: number
  vendor: string
  region: string
  region_name_cn: string
  type: string        // 新增：CPU / GPU
  series: string
  instance_type: string
  vcpus: number
  memory_gb: number
  accelerator_card: string  // 新增：加速卡信息
  network_bandwidth_gbps: number
  hourly_price: number
  monthly_price: number
  one_year_price: number
  two_year_price: number   // 新增：包2年
  three_year_price: number
}

interface ProductTableProps {
  products: ComputeInstance[]
  selectedForCompare: Record<string, ComputeInstance | null>
  onSelectionChange: (productKey: string, product: ComputeInstance | null) => void
  theme?: Theme
}

const vendorNames: Record<string, string> = {
  huawei: '华为云',
  alibaba: '阿里云',
  aws: 'AWS'
}

const ProductTable: React.FC<ProductTableProps> = ({
  products,
  selectedForCompare,
  onSelectionChange,
  theme,
}) => {
  const t = theme || {
    bg: 'bg-gray-50',
    card: 'bg-white',
    header: 'bg-gray-100',
    text: 'text-gray-800',
    accent: 'bg-blue-600',
    border: 'border-gray-200',
    hover: 'hover:bg-gray-100',
  }

  // 使用行号控制展开状态：点击某一行，整行的三个单元格都展开
  const [expandedRowIndex, setExpandedRowIndex] = useState<number | null>(null)

  // 按厂商分组产品
  const productsByVendor: Record<string, ComputeInstance[]> = {
    huawei: [],
    alibaba: [],
    aws: []
  }

  products.forEach(product => {
    if (productsByVendor[product.vendor]) {
      productsByVendor[product.vendor].push(product)
    }
  })

  // 获取最大行数
  const maxRows = Math.max(
    productsByVendor.huawei.length,
    productsByVendor.alibaba.length,
    productsByVendor.aws.length
  )

  // 处理复选框变化
  const handleCheckboxChange = (productKey: string, product: ComputeInstance, checked: boolean) => {
    onSelectionChange(productKey, checked ? product : null)
  }

  // 处理展开/收起 - 点击某一行，整行展开
  const toggleExpand = (rowIndex: number) => {
    if (expandedRowIndex === rowIndex) {
      setExpandedRowIndex(null)
    } else {
      setExpandedRowIndex(rowIndex)
    }
  }

  // 渲染产品单元格
  const renderProductCell = (product: ComputeInstance | undefined, vendor: string, rowIndex: number) => {
    if (!product) {
      return <td key={`${vendor}-${rowIndex}`} className={`p-3 border ${t.border} ${t.bg} opacity-50`}></td>
    }

    const productKey = `${vendor}-${product.instance_type}-${product.region}-${product.id}`
    // 严格判断：只有用户主动点击复选框才会选中，默认不选中任何产品
    const isSelected = Object.prototype.hasOwnProperty.call(selectedForCompare, productKey) && selectedForCompare[productKey] !== null && selectedForCompare[productKey]?.id === product.id
    // 同一行号的所有单元格都展开
    const isExpanded = expandedRowIndex === rowIndex

    return (
      <td key={productKey} className={`p-3 border ${t.border} align-top ${isSelected ? 'bg-blue-50' : ''}`}>
        <div className="flex items-start gap-2">
          <input
            type="checkbox"
            checked={isSelected}
            onChange={(e) => handleCheckboxChange(productKey, product, e.target.checked)}
            className="mt-1 h-4 w-4 text-blue-600 rounded focus:ring-blue-500"
          />
          <div className="flex-1">
            <button
              onClick={() => toggleExpand(rowIndex)}
              className={`text-left font-medium text-blue-600 hover:text-blue-800 hover:underline focus:outline-none`}
            >
              {product.instance_type}
              <span className="ml-1 text-xs">
                {isExpanded ? '▼' : '▶'}
              </span>
            </button>
            <div className={`text-sm ${t.text} opacity-80`}>
              {product.series} · {product.type} · {product.vcpus} vCPUs / {product.memory_gb} GB
            </div>
            {isExpanded && (
              <div className={`mt-2 p-2 ${t.header} rounded text-sm space-y-1 ${t.text}`}>
                <div><span className="opacity-70">区域：</span>{product.region_name_cn} ({product.region})</div>
                {/* GPU规格显示加速卡信息 */}
                {product.accelerator_card && product.accelerator_card !== '0' && (
                  <div><span className="opacity-70">加速卡：</span>{product.accelerator_card}</div>
                )}
                <div><span className="opacity-70">网络带宽：</span>{product.network_bandwidth_gbps} Gbps</div>
                <div><span className="opacity-70">按需价格：</span>¥{product.hourly_price.toFixed(3)}/小时</div>
                <div><span className="opacity-70">包月价格：</span>¥{product.monthly_price.toFixed(2)}/月</div>
                <div><span className="opacity-70">1年包年：</span>¥{product.one_year_price.toFixed(2)}/年</div>
                <div><span className="opacity-70">2年包年：</span>¥{product.two_year_price.toFixed(2)}/2年</div>
                <div><span className="opacity-70">3年包年：</span>¥{product.three_year_price.toFixed(2)}/3年</div>
              </div>
            )}
          </div>
        </div>
      </td>
    )
  }

  return (
    <div className="overflow-x-auto mt-4">
      <table className={`w-full border-collapse ${t.card} shadow-sm rounded-lg`}>
        <thead>
          <tr className={t.header}>
            {['huawei', 'alibaba', 'aws'].map(vendor => (
              <th key={vendor} className={`p-3 text-left border ${t.border} w-1/3`}>
                <div className={`font-semibold ${t.text}`}>{vendorNames[vendor]}</div>

              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {Array.from({ length: maxRows }).map((_, rowIndex) => (
            <tr key={rowIndex}>
              {['huawei', 'alibaba', 'aws'].map(vendor => {
                const product = productsByVendor[vendor][rowIndex]
                return renderProductCell(product, vendor, rowIndex)
              })}
            </tr>
          ))}
        </tbody>
      </table>
      {products.length === 0 && (
        <div className={`text-center py-12 ${t.text} opacity-60 ${t.bg} rounded-lg mt-4`}>
          没有找到匹配的产品，请调整筛选条件
        </div>
      )}
    </div>
  )
}

export default ProductTable
