// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.


package swago

import "github.com/go-netcore/core"

type IApiExplorerSettings interface {
	ApiExplorerSettings() (string, bool)
	DisplayName() string
	Parameter() core.ParameterInfo
	Returner() core.ParameterInfo
	AuthorizationType() uint
}
