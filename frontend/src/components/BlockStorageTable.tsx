import React from 'react'
import { BlockStorage as BlockStorageType } from '../types'

const vendorNames: Record<string, string> = {
  huawei: '华为云',
  alibaba: '阿里云',
  aws: 'AWS'
}

interface BlockStorageTableProps {
  products: BlockStorageType[]
}

const BlockStorageTable: React.FC<BlockStorageTableProps> = ({ products }) => {
  // 按厂商分组产品
  const productsByVendor: Record<string, BlockStorageType[]> = {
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

  return (
    <div className="overflow-x-auto mt-4">
      <table className="w-full border-collapse bg-white shadow-sm rounded-lg">
        <thead>
          <tr className="bg-gray-100">
            {['huawei', 'alibaba', 'aws'].map(vendor => (
              <th key={vendor} className="p-3 text-left border border-gray-200 w-1/3">
                <div className="font-semibold text-gray-800">{vendorNames[vendor]}</div>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {Array.from({ length: maxRows }).map((_, rowIndex) => (
            <tr key={rowIndex}>
              {['huawei', 'alibaba', 'aws'].map(vendor => {
                const product = productsByVendor[vendor][rowIndex]
                if (!product) {
                  return <td key={vendor} className="p-3 border border-gray-200 bg-gray-50"></td>
                }
                return (
                  <td key={`${vendor}-${product.id}`} className="p-3 border border-gray-200 align-top">
                    <div className="font-medium text-gray-900">{product.volume_type}</div>
                    <div className="text-sm text-gray-600">系列: {product.series}</div>
                    <div className="text-sm text-green-600 font-medium mt-1">
                      ¥{product.price_per_gb_monthly.toFixed(3)}/GB/月
                    </div>
                    <div className="text-xs text-gray-500">
                      区域: {product.region_name_cn} ({product.region})
                    </div>
                  </td>
                )
              })}
            </tr>
          ))}
        </tbody>
      </table>
      {products.length === 0 && (
        <div className="text-center py-12 text-gray-500 bg-gray-50 rounded-lg mt-4">
          没有找到匹配的产品，请调整筛选条件
        </div>
      )}
    </div>
  )
}

export default BlockStorageTable
