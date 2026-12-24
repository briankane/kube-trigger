/*
Copyright 2022 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

SPDX-License-Identifier: Apache-2.0
*/

package filter

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/tools/fix"
	"github.com/kubevela/pkg/cue/cuex"
)

// ApplyFilter applies the given filter to an object, compiling it for this one
// call; a filter run on every event is compiled once with Compile.
func ApplyFilter(ctx context.Context, contextData map[string]interface{}, filter string) (bool, error) {
	f, err := Compile(filter)
	if err != nil {
		return false, err
	}
	return f.Apply(ctx, contextData)
}

// rebuildEvery is how many events a compiled filter serves before it is built
// again, since its CUE context keeps every field name it has seen.
const rebuildEvery = 1000

// Filter is a CUE filter compiled once, which each event's context is filled
// into. It is safe for concurrent use.
type Filter struct {
	template string
	// calls is whether the filter imports a package, whose calls are resolved
	// for each event.
	calls bool

	mu    sync.Mutex
	value cue.Value
	built bool
	used  int
}

// Compile parses a CUE filter. It is built on first use.
func Compile(filter string) (*Filter, error) {
	template, err := BuildFilterTemplate(filter)
	if err != nil {
		return nil, err
	}
	// Declared, so the context is filled into the built value rather than
	// exported to CUE text and parsed back.
	return &Filter{template: template + "\ncontext: _\n", calls: strings.Contains(template, "import")}, nil
}

// Apply runs the filter over one event's context.
func (f *Filter) Apply(ctx context.Context, contextData map[string]interface{}) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.built || f.used >= rebuildEvery {
		v, err := cuex.CompileStringWithOptions(ctx, f.template, cuex.DisableResolveProviderFunctions{})
		if err != nil {
			return false, err
		}
		f.value, f.built, f.used = v, true, 0
	}
	f.used++
	filterVal := f.value.FillPath(cue.ParsePath("context"), contextData)
	if f.calls {
		var err error
		if filterVal, err = cuex.DefaultCompiler.Get().Resolve(ctx, filterVal); err != nil {
			return false, err
		}
	}
	if filterVal.Err() != nil {
		return false, filterVal.Err()
	}
	result := filterVal.LookupPath(cue.ParsePath("filter"))
	if filterVal.LookupPath(cue.ParsePath("filter.filter")).Exists() {
		result = filterVal.LookupPath(cue.ParsePath("filter.filter"))
	}
	if result.Err() != nil {
		return false, result.Err()
	}
	resultBool, err := result.Bool()
	// if the result is not a bool, return true to pass the filter
	if err != nil {
		return true, nil
	}
	return resultBool, nil
}

// BuildFilterTemplate build filter template
func BuildFilterTemplate(filter string) (string, error) {
	f, err := parser.ParseFile("-", filter)
	if err != nil {
		return "", err
	}
	n := fix.File(f)
	if n.Imports == nil {
		return fmt.Sprintf("filter: %s", filter), nil
	}
	var importDecls, contentDecls []ast.Decl
	for _, decl := range n.Decls {
		if importDecl, ok := decl.(*ast.ImportDecl); ok {
			importDecls = append(importDecls, importDecl)
		} else {
			contentDecls = append(contentDecls, decl)
		}
	}
	importString, err := encodeDeclsToString(importDecls)
	if err != nil {
		return "", err
	}
	contentString, err := encodeDeclsToString(contentDecls)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(filterTemplate, importString, contentString), nil
}

func encodeDeclsToString(decls []ast.Decl) (string, error) {
	bs, err := format.Node(&ast.File{Decls: decls}, format.Simplify())
	if err != nil {
		return "", fmt.Errorf("failed to encode cue: %w", err)
	}
	return strings.TrimSpace(string(bs)), nil
}

var filterTemplate = `
%s
filter: {
	%s
}
`
