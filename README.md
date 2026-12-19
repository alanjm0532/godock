# GoDock

GoDock 是一个使用 MyGo 原生界面实现的应用启动器。

## 开发

```bash
go run ./cmd/godock
```

运行检查和测试：

```bash
make check
```

构建发布包：

```bash
go tool mygo build -platform linux/amd64
```

升级版本并发布：

```bash
make upgrade
```

## 目录

- `cmd/godock` 是应用启动入口
- `cmd/upgrade` 是版本升级和发布工具
- `internal/launcher` 包含启动器的状态、界面和系统集成逻辑
- `resources` 包含应用资源
