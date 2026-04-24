import React from 'react'

export type Category = 'infra' | 'database' | 'middleware' | 'security' | 'llm' | 'news'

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

interface HeaderProps {
  selectedCategory: Category
  onCategoryChange: (category: Category) => void
  theme?: Theme
}

const Header: React.FC<HeaderProps> = ({ selectedCategory, onCategoryChange, theme }) => {
  // 默认浅色主题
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
    <header className={`${t.card} ${t.border} border-b shadow-sm`}>
      <div className="max-w-7xl mx-auto px-4 py-4 sm:px-6 lg:px-8">
        <div className="flex justify-end">
          <div className={`flex flex-wrap space-x-1 rounded-lg ${t.header} p-1`}>
            <button
              className={`px-4 py-2 rounded-md text-sm font-medium transition-colors ${
                selectedCategory === 'infra'
                  ? `${t.card} ${t.text} shadow-sm`
                  : `${t.text} opacity-70 hover:opacity-100`
              }`}
              onClick={() => onCategoryChange('infra')}
            >
              云基础设施
            </button>
            <button
              className={`px-4 py-2 rounded-md text-sm font-medium transition-colors ${
                selectedCategory === 'database'
                  ? `${t.card} ${t.text} shadow-sm`
                  : `${t.text} opacity-70 hover:opacity-100`
              }`}
              onClick={() => onCategoryChange('database')}
            >
              数据库
            </button>
            <button
              className={`px-4 py-2 rounded-md text-sm font-medium transition-colors ${
                selectedCategory === 'middleware'
                  ? `${t.card} ${t.text} shadow-sm`
                  : `${t.text} opacity-70 hover:opacity-100`
              }`}
              onClick={() => onCategoryChange('middleware')}
            >
              中间件
            </button>
            <button
              className={`px-4 py-2 rounded-md text-sm font-medium transition-colors ${
                selectedCategory === 'security'
                  ? `${t.card} ${t.text} shadow-sm`
                  : `${t.text} opacity-70 hover:opacity-100`
              }`}
              onClick={() => onCategoryChange('security')}
            >
              安全
            </button>
            <button
              className={`px-4 py-2 rounded-md text-sm font-medium transition-colors ${
                selectedCategory === 'llm'
                  ? `${t.card} ${t.text} shadow-sm`
                  : `${t.text} opacity-70 hover:opacity-100`
              }`}
              onClick={() => onCategoryChange('llm')}
            >
              LLM Tokens
            </button>
            <button
              className={`px-4 py-2 rounded-md text-sm font-medium transition-colors ${
                selectedCategory === 'news'
                  ? `${t.card} ${t.text} shadow-sm`
                  : `${t.text} opacity-70 hover:opacity-100`
              }`}
              onClick={() => onCategoryChange('news')}
            >
              每日资讯
            </button>
          </div>
        </div>
      </div>
    </header>
  )
}

export default Header
