# go-geobatch

批量地理编码工具：从 Excel 读取地址或经纬度，调用地图开放平台 API 进行编码，并将结果导出为 Excel。

支持 **高德地图**、**腾讯地图**、**百度地图** 三家服务商，通过统一接口并发处理，内置 QPS 限流与进度条显示。

## 功能概览

| 功能 | 说明 | 高德 (gd) | 腾讯 (tx) | 百度 (baidu) |
|------|------|-----------|-----------|--------------|
| 地理编码 | 地址 → 经纬度及行政区划 | ✅ | ✅ | 未实现 |
| 逆地理编码 | 经纬度 → 结构化地址 | 未实现 | 未实现 | ✅ |

## 环境要求

- Go 1.25+
- 各地图平台开发者账号及 API Key

## 项目结构

```
go-geobatch/
├── cmd/
│   └── main.go           # 程序入口，配置输入/输出文件与地图服务商
├── configs/
│   └── conf.yaml         # API Key 与 QPS 配置
├── pkg/
│   ├── config/           # 配置加载
│   └── utils/            # Excel 读写工具
├── service/
│   ├── map_service.go    # 地图服务接口与通用数据结构
│   ├── gd_map.go         # 高德地图
│   ├── tx_map.go         # 腾讯地图
│   └── baidu_map.go      # 百度地图
└── file/                 # 输入 Excel 存放目录（已加入 .gitignore）
```

## 快速开始

### 1. 克隆并安装依赖

```bash
git clone <仓库地址>
cd go-amap-v2
go mod download
```

### 2. 配置 API Key

编辑 `configs/conf.yaml`，填入你在各平台申请的 Key，并按套餐调整 QPS（每秒请求数）：

```yaml
# 高德地图
Amap:
  key: "你的高德 Key"
  qps: 28

# 腾讯地图
TxMap:
  key: "你的腾讯 Key"
  qps: 98

# 百度地图
BaiduMap:
  key: "你的百度 AK"
  qps: 25
```

> **注意**：请勿将含真实 Key 的配置文件提交到公开仓库。

### 3. 准备输入 Excel

将待处理的 Excel 文件放入 `file/` 目录（或任意路径，在代码中指定即可）。

**地理编码**（地址 → 坐标）：第一列（A 列）为地址，**第一行为表头，从第二行开始读取**。

| 地址 |
|------|
| 苏州市工业园区星湖街328号 |
| 上海市浦东新区陆家嘴环路1000号 |

**逆地理编码**（坐标 → 地址）：第一列（A 列）为纬度，第二列（B 列）为经度，同样跳过首行表头。

| 纬度 | 经度 |
|------|------|
| 31.2989 | 120.5853 |
| 31.2397 | 121.4998 |

### 4. 修改入口参数并运行

在 `cmd/main.go` 的 `main()` 中配置服务商、输入文件与输出文件，然后执行：

```bash
go run ./cmd
```

**地理编码示例**（当前默认配置）：

```go
runGeocode("gd", "file\\苏州数据.xlsx", "苏州数据-coord.xlsx")
```

**逆地理编码示例**（取消注释后使用）：

```go
runReGeocode("baidu", "file\\坐标数据.xlsx", "坐标数据-address.xlsx")
```

### 5. 查看输出

程序完成后，会在项目根目录（或你指定的路径）生成结果 Excel，包含以下列：

| 列名 | 说明 |
|------|------|
| 地址 | 原始地址或逆编码得到的格式化地址 |
| 省份 | 省 |
| 城市 | 市 |
| 区县 | 区/县 |
| 街道 | 街道 |
| 经纬度 | `经度,纬度` 格式字符串 |
| 经度 | 经度（浮点数） |
| 纬度 | 纬度（浮点数） |

## 服务商参数说明

`runGeocode` 与 `runReGeocode` 的第一个参数为服务商标识：

| 参数值 | 服务商 |
|--------|--------|
| `gd` | 高德地图 |
| `tx` | 腾讯地图 |
| `baidu` | 百度地图 |

## 运行机制

- **并发处理**：每条记录独立 goroutine 请求，结果按原始顺序写回。
- **QPS 限流**：根据 `conf.yaml` 中的 `qps` 字段使用令牌桶限流，避免超出平台配额。
- **进度显示**：终端实时显示处理进度条与导入数量。
- **失败容错**：单条请求失败不会中断整体任务，对应行可能为空。

## 编译为可执行文件

```bash
go build -o go-amap-v2 ./cmd
```

Windows 下可直接运行 `go-amap-v2.exe`；需在可执行文件同级保留 `configs/conf.yaml`，或从项目根目录启动。

## 常见问题

**Q: 提示读取配置文件失败？**  
A: 请从项目根目录运行程序，确保 `configs/conf.yaml` 路径正确。

**Q: 部分地址没有坐标？**  
A: 可能是地址无法解析或 API 返回失败，检查终端是否有 `Geocoding failed` 日志，并确认 Key 权限与配额。

**Q: 如何切换地图服务商？**  
A: 修改 `main.go` 中 `runGeocode` / `runReGeocode` 的第一个参数即可。

## 依赖

- [excelize](https://github.com/xuri/excelize) — Excel 读写
- [pb](https://github.com/cheggaaa/pb) — 终端进度条
- [golang.org/x/time/rate](https://pkg.go.dev/golang.org/x/time/rate) — QPS 限流
- [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3) — YAML 配置解析

## 许可证

MIT License

Copyright (c) 2026 轻描淡写

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
