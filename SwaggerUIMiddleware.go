// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"embed"
	"encoding/json"
	"regexp"
	"strings"
)
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/swago/internal"
)

//go:embed internal/index.html
var index_html string

//go:embed internal/swagger-ui-dist/*
var files embed.FS

type swaggerUIMiddleware struct {
	_path		string
	_options	*SwaggerUIOptions
	_reg		*regexp.Regexp
	_ct			map[string]string
	_urls		map[string]string
}

func (t *swaggerUIMiddleware) Ctor() {
	t._reg = regexp.MustCompile("^/swagger/.*\\.(js|png|css|jpeg)")
	t._ct = map[string]string{
		"png":  "text/png",
		"js":   "text/javascript",
		"css":  "text/css",
		"jpeg": "text/jpeg",
	}
	t._urls = make(map[string]string)
}

func (t *swaggerUIMiddleware) CtorDefault(options *SwaggerUIOptions) {
	t.Ctor()
	t._options = options
	for _, v := range options.Urls() {
		t._urls[v.Url] = v.Url
	}
}
const block = 1 << 20
func (t *swaggerUIMiddleware) InvokeAsync(context http.IHttpContext, next http.RequestHandler) threading.Task {
	path := strings.ToLower(context.Request().Path().Get())
	switch path {
	case "/swagger/", "/swagger/index.html":
		index_html = strings.Replace(index_html, "%(DocumentTitle)", t._options.DocumentTitle, -1)
		config, _ := json.Marshal(core.New[*internal.ConfigObject](t._options.Urls()))
		index_html = strings.Replace(index_html, "%(ConfigObject)", string(config), -1)
		index_html = strings.Replace(index_html, "%(OAuthConfigObject)", "{}", -1)
		return context.Response().WriteAsync(index_html, "text/html", "utf-8", nil)
	case t._urls[path]:
		return next(context)
	case t._reg.FindString(path):
		arr := strings.Split(path, "/")
		name := arr[len(arr)-1]
		if file, err := files.ReadFile("internal/swagger-ui-dist/" + name); err == nil {
			ens := strings.Split(name, ".")
			context.Response().Headers().TransferEncoding().Set([]string{ "chunked" })
			context.Response().Headers().ContentType().Set([]string{ t._ct[ens[1]] + ";utf-8"})
			return context.Response().StartAsync(nil).ContinueWith(func(states ...any) {
				f := states[0].([]byte)
				size := len(f)
				for {
					if size > block {
						context.Response().WriteBody(f[:block])
						f = f[block:]
						size = len(f)
					} else {
						context.Response().WriteBody(f)
						break
					}
				}
				context.Response().CompleteAsync().Wait()
			}, file)
		} else {
			context.Response().StatusCode().Set(404)
			return context.Response().CompleteAsync()
		}
	default:
		return next(context)
	}
}
