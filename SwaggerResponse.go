// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package swago

import (
	"strconv"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/abs/http/methods"
	"github.com/go-netcore/abs/http/status"
	"github.com/go-netcore/core/threading"
)

func writeSwaggerResponse(context http.IHttpContext, status int, contentType, charset, cacheControl string, body []byte) threading.Task {
	if context == nil || context.Response() == nil {
		return threading.CompletedTask()
	}
	response := context.Response()
	response.StatusCode().Set(status)
	response.Headers().Set(header.CacheControl, cacheControl)
	response.Headers().Set(header.XContentTypeOptions, "nosniff")
	response.Headers().Set(header.ContentLength, strconv.Itoa(len(body)))
	if contentType != "" {
		value := contentType
		if charset != "" {
			value += "; charset=" + charset
		}
		response.Headers().Set(header.ContentType, value)
	}

	method := methods.GET
	if context.Request() != nil {
		method = context.Request().Method().Get()
	}
	if method == methods.HEAD || len(body) == 0 {
		return response.CompleteAsync()
	}
	return response.WriteAsync(string(body), contentType, charset, context.RequestAborted().Get())
}

func writeSwaggerRedirect(context http.IHttpContext, location string) threading.Task {
	if context == nil || context.Response() == nil {
		return threading.CompletedTask()
	}
	context.Response().Headers().Set(header.Location, location)
	return writeSwaggerResponse(context, status.PermanentRedirect, "", "", "no-store", nil)
}
