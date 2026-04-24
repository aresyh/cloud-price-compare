import React from 'react'
import { LLMToken } from '../types'

interface LlmTokenTableProps {
  tokens: LLMToken[]
  selectedIds: number[]
  onSelectionChange: (selectedIds: number[]) => void
}

const vendorNames: Record<string, string> = {
  openai: 'OpenAI',
  anthropic: 'Anthropic',
  baidu: '百度文心',
  aliyun: '阿里云通义',
  tencent: '腾讯混元',
  bytedance: '字节豆包',
  google: 'Google',
  mistral: 'Mistral'
}

const LlmTokenTable: React.FC<LlmTokenTableProps> = ({
  tokens,
  selectedIds,
  onSelectionChange
}) => {
  // 处理复选框变化
  const handleCheckboxChange = (tokenId: number, checked: boolean) => {
    let newSelectedIds
    if (checked) {
      newSelectedIds = [...selectedIds, tokenId]
    } else {
      newSelectedIds = selectedIds.filter(id => id !== tokenId)
    }
    onSelectionChange(newSelectedIds)
  }

  // 全选/取消全选
  const handleSelectAll = () => {
    if (selectedIds.length === tokens.length) {
      onSelectionChange([])
    } else {
      onSelectionChange(tokens.map(t => t.id))
    }
  }

  const isAllSelected = selectedIds.length === tokens.length && tokens.length > 0

  return (
    <div className="overflow-x-auto mt-4">
      <table className="w-full border-collapse bg-white shadow-sm rounded-lg">
        <thead>
          <tr className="bg-gray-100">
            <th className="p-3 text-left border border-gray-200 w-12">
              <input
                type="checkbox"
                checked={isAllSelected}
                onChange={handleSelectAll}
                className="h-4 w-4 text-blue-600 rounded focus:ring-blue-500"
              />
            </th>
            <th className="p-3 text-left border border-gray-200">厂商</th>
            <th className="p-3 text-left border border-gray-200">模型</th>
            <th className="p-3 text-left border border-gray-200">输入价格（每千token）</th>
            <th className="p-3 text-left border border-gray-200">输出价格（每千token）</th>
          </tr>
        </thead>
        <tbody>
          {tokens.map(token => {
            const isSelected = selectedIds.includes(token.id)
            const currencySymbol = token.currency === 'CNY' ? '¥' : '$'
            const displayVendor = vendorNames[token.vendor] || token.vendor

            return (
              <tr key={token.id} className={isSelected ? 'bg-blue-50' : 'hover:bg-gray-50'}>
                <td className="p-3 border border-gray-200 text-center">
                  <input
                    type="checkbox"
                    checked={isSelected}
                    onChange={(e) => handleCheckboxChange(token.id, e.target.checked)}
                    className="h-4 w-4 text-blue-600 rounded focus:ring-blue-500"
                  />
                </td>
                <td className="p-3 border border-gray-200 font-medium">
                  {displayVendor}
                </td>
                <td className="p-3 border border-gray-200">
                  <div className="font-medium">{token.model_name}</div>
                  {token.model_full_name !== token.model_name && (
                    <div className="text-sm text-gray-500">{token.model_full_name}</div>
                  )}
                </td>
                <td className="p-3 border border-gray-200">
                  <span className="font-semibold text-green-700">
                    {currencySymbol}{token.input_price_per_k.toFixed(4)}
                  </span>
                </td>
                <td className="p-3 border border-gray-200">
                  <span className="font-semibold text-green-700">
                    {currencySymbol}{token.output_price_per_k.toFixed(4)}
                  </span>
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
      {tokens.length === 0 && (
        <div className="text-center py-12 text-gray-500 bg-gray-50 rounded-lg mt-4">
          没有找到LLM模型数据
        </div>
      )}
      {selectedIds.length > 0 && (
        <div className="mt-3 text-sm text-gray-600">
          已选择 {selectedIds.length} 个模型用于对比
        </div>
      )}
    </div>
  )
}

export default LlmTokenTable
