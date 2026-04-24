# 云价格对比系统 完整实现计划

> **For implementer:** Use TDD throughout. Write failing test first. Watch it fail. Then implement.

**Goal:** 重新开发一个完整的云价格对比系统，支持华为云、阿里云、AWS三家云厂商所有公开定价服务的抓取、存储和对比，同时支持多家LLM厂商Token价格对比。支持增量刷新，可只刷新部分厂商或部分服务。

**Architecture:** 采用前后端分离架构，Go语言后端提供RESTful API，使用Gin框架，SQLite数据库存储数据（纯Go sqlite，不需要CGO）；React + TypeScript + Vite前端，使用Tailwind CSS样式，响应式布局。数据抓取采用异步后台爬取，失败不影响启动。

**Tech Stack:**
- 后端：Go 1.21+, Gin, glebarez/sqlite (纯Go SQLite)
- 前端：React 18+, TypeScript, Vite, Tailwind CSS, Chart.js (柱状图)
- 数据抓取：Go原生http + goquery 解析HTML

---

## 目录结构设计

```
cloud-price-compare/
├── backend/                 # Go后端代码
│   ├── main.go             # 入口文件
│   ├── go.mod              # Go依赖管理
│   ├── models/             # 数据模型
│   │   ├── compute.go      # 弹性计算实例模型
│   │   ├── block_storage.go# 块存储模型
│   │   ├── object_storage.go # 对象存储模型
│   │   ├── database.go    # 数据库初始化
│   │   └── llm_token.go   # LLM Token定价模型
│   ├── handlers/           # API处理器
│   │   ├── config.go       # 获取配置信息（服务类型、厂商等）
│   │   ├── product.go      # 查询产品数据
│   │   ├── compare.go      # 对比查询
│   │   └── refresh.go      # 刷新数据（支持全量/增量）
│   └── scrapers/           # 数据抓取
│       ├── base.go         # 基础抓取接口
│       ├── huawei_scraper.go # 华为云抓取
│       ├── alibaba_scraper.go # 阿里云抓取
│       ├── aws_scraper.go  # AWS抓取
│       └── llm_scraper.go  # LLM Token价格抓取
├── frontend/               # React前端
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   ├── index.html
│   ├── src/
│   │   ├── main.tsx        # 入口
│   │   ├── App.tsx         # 主应用组件
│   │   ├── types.ts        # TypeScript类型定义
│   │   ├── api/
│   │   │   └── client.ts   # API客户端
│   │   ├── components/
│   │   │   ├── Header.tsx          # 顶部导航（云基础设施/LLM Tokens）
│   │   │   ├── ServiceSelector.tsx # 云服务类型选择
│   │   │   ├── VendorFilterPanel.tsx # 每家厂商筛选面板（区域+系列）
│   │   │   ├── ProductTable.tsx    # 产品规格表格（三列布局）
│   │   │   ├── PriceChart.tsx      # 价格对比柱状图
│   │   │   ├── LlmTokenTable.tsx   # LLM Token表格
│   │   │   ├── LlmPriceChart.tsx   # LLM价格柱状图
│   │   │   └── RefreshActions.tsx  # 刷新操作按钮（全量/增量）
│   │   └── utils/
│   │       └── format.ts   # 格式化工具
├── data/                   # SQLite数据库文件（gitignore）
├── start.bat               # Windows一键启动脚本
└── docs/
    └── plans/              # 设计文档
```

---

## 任务1：项目初始化 - 后端

**Files:**
- Create: `cloud-price-compare/backend/go.mod`
- Create: `cloud-price-compare/backend/main.go`
- Create: `cloud-price-compare/backend/models/database.go`

**Step 1: 初始化Go模块**
```go
module cloud-price-compare/backend

go 1.21

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/glebarez/sqlite v1.8.0
	gorm.io/gorm v1.25.5
	gorm.io/driver/sqlite v1.5.4
	github.com/PuerkitoBio/goquery v1.8.1
)
```

**Step 2: 创建main.go - 服务器启动**
- 监听 0.0.0.0:8080
- 配置CORS允许前端访问
- 注册所有API路由
- 异步启动数据抓取
- 输出启动日志

**Step 3: 创建数据库连接和自动迁移**
- 使用 glebare/sqlite 纯Go实现，不需要CGO
- 自动创建所有表

**Step 4: 测试编译**
```bash
cd backend && go build -o ../cloud-price-compare.exe .
```
Expected: 编译成功，无错误

**Step 5: Commit**
```bash
git add . && git commit -m "init: initialize backend project structure"
```

---

## 任务2：创建数据模型

**Files:**
- Create: `cloud-price-compare/backend/models/compute.go`
- Create: `cloud-price-compare/backend/models/block_storage.go`
- Create: `cloud-price-compare/backend/models/object_storage.go`
- Create: `cloud-price-compare/backend/models/llm_token.go`

**ComputeInstance 弹性计算模型:**
```go
package models

import "time"

type ComputeInstance struct {
	ID             uint      `gorm:"primaryKey"`
	Vendor         string    `json:"vendor"` // huawei, alibaba, aws
	Region         string    `json:"region"` // 内部代码
	RegionNameCN   string    `json:"region_name_cn"` // 中文名称
	Series         string    `json:"series"` // C9, C7, etc.
	InstanceType   string    `json:"instance_type"`
	VCPUs          int       `json:"vcpus"`
	MemoryGB       float64   `json:"memory_gb"`
	NetworkGBP     int       `json:"network_bandwidth_gbps"`
	HourlyPrice    float64   `json:"hourly_price"` // 按需价格 元/小时 或 美元/小时
	MonthlyPrice   float64   `json:"monthly_price"` // 包月价格 元/月 或 美元/月
	OneYearPrice   float64   `json:"one_year_price"` // 包年 1年
	ThreeYearPrice float64   `json:"three_year_price"` // 包年 3年
	CreatedAt      time.Time `json:"created_at"`
}
```

**BlockStorage 块存储模型:**
```go
package models

import "time"

type BlockStorage struct {
	ID                uint      `gorm:"primaryKey"`
	Vendor            string    `json:"vendor"`
	Region            string    `json:"region"`
	RegionNameCN      string    `json:"region_name_cn"`
	VolumeType        string    `json:"volume_type"` // 通用型SSD, 超高IOSSD, etc.
	Series            string    `json:"series"`
	PricePerGBMonthly float64   `json:"price_per_gb_monthly"` // 每GB每月价格
	CreatedAt         time.Time `json:"created_at"`
}
```

**ObjectStorage 对象存储模型:**
```go
package models

import "time"

type ObjectStorage struct {
	ID                uint      `gorm:"primaryKey"`
	Vendor            string    `json:"vendor"`
	Region            string    `json:"region"`
	RegionNameCN      string    `json:"region_name_cn"`
	StorageClass      string    `json:"storage_class"` // 标准存储, 低频存储, 归档
	PricePerGBMonthly float64   `json:"price_per_gb_monthly"`
	RequestPricePerK  float64   `json:"request_price_per_k"` // 每千次请求价格
	CreatedAt         time.Time `json:"created_at"`
}
```

**LLMToken LLM Token定价模型:**
```go
package models

import "time"

type LLMToken struct {
	ID             uint      `gorm:"primaryKey"`
	Vendor         string    `json:"vendor"` // openai, anthropic, baidu, aliyun, etc.
	ModelName      string    `json:"model_name"`
	ModelFullName  string    `json:"model_full_name"`
	InputPricePerK  float64   `json:"input_price_per_k"` // 每千输入token价格
	OutputPricePerK float64   `json:"output_price_per_k"` // 每千输出token价格
	Currency        string    `json:"currency"` // USD, CNY
	CreatedAt      time.Time `json:"created_at"`
}
```

**Step 4: 在 database.go 中注册自动迁移**

**Step 5: 测试编译**
```bash
cd backend && go build -o ../cloud-price-compare.exe .
```
Expected: 编译成功

**Step 6: Commit**
```bash
git add . && git commit -m "feat: add all data models"
```

---

## 任务3：创建后端API处理器

**Files:**
- Create: `cloud-price-compare/backend/handlers/config.go`
- Create: `cloud-price-compare/backend/handlers/product.go`
- Create: `cloud-price-compare/backend/handlers/compare.go`
- Create: `cloud-price-compare/backend/handlers/refresh.go`

**Config API GET `/api/config`**
- 返回：
  - 云基础设施服务列表 [{id, name}]
  - LLM 分类
  - 三家厂商 [{id, name}]
  - 按厂商分组的所有可用区域和系列（用于前端筛选）

**Compare API POST `/api/compare`**
- 根据筛选条件（厂商、区域、系列、服务类型）查询匹配的产品
- 返回结构化数据给前端

**Refresh API POST `/api/refresh`**
- 请求格式: `{"vendor": null, "serviceType": null}`
- 如果 `vendor` 不为空 → 只清空该厂商数据重新抓取
- 如果 `serviceType` 不为空 → 只清空该服务类型重新抓取
- 如果都为空 → 清空全部重新抓取
- 支持增量刷新，节省时间，不用每次全量重新抓
- 返回成功响应

**Step 3: 测试编译**
```bash
cd backend && go build -o ../cloud-price-compare.exe .
```

**Step 4: Commit**
```bash
git add . && git commit -m "feat: add backend API handlers"
```

---

## 任务4：创建数据抓取器 - 基础接口和华为云

**Files:**
- Create: `cloud-price-compare/backend/scrapers/base.go`
- Create: `cloud-price-compare/backend/scrapers/huawei_scraper.go`
- Create: `cloud-price-compare/backend/scrapers/manager.go`

**Base scraper interface:**
```go
package scrapers

import "cloud-price-compare/backend/database"

type Scraper interface {
	Scrape() error
	Name() string
	TargetService() string // 返回目标服务类型
}
```

**Manager:**
- 管理所有scraper
- 根据刷新参数选择调用哪些scraper
- 保存到数据库

**HuaweiScraper:**
- 从华为云定价页面抓取
- 计算 -> 所有区域 -> 所有系列 -> 所有规格
- 保存到数据库

**Step 4: 测试编译**
```bash
cd backend && go build -o ../cloud-price-compare.exe .
```

**Step 5: Commit**
```bash
git add . && git commit -m "feat: add scraper base and huawei scraper"
```

---

## 任务5：创建阿里云和AWS抓取器

**Files:**
- Create: `cloud-price-compare/backend/scrapers/alibaba_scraper.go`
- Create: `cloud-price-compare/backend/scrapers/aws_scraper.go`
- Create: `cloud-price-compare/backend/scrapers/llm_scraper.go`

**AlibabaScraper:**
- 从阿里云价格详情页抓取
- 同样结构保存

**AWSScraper:**
- 从AWS价格计算器抓取中国区价格

**LLMScraper:**
- 抓取各大厂商公开Token定价页面
- 如果无法抓取则预填充已知价格

**Step 3: 测试编译**
```bash
cd backend && go build -o ../cloud-price-compare.exe .
```

**Step 4: Commit**
```bash
git add . && git commit -m "feat: add alibaba aws and llm scrapers"
```

---

## 任务6：前端项目初始化

**Files:**
- Create: `cloud-price-compare/frontend/package.json`
- Create: `cloud-price-compare/frontend/vite.config.ts`
- Create: `cloud-price-compare/frontend/tsconfig.json`
- Create: `cloud-price-compare/frontend/index.html`
- Create: `cloud-price-compare/frontend/src/main.tsx`
- Create: `cloud-price-compare/frontend/src/types.ts`
- Create: `cloud-price-compare/frontend/src/api/client.ts`

**依赖:**
- react + react-dom + typescript + vite
- axios + chart.js + react-chartjs-2
- tailwindcss + postcss + autoprefixer

**Step 2: 安装依赖**
```bash
cd frontend && npm install
```

**Step 3: 测试启动开发服务器**
```bash
npm run dev
```
Expected: 启动成功在 5173 端口

**Step 4: Commit**
```bash
git add . && git commit -m "init: initialize frontend project"
```

---

## 任务7：前端基础组件

**Files:**
- Create: `cloud-price-compare/frontend/src/components/Header.tsx`
- Create: `cloud-price-compare/frontend/src/components/ServiceSelector.tsx`
- Create: `cloud-price-compare/frontend/src/components/VendorFilterPanel.tsx`
- Create: `cloud-price-compare/frontend/src/components/RefreshActions.tsx`
- Create: `cloud-price-compare/frontend/src/utils/format.ts`

**Header:** 顶部大分类切换（云基础设施 | LLM Tokens）
**ServiceSelector:** 云服务类型选择（计算 | 块存储 | 对象存储 | 数据库 | CDN...）
**VendorFilterPanel:** 每家厂商面板，区域多选 + 系列多选
**RefreshActions:** 三个刷新按钮（刷新全部 / 刷新当前服务 / 刷新选中厂商）

**Step 2: 编译测试**
```bash
cd frontend && npm run build
```
Expected: 编译成功

**Step 3: Commit**
```bash
git add . && git commit -m "feat: add basic frontend components"
```

---

## 任务8：云基础设施表格和图表组件

**Files:**
- Create: `cloud-price-compare/frontend/src/components/ProductTable.tsx`
- Create: `cloud-price-compare/frontend/src/components/PriceChart.tsx`

**ProductTable:**
- 三列布局（华为云 | 阿里云 | AWS）
- 每行一个规格，带复选框
- **每家厂商限制只能勾选一个**用于图表对比
- 点击规格名称展开查看详细参数

**PriceChart:**
- 柱状图对比已选规格的四种价格（按需 | 包月 | 1年 | 3年）

**Step 2: 编译测试**
```bash
cd frontend && npm run build
```

**Step 3: Commit**
```bash
git add . && git commit -m "feat: add product table and price chart"
```

---

## 任务9：LLM Tokens 组件

**Files:**
- Create: `cloud-price-compare/frontend/src/components/LlmTokenTable.tsx`
- Create: `cloud-price-compare/frontend/src/components/LlmPriceChart.tsx`

**LlmTokenTable:**
- 表格展示：厂商 | 模型 | 输入价格 | 输出价格
- 支持多选模型

**LlmPriceChart:**
- 分别展示输入价格和输出价格柱状图对比

**Step 2: 编译测试**
```bash
cd frontend && npm run build
```

**Step 3: Commit**
```bash
git add . && git commit -m "feat: add llm token table and chart"
```

---

## 任务10：主应用 App.tsx 整合

**Files:**
- Modify: `cloud-price-compare/frontend/src/App.tsx`

**整体状态管理:**
- selectedCategory: 'infra' | 'llm'
- selectedService: 计算 | 块存储...
- selectedRegions: Record<vendor, string[]>
- selectedSeries: Record<vendor, string[]>
- selectedForCompare: Record<vendor, Product | null>
- productResults: 筛选后的产品列表

**数据流:**
- 页面加载 → 获取config（包含按厂商分组的区域系列）
- 用户筛选 → 自动查询 → 更新表格
- 用户勾选规格 → 更新对比选择 → 更新图表

**Step 2: 编译测试**
```bash
cd frontend && npm run build
```

**Step 3: Commit**
```bash
git add . && git commit -m "feat: integrate main App component"
```

---

## 任务11：创建启动脚本

**Files:**
- Create: `cloud-price-compare/start.bat`

**脚本功能:**
1. 打印欢迎标题 `Start Cloud Price Comparison System`
2. 检查 go/node/npm 是否安装，如果不存在提示用户
3. 检查 8080 和 5173 端口，占用则杀掉进程
4. 编译后端（如果可执行文件不存在）
5. 打开独立cmd窗口启动后端
6. 打开独立cmd窗口启动前端开发服务器
7. 主窗口提示访问地址 http://localhost:5173

**Step 2: 测试脚本**
- 双击运行，确认能正确启动

**Step 3: Commit**
```bash
git add . && git commit -m "feat: add start.bat one-click startup script"
```

---

## 任务12：首次数据抓取验证

**步骤:**
1. 启动后端
2. 等待异步抓取完成
3. 检查数据库是否有数据
4. 验证API返回正确

**Expected:**
- 华为云：至少几百个计算实例
- 阿里云：几百个计算实例
- AWS：至少一百多个计算实例
- LLM：各大厂商模型价格都有

---

## 验收标准

1. ✅ 双击 `start.bat` 能正常启动
2. ✅ 前端打开 http://localhost:5173 能访问
3. ✅ 页面加载就能看到每家厂商的所有区域和系列
4. ✅ 筛选后表格自动更新
5. ✅ 选择规格后柱状图正确显示对比
6. ✅ LLM Tokens 页面正常工作
7. ✅ 支持增量刷新：可只刷新指定厂商或指定服务类型
8. ✅ 所有数据从公开定价页面抓取
9. ✅ 无法抓取的LLM价格预填充正确数据

---
