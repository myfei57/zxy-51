基于 Go 实现的 PVStation 光伏电站跟踪支架与逆变器联动平台项目，一款后端服务，完成辐照采集、支架角度调节、MPPT 档位切换、清洗计划刷新、发电量核算与并网限额控制。

PVStation 面向集中式光伏电站的日常运行控制：按阵列管理组串、跟踪支架与逆变器，辐照与组件温度采样后驱动支架角度与 MPPT 档位，大风时按迎风顺序收拢支架，清洗计划按污损读数刷新，发电量按基线核算并对齐并网合同限额，全部调节记录与告警落盘到本地文件。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
./pvstation -addr 127.0.0.1:8080 -data ./data -web ./web/pages
```

## 控制台页面

- `/arrays` 阵列与组串页面
- `/trackers` 跟踪支架页面
- `/yield` 发电量页面
- `/alarms` 告警页面

## 关键 API

- `GET /healthz` 健康检查
- `GET /api/v1/namespaces` 阵列命名空间
- `GET /api/v1/arrays` 阵列列表
- `GET /api/v1/arrays/{id}/strings` 组串列表
- `GET /api/v1/arrays/{id}/trackers` 跟踪支架
- `GET /api/v1/arrays/{id}/inverters` 逆变器
- `POST /api/v1/irrad/sample` 辐照采样并联动支架
- `POST /api/v1/irrad/band` 辐照档切换与 MPPT 联动
- `POST /api/v1/cleanup/wash` 组件清洗
- `POST /api/v1/yield/record` 发电量日记录
- `POST /api/v1/grid/contract` 并网合同限额
- `GET /api/v1/state` 全站状态快照

数据目录下自动生成 `ns/`、`arrays/`、`trackers/`、`inverters/`、`irrad/`、
`temp/`、`cleanup/`、`yield/`、`grid/`、`quota/`、`audit/`、`alarms/` 与
`snapshots/` 等文件型持久化内容。
