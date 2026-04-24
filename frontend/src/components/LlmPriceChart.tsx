import React from 'react'
import { Bar } from 'react-chartjs-2'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend,
} from 'chart.js'
import { LLMToken } from '../types'

ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend
)

interface LlmPriceChartProps {
  selectedTokens: LLMToken[]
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

const LlmPriceChart: React.FC<LlmPriceChartProps> = ({ selectedTokens }) => {
  if (selectedTokens.length === 0) {
    return (
      <div className="mt-6 p-8 text-center text-gray-500 bg-gray-50 rounded-lg">
        请在上方表格中选择至少一个模型进行价格对比
      </div>
    )
  }

  // 准备图表数据
  const labels = selectedTokens.map(token => {
    const vendor = vendorNames[token.vendor] || token.vendor
    return `${vendor}\n${token.model_name}`
  })

  const currency = selectedTokens[0].currency
  const currencySymbol = currency === 'CNY' ? '¥' : '$'

  const chartData = {
    labels,
    datasets: [
      {
        label: `输入价格 (每千token, ${currencySymbol})`,
        data: selectedTokens.map(token => token.input_price_per_k),
        backgroundColor: 'rgba(54, 162, 235, 0.7)',
        borderColor: 'rgba(54, 162, 235, 1)',
        borderWidth: 1
      },
      {
        label: `输出价格 (每千token, ${currencySymbol})`,
        data: selectedTokens.map(token => token.output_price_per_k),
        backgroundColor: 'rgba(255, 99, 132, 0.7)',
        borderColor: 'rgba(255, 99, 132, 1)',
        borderWidth: 1
      }
    ]
  }

  const options = {
    responsive: true,
    maintainAspectRatio: false,
    plugins: {
      legend: {
        position: 'top' as const,
      },
      title: {
        display: true,
        text: 'LLM Token价格对比'
      },
      tooltip: {
        callbacks: {
          label: function(context: any) {
            return `${context.dataset.label}: ${currencySymbol}${context.parsed.y.toFixed(4)}`
          }
        }
      }
    },
    scales: {
      y: {
        beginAtZero: true,
        title: {
          display: true,
          text: `价格 (${currencySymbol}/每千token)`
        }
      }
    }
  }

  // 显示详细价格信息卡片
  return (
    <div className="mt-6">
      <div className="bg-white p-4 shadow-sm rounded-lg">
        <div className="h-[400px]">
          <Bar data={chartData} options={options} />
        </div>
      </div>

      {/* 价格详情卡片 */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 mt-4">
        {selectedTokens.map(token => {
          const displayVendor = vendorNames[token.vendor] || token.vendor
          const tokenCurrency = token.currency === 'CNY' ? '¥' : '$'

          return (
            <div key={token.id} className="bg-white p-4 rounded-lg shadow-sm border border-gray-200">
              <h3 className="font-semibold text-lg mb-2">
                {displayVendor} - {token.model_name}
              </h3>
              {token.model_full_name !== token.model_name && (
                <div className="text-sm text-gray-500 mb-3">
                  {token.model_full_name}
                </div>
              )}
              <div className="text-sm space-y-2">
                <div className="flex justify-between">
                  <span className="text-gray-600">输入价格：</span>
                  <span className="font-medium text-blue-700">
                    {tokenCurrency}{token.input_price_per_k.toFixed(4)}/千tokens
                  </span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">输出价格：</span>
                  <span className="font-medium text-red-700">
                    {tokenCurrency}{token.output_price_per_k.toFixed(4)}/千tokens
                  </span>
                </div>
              </div>
            </div>
          )
        })}
      </div>
    </div>
  )
}

export default LlmPriceChart
