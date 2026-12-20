# GoDock

GoDock 是一个使用 MyGo 原生界面实现的通用搜索入口。

搜索窗口由宿主负责输入、调度、聚合、排序和展示。应用启动功能作为内置的 `apps` 插件注册。插件可以在后台持续返回结果，窗口会随着结果到达而增量刷新。

## 开发

```bash
go run .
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

- 根目录 `main.go` 是应用启动入口
- `scripts/upgrade` 是版本升级和发布工具
- `pkg/plugin` 是插件协议和结果模型
- `internal/app` 是搜索宿主、窗口和插件注册中心
- `internal/app/coordinator.go` 负责并发搜索、取消旧请求和增量聚合
- `internal/plugins/launcher` 是应用启动插件
- `resources` 包含应用资源

## 插件搜索模型

插件通过 `Search` 接收搜索请求，并使用 `ResultSink` 返回结果。插件可以多次调用 `Add`、`Update` 和 `Remove`，直到 `Search` 返回。用户输入新内容时，宿主会取消旧搜索会话，并丢弃旧会话晚到的结果。

插件执行动作时，宿主把选中的结果和动作 ID 交回原插件处理。插件不直接操作窗口或 UI signal。

插件结果的 `UniqueKey` 由插件定义，用来判断新增、更新和删除的是不是同一个结果。每个可展示结果都必须提供 `UniqueKey`，`ID` 作为结果自身的业务标识继续保留。

`Payload` 保存插件自己的动作数据。`Result` 不能整体做成泛型，因为宿主要同时聚合不同插件的结果。插件可以使用 `plugin.PayloadAs[T](result)` 以泛型方式读取自己的 payload。

插件结果的 `Icon` 支持三种来源：

- `plugin.SystemIcon(path)` 读取系统应用图标
- `plugin.FileIcon(path)` 读取插件提供的图片文件
- `plugin.DataIcon(data)` 解码插件提供的图片数据

## Internationalization

Host translations are stored in `locales` using MyGo's ARB catalogs. Plugin-specific translations live beside their plugin, such as `internal/plugins/launcher/locales`. The source language is English and Simplified Chinese is included. Regenerate the host accessors after changing `locales`:

```bash
go tool mygo generate .
go tool mygo i18n check -generated .
```
