<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../../assets/logo-dark.svg">
    <img alt="MingliGo logo" src="../../assets/logo.svg" width="72" align="absmiddle">
  </picture>
  MingliGo
</h1>

> **英文 README 是权威文档。**
> 本页是中文概览，不是完整翻译。

MingliGo 是一个开源、通用的中文命理计算 Go 库。它从显式的时间、地点、起卦和流派输入计算可复现的排盘与规则数据，领域包可直接使用；HTTP API adapter（examples/mingligo-api）不属于库 API。

## 设计边界

| 边界 | 职责 |
| --- | --- |
| `pkg/*` | 领域计算、内嵌数据表和校验 |

库核心不会导入 MCP、transport、产品或部署代码；HTTP wire contracts 和 output views 保留在 API contract 层中。

## 领域包

| 领域 | 包 |
| --- | --- |
| 命盘 | `bazi`、`ziwei` |
| 占测 | `liuyao`、`qimen` |
| 风水 | `bazhai`、`xuankong`、`fengshui` |
| 历法与地点 | `huangli`、`tianwen`、`city`、`ganzhi` |
| 共享基础 | `tables`、`luoshu` |

## 快速使用

```go
if err := tables.Load(); err != nil {
    panic(err)
}

chart := bazi.ComputeChart(birth, 116.407526, ganzhi.Male)
```

先调用 `tables.Load()` 建立 fail-closed 启动屏障；随后使用领域包的标准入口计算排盘和规则数据。

## 核心文档

- [英文 README](../../README.md)
- [MIT License](../../LICENSE)
