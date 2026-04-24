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
import { ComputeInstance } from '../types'

ChartJS.register(
  CategoryScale,
  LinearScale,
  BarElement,
  Title,
  Tooltip,
  Legend
)

interface PriceChartProps {
  selectedForCompare: Record<string, ComputeInstance | null>
}

const vendorNames: Record<string, string> = {
  huawei: '华为云',
  alibaba: '阿里云',
  aws: 'AWS'
}

const priceTypes = [
  { key: 'hourly_price', label: '按需 (元/小时)', index: 0 },
  { key: 'monthly_price', label: '包月 (元/月)', index: 1 },
  { key: 'one_year_price', label: '1年 (元/年)', index: 2 },
  { key: 'three_year_price', label: '3年 (元/3年)', index: 3 },
]

const PriceChart: React.FC<PriceChartProps> = ({ selectedForCompare }) => {
  // 获取已选择的产品
  const selectedProducts = Object.entries(selectedForCompare).filter(
    ([_, product]) => product !== null
  ) as [string, ComputeInstance][]

  if (selectedProducts.length === 0) {
    return (
      <div className="mt-6 p-8 text-center text-gray-500 bg-gray-50 rounded-lg">
        请在上方表格中选择至少一个规格进行价格对比
      </div>
    )
  }

  // 准备图表数据 - key格式是 vendor-instancetype-region-id
  const labels = selectedProducts.map(([key, product]) => `${vendorNames[key.split('-')[0]]} - ${product.instance_type}`)
  const datasets = priceTypes.map(priceType => ({
    label: priceType.label,
    data: selectedProducts.map(([_, product]) => product[priceType.key as keyof ComputeInstance] as number),
    backgroundColor: [
      'rgba(54, 162, 235, 0.7)',
      'rgba(75, 192, 192, 0.7)',
      'rgba(255, 159, 64, 0.7)',
      'rgba(153, 102, 255, 0.7)',
    ][priceType.index],
    borderColor: [
      'rgba(54, 162, 235, 1)',
      'rgba(75, 192, 192, 1)',
      'rgba(255, 159, 64, 1)',
      'rgba(153, 102, 255, 1)',
    ][priceType.index],
    borderWidth: 1
  }))

  const chartData = {
    labels,
    datasets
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
        text: '云实例价格对比'
      }
    },
    scales: {
      y: {
        beginAtZero: true,
        title: {
          display: true,
          text: '价格 (元)'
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
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mt-4">
        {selectedProducts.map(([key, product], index) => (
          <div key={`${key}-${product.id}-${index}`} className="bg-white p-4 rounded-lg shadow-sm border border-gray-200">
            <h3 className="font-semibold text-lg mb-2">
              {vendorNames[key.split('-')[0]]} - {product.instance_type}
            </h3>
            <div className="text-sm space-y-2">
              <div className="flex justify-between">
                <span className="text-gray-600">规格：</span>
                <span>{product.vcpus} vCPUs / {product.memory_gb} GB</span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-600">按需：</span>
                <span className="font-medium">¥{product.hourly_price.toFixed(3)}/小时</span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-600">包月：</span>
                <span className="font-medium">¥{product.monthly_price.toFixed(2)}/月</span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-600">1年：</span>
                <span className="font-medium">¥{product.one_year_price.toFixed(2)}/年</span>
              </div>
              <div className="flex justify-between">
                <span className="text-gray-600">3年：</span>
                <span className="font-medium">¥{product.three_year_price.toFixed(2)}/3年</span>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}

export default PriceChart
