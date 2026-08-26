# 敏感词过滤服务（Sensitive Word Filter Service）

纯 Go 标准库实现的敏感词过滤服务，提供敏感词词库、分类、过滤规则、白名单、命中记录与内容检测等能力。零第三方依赖，开箱即跑。

## 运行方式

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR / MAX_PAGE_SIZE / LOG_LEVEL 环境变量覆盖
```

## 目录结构

```
origin/
├── cmd/server/main.go        # 入口
├── internal/
│   ├── app/                  # 依赖装配
│   ├── config/               # 环境变量配置
│   ├── model/                # 领域模型（6 实体）
│   ├── store/                # Store 接口 + 内存实现
│   ├── service/              # 业务逻辑 + 内容检测 + 统计
│   └── handler/              # 路由 + 中间件
└── pkg/                      # httpx / idgen / logger
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/words` | 添加敏感词 |
| GET | `/api/words` | 分页查询敏感词（category_id/level/keyword/enabled） |
| GET | `/api/words/{id}` | 获取敏感词 |
| PUT | `/api/words/{id}` | 更新敏感词 |
| DELETE | `/api/words/{id}` | 删除敏感词 |
| POST | `/api/categories` | 创建词库分类 |
| GET | `/api/categories` | 分页查询分类 |
| GET | `/api/categories/{id}` | 获取分类 |
| PUT | `/api/categories/{id}` | 更新分类 |
| DELETE | `/api/categories/{id}` | 删除分类 |
| POST | `/api/rules` | 创建过滤规则 |
| GET | `/api/rules` | 分页查询规则 |
| GET | `/api/rules/{id}` | 获取规则 |
| PUT | `/api/rules/{id}` | 更新规则 |
| DELETE | `/api/rules/{id}` | 删除规则 |
| POST | `/api/whitelist` | 添加白名单词 |
| GET | `/api/whitelist` | 分页查询白名单 |
| GET | `/api/whitelist/{id}` | 获取白名单词 |
| PUT | `/api/whitelist/{id}` | 更新白名单词 |
| DELETE | `/api/whitelist/{id}` | 删除白名单词 |
| POST | `/api/hit-records` | 手动追加命中记录 |
| GET | `/api/hit-records` | 分页查询命中记录 |
| GET | `/api/hit-records/{id}` | 获取命中记录 |
| DELETE | `/api/hit-records/{id}` | 删除命中记录 |
| POST | `/api/detect` | 检测文本内容，返回命中词与判定 |
| GET | `/api/detect-logs` | 分页查询检测日志 |
| GET | `/api/detect-logs/{id}` | 获取检测日志 |
| DELETE | `/api/detect-logs/{id}` | 删除检测日志 |
| GET | `/api/stats/overview` | 全局统计概览 |

## 统一响应

```json
{"code":0,"message":"ok","data":{...}}
```

## 核心业务闭环

1. 建立词库：`POST /api/categories` 创建分类，`POST /api/words` 添加敏感词（级别 normal/high/forbidden）。
2. 可选配置 `POST /api/whitelist` 白名单词、`POST /api/rules` 过滤规则。
3. 调用 `POST /api/detect` 检测文本：命中 forbidden 级别词判 `reject`，命中其它词判 `block`，白名单词不命中，未命中判 `pass`。
4. 每次检测自动落命中记录与检测日志，可通过 `GET /api/stats/overview` 查看统计。
