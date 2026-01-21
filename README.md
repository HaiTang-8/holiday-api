# Holiday API

中国节假日查询 API，提供简单的接口判断指定日期是否为节假日。

## 功能

- 查询指定日期是否为节假日（含法定节假日及调休）
- 自动识别周末
- 每日自动更新节假日数据

## 快速开始

```bash
go run main.go
```

服务默认监听 `:8080` 端口。

## API 接口

### 查询节假日

```
GET /api/holiday?date=YYYY-MM-DD
```

**参数**
- `date`: 日期，格式 `YYYY-MM-DD`

**返回值**
- `1`: 节假日/休息日
- `0`: 工作日

**示例**

```bash
curl "http://localhost:8080/api/holiday?date=2026-01-01"
# 返回: 1
```

## 数据来源

节假日数据来自 [holiday-cn](https://github.com/NateScarlet/holiday-cn)。

## License

MIT
