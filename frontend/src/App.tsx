import { useState, useEffect, useCallback } from 'react'
import { getConfig, compare, refresh, getNews } from './api/client'
import Header from './components/Header'
import ServiceSelector from './components/ServiceSelector'
import VendorFilterPanel from './components/VendorFilterPanel'
import ProductTable from './components/ProductTable'
import BlockStorageTable from './components/BlockStorageTable'
import ObjectStorageTable from './components/ObjectStorageTable'
import PriceChart from './components/PriceChart'
import LlmTokenTable from './components/LlmTokenTable'
import LlmPriceChart from './components/LlmPriceChart'
import RefreshActions from './components/RefreshActions'
import NewsTable from './components/NewsTable'
import { ConfigResponse, ComputeInstance, BlockStorage, ObjectStorage, LLMToken } from './types'

// 主题配置
const themes = {
  light: {
    name: '浅色',
    bg: 'bg-gray-50',
    card: 'bg-white',
    header: 'bg-gray-100',
    text: 'text-gray-800',
    accent: 'bg-blue-600',
    border: 'border-gray-200',
    hover: 'hover:bg-gray-100',
  },
  dark: {
    name: '黑色',
    bg: 'bg-gray-900',
    card: 'bg-gray-800',
    header: 'bg-gray-700',
    text: 'text-white',
    accent: 'bg-blue-500',
    border: 'border-gray-600',
    hover: 'hover:bg-gray-700',
  },
  gray: {
    name: '灰色',
    bg: 'bg-stone-200',
    card: 'bg-stone-100',
    header: 'bg-stone-300',
    text: 'text-stone-900',
    accent: 'bg-stone-600',
    border: 'border-stone-400',
    hover: 'hover:bg-stone-300',
  },
  green: {
    name: '护眼绿',
    bg: 'bg-emerald-50',
    card: 'bg-emerald-100',
    header: 'bg-emerald-200',
    text: 'text-emerald-900',
    accent: 'bg-emerald-600',
    border: 'border-emerald-300',
    hover: 'hover:bg-emerald-200',
  },
}

type ThemeKey = keyof typeof themes

type Category = 'infra' | 'database' | 'middleware' | 'security' | 'llm' | 'news'

function App() {
  const [config, setConfig] = useState<ConfigResponse | null>(null)
  const [theme, setTheme] = useState<ThemeKey>('gray')
  const [selectedCategory, setSelectedCategory] = useState<Category>('infra')
  const [selectedService, setSelectedService] = useState<string>('compute')
  const [selectedRegions, setSelectedRegions] = useState<Record<string, string[]>>({})
  const [selectedSeries, setSelectedSeries] = useState<Record<string, string[]>>({})
  const [selectedTypes, setSelectedTypes] = useState<Record<string, string[]>>({}) // 新增：类型筛选 CPU/GPU
  const [selectedForCompare, setSelectedForCompare] = useState<Record<string, ComputeInstance | null>>({})
  const [productResults, setProductResults] = useState<{
    compute: ComputeInstance[]
    block_storage: BlockStorage[]
    object_storage: ObjectStorage[]
    llm_tokens: LLMToken[]
  }>({
    compute: [],
    block_storage: [],
    object_storage: [],
    llm_tokens: [],
  })
  const [llmSelectedIds, setLlmSelectedIds] = useState<number[]>([])
  const [isRefreshing, setIsRefreshing] = useState(false)
  // ✅ 按厂商区分刷新状态，避免看起来一起刷新
  const [isVendorRefreshing, setIsVendorRefreshing] = useState<Record<string, boolean>>({
    huawei: false,
    alibaba: false,
    aws: false,
  })

  const currentTheme = themes[theme]

  // 页面加载时获取配置
  useEffect(() => {
    async function loadConfig() {
      const res = await getConfig()
      setConfig(res)

      // 初始化状态：给每个厂商设置空数组
      const initialRegions: Record<string, string[]> = {}
      const initialSeries: Record<string, string[]> = {}
      const initialTypes: Record<string, string[]> = {}
      res.vendors.forEach(vendor => {
        initialRegions[vendor.id] = []
        initialSeries[vendor.id] = []
        initialTypes[vendor.id] = []
      })
      setSelectedRegions(initialRegions)
      setSelectedSeries(initialSeries)
      setSelectedTypes(initialTypes)
      setSelectedForCompare({})

      // 默认选择第一个服务
      if (res.infra_services.length > 0) {
        setSelectedService(res.infra_services[0].id)
      }
    }
    loadConfig()
  }, [])

  // ✅ 查询产品数据（移到 useEffect 外面，让刷新函数也能调用）
  const fetchProducts = useCallback(async () => {
    if (!config || selectedCategory !== 'infra') return

    // 构造后端期望的格式：{ filters: [...] } 
    // 每个厂商一个filter，带上所有选中的region和series
    const filters = []
    for (const vendor of config.vendors) {
      const selectedVendorId = vendor.id;
      const regions = selectedRegions[selectedVendorId] || [];
      const series = selectedSeries[selectedVendorId] || [];
      const types = selectedTypes[selectedVendorId] || [];
      
      // 每个厂商生成一个filter，包含所有选中区域、系列、类型
      // 如果没有选中任何筛选条件，不指定筛选条件返回该厂商所有结果
      const filter: any = {
        vendor: selectedVendorId,
        service_type: selectedService,
      };
      
      // 生成所有筛选组合：每个区域 + 每个系列 + 每个类型的笛卡尔积
      // 如果没有选中任何筛选条件，返回该厂商所有结果
      const hasRegion = regions.length > 0;
      const hasSeries = series.length > 0;
      const hasType = types.length > 0;

      if (!hasRegion && !hasSeries && !hasType) {
        filters.push(filter);
      } else {
        // 构造所有组合
        const regionList = hasRegion ? regions : [''];
        const seriesList = hasSeries ? series : [''];
        const typeList = hasType ? types : [''];

        regionList.forEach(region => {
          seriesList.forEach(s => {
            typeList.forEach(t => {
              const newFilter = { ...filter };
              if (region) newFilter.region = region;
              if (s) newFilter.series = s;
              if (t) newFilter.type = t;
              filters.push(newFilter);
            });
          });
        });
      }
    }
    
    const results = await compare({
      filters,
    });
    
    // 整理结果
    const grouped: {
      compute: ComputeInstance[];
      block_storage: BlockStorage[];
      object_storage: ObjectStorage[];
      llm_tokens: LLMToken[];
    } = {
      compute: [],
      block_storage: [],
      object_storage: [],
      llm_tokens: [],
    };
    
    // results.results 包含所有匹配的产品
    // 去重：相同厂商+实例类型只保留一个（避免多区域查询导致重复）
    // 同时按 vCPU 数量排序，方便对比
    const seenCompute = new Set<string>();
    const seenBlockStorage = new Set<string>();
    const seenObjectStorage = new Set<string>();
    
    if (results.results) {
      results.results.forEach((item: any) => {
        if (selectedService === 'compute') {
          const computeItem = item as ComputeInstance;
          const key = `${computeItem.vendor}-${computeItem.instance_type}`;
          if (!seenCompute.has(key)) {
            seenCompute.add(key);
            grouped.compute.push(computeItem);
          }
        } else if (selectedService === 'block_storage') {
          const blockItem = item as BlockStorage;
          const key = `${blockItem.vendor}-${blockItem.series}`;
          if (!seenBlockStorage.has(key)) {
            seenBlockStorage.add(key);
            grouped.block_storage.push(blockItem);
          }
        } else if (selectedService === 'object_storage') {
          const objItem = item as ObjectStorage;
          const key = `${objItem.vendor}-${objItem.storage_class}`;
          if (!seenObjectStorage.has(key)) {
            seenObjectStorage.add(key);
            grouped.object_storage.push(objItem);
          }
        }
      });
    }
    
    // 按 vCPU 数量排序
    grouped.compute.sort((a, b) => a.vcpus - b.vcpus);
    
    setProductResults(grouped);
    // ✅ 重要：筛选条件变化后清空所有选中状态，确保默认不选中任何产品
    // 由用户自行选择要对比的产品
    setSelectedForCompare({});
  }, [config, selectedCategory, selectedService, selectedRegions, selectedSeries, selectedTypes])

  // 当筛选条件变化时，自动查询
  useEffect(() => {
    // 防抖：避免频繁请求
    const timer = setTimeout(() => {
      fetchProducts()
    }, 300)

    return () => clearTimeout(timer)
  }, [selectedService, selectedRegions, selectedSeries, selectedTypes, selectedCategory, config, fetchProducts])

  // LLM 也需要查询
  useEffect(() => {
    if (!config || selectedCategory !== 'llm') return

    async function fetchLlmTokens() {
      // 构造后端期望的格式
      const filters = [{
        service_type: 'llm_token',
      }]
      const results = await compare({
        filters,
      })
      // 整理结果
      const grouped = {
        compute: [],
        block_storage: [],
        object_storage: [],
        llm_tokens: results.results as LLMToken[],
      }
      setProductResults(grouped)
    }

    fetchLlmTokens()
  }, [selectedCategory, config])

  // 处理区域选择变化
  const handleRegionChange = (vendorId: string, regionId: string, checked: boolean) => {
    setSelectedRegions(prev => {
      const current = prev[vendorId] || []
      if (checked) {
        return {
          ...prev,
          [vendorId]: [...current, regionId],
        }
      } else {
        return {
          ...prev,
          [vendorId]: current.filter(r => r !== regionId),
        }
      }
    })
  }

  // 处理系列选择变化
  const handleSeriesChange = (vendorId: string, series: string, checked: boolean) => {
    setSelectedSeries(prev => {
      const current = prev[vendorId] || []
      if (checked) {
        return {
          ...prev,
          [vendorId]: [...current, series],
        }
      } else {
        return {
          ...prev,
          [vendorId]: current.filter(s => s !== series),
        }
      }
    })
  }

  // 处理类型选择变化 CPU/GPU
  const handleTypeChange = (vendorId: string, type: string, checked: boolean) => {
    setSelectedTypes(prev => {
      const current = prev[vendorId] || []
      if (checked) {
        return {
          ...prev,
          [vendorId]: [...current, type],
        }
      } else {
        return {
          ...prev,
          [vendorId]: current.filter(t => t !== type),
        }
      }
    })
  }

  // 处理对比选择变化
  const handleCompareSelectionChange = (productKey: string, product: ComputeInstance | null) => {
    setSelectedForCompare(prev => {
      const newState = { ...prev }
      if (product) {
        newState[productKey] = product
      } else {
        delete newState[productKey]
      }
      return newState
    })
  }

  // 刷新操作
  const handleRefreshAll = async () => {
    try {
      setIsRefreshing(true)
      await refresh({})
      alert('刷新完成')
      // 刷新后重新加载数据
      await fetchProducts()
    } catch (err) {
      console.error('刷新失败', err)
      alert('刷新失败: ' + (err as Error).message)
    } finally {
      setIsRefreshing(false)
    }
  }

  const handleRefreshCurrentService = async () => {
    try {
      setIsRefreshing(true)
      await refresh({ serviceType: selectedService })
      alert('刷新完成')
      // 刷新后重新加载数据
      await fetchProducts()
    } catch (err) {
      console.error('刷新失败', err)
      alert('刷新失败: ' + (err as Error).message)
    } finally {
      setIsRefreshing(false)
    }
  }

  const handleRefreshVendor = async (vendorId: string) => {
    try {
      setIsVendorRefreshing(prev => ({ ...prev, [vendorId]: true }))
      // ✅ 只传 vendor，不传 serviceType
      // 每个 scraper 自己知道要抓取什么服务类型（TargetService='all'）
      await refresh({ vendor: vendorId })
      alert('刷新完成')
      // 刷新后重新加载数据
      await fetchProducts()
    } catch (err) {
      console.error('刷新失败', err)
      alert('刷新失败: ' + (err as Error).message)
    } finally {
      setIsVendorRefreshing(prev => ({ ...prev, [vendorId]: false }))
    }
  }

  // 获取选中的LLM tokens
  const getSelectedLlmTokens = (): LLMToken[] => {
    return productResults.llm_tokens.filter(token => llmSelectedIds.includes(token.id))
  }

  return (
    <div className={`min-h-screen ${currentTheme.bg}`}>
      {/* 主题切换按钮 */}
      <div className={`${currentTheme.card} ${currentTheme.border} border-b shadow-sm sticky top-0 z-50`}>
        <div className="container mx-auto px-4 py-3 flex justify-between items-center">
          <h1 className={`text-xl font-bold ${currentTheme.text}`}>云服务器价格对比系统</h1>
          <div className="flex gap-2">
            {Object.entries(themes).map(([key, value]) => (
              <button
                key={key}
                onClick={() => setTheme(key as ThemeKey)}
                className={`px-3 py-1.5 rounded-lg text-sm font-medium transition-all ${
                  theme === key
                    ? `${currentTheme.accent} text-white shadow-md`
                    : `bg-gray-200 text-gray-700 hover:bg-gray-300`
                }`}
              >
                {value.name}
              </button>
            ))}
          </div>
        </div>
      </div>
      <Header selectedCategory={selectedCategory} onCategoryChange={setSelectedCategory} theme={currentTheme} />
      <div className="container mx-auto px-4 py-6" style={{ color: theme === 'dark' ? '#f3f4f6' : undefined }}>
        {selectedCategory === 'infra' && config && (
          <>
            <div className="mb-6">
              <ServiceSelector
                services={config.infra_services}
                selectedService={selectedService}
                onServiceChange={setSelectedService}
                theme={currentTheme}
              />
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4 mb-6">
              {config.vendors.map(vendor => {
                // 转换 region 格式：{id, name_cn} -> {id, name}
                const regions = (config.regions_by_vendor[vendor.id] || []).map(r => ({
                  id: r.id,
                  name: r.name_cn
                }))
                // 收集所有系列：合并所有区域的系列
                const allSeries: string[] = []
                const seriesMap = config.series_by_vendor_region[vendor.id] || {}
                Object.values(seriesMap).forEach(sList => {
                  if (sList) {
                    allSeries.push(...sList)
                  }
                })
                // 去重
                let uniqueSeries = Array.from(new Set(allSeries))
                
                // ✅ 类型-系列联动过滤：如果选择了类型，只显示该类型下的系列
                // 使用后端返回的准确类型-系列映射关系，而不是关键字猜测
                const currentVendorTypes = selectedTypes[vendor.id] || []
                if (currentVendorTypes.length > 0 && config.type_series_by_vendor && config.type_series_by_vendor[vendor.id]) {
                  const typeSeriesMap = config.type_series_by_vendor[vendor.id]
                  const filteredSeriesSet = new Set<string>()
                  
                  currentVendorTypes.forEach(type => {
                    const seriesOfType = typeSeriesMap[type] || []
                    seriesOfType.forEach(s => filteredSeriesSet.add(s))
                  })
                  
                  uniqueSeries = uniqueSeries.filter(s => filteredSeriesSet.has(s))
                }
                
                return (
                  <VendorFilterPanel
                    key={vendor.id}
                    vendorId={vendor.id}
                    vendorName={vendor.name}
                    regions={regions}
                    series={selectedService === 'compute' ? uniqueSeries : []}
                    selectedRegions={selectedRegions[vendor.id] || []}
                    selectedSeries={selectedService === 'compute' ? selectedSeries[vendor.id] || [] : []}
                    selectedTypes={selectedService === 'compute' ? selectedTypes[vendor.id] || [] : []}
                    onRegionChange={handleRegionChange}
                    onSeriesChange={handleSeriesChange}
                    onTypeChange={handleTypeChange}
                    onRefresh={handleRefreshVendor}
                    isRefreshing={isVendorRefreshing[vendor.id]}
                    theme={currentTheme}
                  />
                )
              })}
            </div>
            <RefreshActions
              onRefreshAll={handleRefreshAll}
              onRefreshCurrentService={handleRefreshCurrentService}
              isRefreshing={isRefreshing}
              theme={currentTheme}
            />
            {selectedService === 'compute' && (
              <>
                <ProductTable
                  products={productResults.compute}
                  selectedForCompare={selectedForCompare}
                  onSelectionChange={handleCompareSelectionChange}
                  theme={currentTheme}
                />
                <PriceChart selectedForCompare={selectedForCompare} />
              </>
            )}
            {selectedService === 'block_storage' && (
              <BlockStorageTable products={productResults.block_storage} />
            )}
            {selectedService === 'object_storage' && (
              <ObjectStorageTable products={productResults.object_storage} />
            )}
          </>
        )}
        {selectedCategory === 'llm' && (
          <>
            <LlmTokenTable
              tokens={productResults.llm_tokens}
              selectedIds={llmSelectedIds}
              onSelectionChange={setLlmSelectedIds}
            />
            <LlmPriceChart selectedTokens={getSelectedLlmTokens()} />
          </>
        )}
        {selectedCategory === 'database' && (
          <div className="bg-white rounded-lg shadow p-8 text-center">
            <div className="text-4xl mb-4">🗄️</div>
            <h2 className="text-xl font-medium text-gray-800 mb-2">数据库价格对比</h2>
            <p className="text-gray-500">功能开发中，敬请期待...</p>
            <p className="text-sm text-gray-400 mt-2">支持 MySQL、PostgreSQL、MongoDB、Redis 等主流数据库的价格对比</p>
          </div>
        )}
        {selectedCategory === 'middleware' && (
          <div className="bg-white rounded-lg shadow p-8 text-center">
            <div className="text-4xl mb-4">🔌</div>
            <h2 className="text-xl font-medium text-gray-800 mb-2">中间件价格对比</h2>
            <p className="text-gray-500">功能开发中，敬请期待...</p>
            <p className="text-sm text-gray-400 mt-2">支持消息队列、API网关、负载均衡等中间件产品的价格对比</p>
          </div>
        )}
        {selectedCategory === 'security' && (
          <div className="bg-white rounded-lg shadow p-8 text-center">
            <div className="text-4xl mb-4">🛡️</div>
            <h2 className="text-xl font-medium text-gray-800 mb-2">安全产品价格对比</h2>
            <p className="text-gray-500">功能开发中，敬请期待...</p>
            <p className="text-sm text-gray-400 mt-2">支持 WAF、DDoS防护、防火墙等安全产品的价格对比</p>
          </div>
        )}
        {selectedCategory === 'news' && (
          <NewsTable />
        )}
        {!config && selectedCategory === 'infra' && (
          <div className="text-center py-12 text-gray-500">
            加载配置中...
          </div>
        )}
      </div>
    </div>
  )
}

export default App
