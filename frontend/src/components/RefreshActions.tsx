import React from 'react'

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

interface RefreshActionsProps {
  onRefreshAll: () => void
  onRefreshCurrentService: () => void
  isRefreshing: boolean
  theme?: Theme
}

const RefreshActions: React.FC<RefreshActionsProps> = ({
  onRefreshAll,
  onRefreshCurrentService,
  isRefreshing,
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

  return (
    <div className={`${t.card} rounded-lg shadow p-4 mb-4 ${t.border} border`}>
      <div className="flex flex-wrap gap-3">
        <button
          onClick={onRefreshAll}
          disabled={isRefreshing}
          className={`px-4 py-2 rounded-md text-sm font-medium text-white transition-colors ${
            isRefreshing
              ? 'bg-gray-400 cursor-not-allowed'
              : 'bg-red-600 hover:bg-red-700'
          }`}
        >
          {isRefreshing ? '刷新中...' : '刷新全部'}
        </button>
        <button
          onClick={onRefreshCurrentService}
          disabled={isRefreshing}
          className={`px-4 py-2 rounded-md text-sm font-medium text-white transition-colors ${
            isRefreshing
              ? 'bg-gray-400 cursor-not-allowed'
              : 'bg-orange-600 hover:bg-orange-700'
          }`}
        >
          刷新当前服务
        </button>
      </div>
    </div>
  )
}

export default RefreshActions
