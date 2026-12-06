# GO-NETCORE SWAGO

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/swago.svg)](https://pkg.go.dev/github.com/go-netcore/swago)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/swago.svg?style=flat-square)](https://github.com/go-netcore/swago/tags)

<div align="left">

中文 | [English](README_EN.md)

</div>

`swago` 为 GO-NETCORE 提供基于 OpenAPI 3.0 的 JSON 文档生成和 Swagger UI 静态资源服务。
它读取 `routing` 端点数据源中的 `IApiExplorerSettings` 元数据，生成文档版本对应的 JSON，
并由中间件提供 Swagger UI 和文档下载路由。

本模块依赖 `routing`、`http` 和依赖注入容器，不负责监听端口、执行认证授权、运行 MVC
Action 或替代宿主应用。

## 使用要求

- Go 1.21 或更高版本。
- `github.com/go-netcore/abs v1.0.2` 或兼容版本。
- `github.com/go-netcore/core v1.0.2` 或兼容版本。
- `github.com/go-netcore/ginject v1.0.1` 或兼容版本。
- `github.com/go-netcore/options v1.0.1` 或兼容版本。
- `github.com/go-netcore/routing v1.0.1` 或兼容版本。
- 运行时需要 `ghost`、`banality`、`http` 或自定义宿主提供 HTTP 管线和端点数据源。

被记录的端点必须由 MVC 或其他模块写入 `__api_explorer_settings` 元数据，元数据值必须实现
`swago.IApiExplorerSettings`。

## 安装

```bash
go get github.com/go-netcore/swago@latest
```

## 快速开始

下面的程序注册一个 OpenAPI 文档，并从依赖注入容器读取生成配置：

```go
package main

import (
	"fmt"

	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/options"
	"github.com/go-netcore/swago"
)

func main() {
	services := core.New[*ginject.ServiceCollection]()
	swago.AddSwaggerGen(func(options *swago.SwaggerGenOptions) {
		options.SwaggerDoc(swago.ApiInfo{
			Title:       "Example API",
			Version:     "v1",
			Description: "Example OpenAPI document",
		})
	}, services)

	provider := services.BuildServiceProvider(nil)
	configured := ginject.GetRequiredService[options.IOptions[*swago.SwaggerGenOptions]](provider)
	fmt.Println(configured.Value() != nil)
}
```

运行结果：

```text
true
```

快速开始只验证文档配置已注册。要提供 Swagger UI 和 JSON 路由，还需要在 HTTP 管线中注册下面
两个中间件。

## 宿主接入

在服务配置阶段调用 `AddSwaggerGen`，在 HTTP 管线配置阶段先调用 `UseSwagger`，再调用
`UseSwaggerUI`。JSON 中间件必须先于 UI 中间件注册：

```go
swago.AddSwaggerGen(func(options *swago.SwaggerGenOptions) {
	options.SwaggerDoc(swago.ApiInfo{
		Title:       "Example API",
		Version:     "v1",
		Description: "Example OpenAPI document",
	})
}, services)

swago.UseSwagger(app)
swago.UseSwaggerUI("open api", app)
```

默认 JSON 路由为 `/swagger/v1/swagger.json`，UI 入口为 `/swagger/`。`UseSwaggerUI` 的第一个
参数是文档选择器中的显示名前缀，不改变 JSON 路由前缀。

需要自定义路由前缀时，把同一个 `SwaggerUIOptions` 同时传给两个带 Options 的方法：

```go
ui := core.New[*swago.SwaggerUIOptions]()
ui.RoutePreFix = "/docs"
ui.SwaggerEndpoint("v1", "API v1")

swago.UseSwaggerWithOptions(ui, app)
swago.UseSwaggerUIWithOptions(ui, app)
```

`RoutePreFix` 为空时回退到 `/swagger`；跨文档版本不能只靠大小写区分。中间件对 GET 和 HEAD
提供支持，请求裸前缀时会 308 跳转到带尾斜杠的 UI 地址。

## 文档生成

- 按 `SwaggerGenOptions.SwaggerDoc` 注册的版本分别生成文档。
- 同一路径的不同 HTTP method 合并到同一个 `paths` 对象，PATCH 也会生成 operation。
- 请求参数按字段的 `json`、`form`、`from` 和 `required` 标签生成 query 或请求体 schema。
- 支持基础类型、指针、切片、数组、map、结构体、递归引用和组件 `$ref`。
- 返回值写入 `200` 响应 schema，同时生成固定的 `401`、`403` 描述。
- 文档首次请求时构建并缓存；返回给调用方的是 JSON 字符串快照。

`IApiExplorerSettings.ApiExplorerSettings()` 返回的文档组决定端点进入哪个版本；注册单版本文档
时，空文档组会进入该版本。`swago` 不会自行发现 Controller 或扫描业务代码。

## 安全方案

`AddSecurityDefinition` 配置一个 OpenAPI security scheme。只有端点
`AuthorizationType() != 0` 且已配置安全方案时，operation 才写入 security requirement。
当前生成器使用固定的 `oauth2` scheme key：

```go
options.AddSecurityDefinition(swago.ApiSecurityScheme{
	Type:        "apiKey",
	Name:        "Authorization",
	In:          swago.Header,
	Description: "Bearer access token",
})
```

这里只描述 OpenAPI 安全要求，不验证令牌，也不执行授权策略。

## 生命周期与并发

`AddSwaggerGen`、`SwaggerDoc`、`AddSecurityDefinition` 和 UI Options 必须在构建服务提供器及
启动宿主之前完成。配置完成后应把 Options 视为只读；构建结果按进程生命周期缓存，运行期新增
端点不会自动刷新文档。UI index 在中间件构造时渲染，静态资源通过 `embed.FS` 提供。

## 当前限制

- 依赖 `IApiExplorerSettings` 元数据，无法直接从普通 handler 推断文档。
- 请求体固定生成 `application/json`，不单独生成 form、multipart 或文件上传 schema。
- 未建模路由参数、请求头、Cookie、响应头和完整 OpenAPI validation 关键字。
- 只支持一个 security scheme，scheme key 固定为 `oauth2`，未细化 OAuth2 流程。
- 文档生成结果为进程级缓存，不支持热更新；UI 资源未预压缩或设置 ETag。
- 复杂泛型、嵌入字段展开和接口具体实现仍需要调用方补充 schema。

## 文档

- [API 参考](https://pkg.go.dev/github.com/go-netcore/swago)
- [指南](https://doc.go-netcore.net/cn/swago)
- [源码仓库](https://github.com/go-netcore/swago)

## 许可证

本项目使用 [Apache License 2.0](LICENSE)。内嵌 Swagger UI 资源仍受
[LICENSE-of-Swagger-UI](LICENSE-of-Swagger-UI) 和 [NOTICE](NOTICE) 约束。
