// SPDX-License-Identifier: MIT
// Provenance: original

// Package render runs the DOT pipeline shared by the command and the Go API.
package render

import (
	"bytes"
	"context"
	"strings"

	"github.com/ekalinin/gogv/internal/attrs"
	"github.com/ekalinin/gogv/internal/dotlang"
	"github.com/ekalinin/gogv/internal/layout"
	"github.com/ekalinin/gogv/internal/output"
)

// Warning carries the diagnostic text and, for unsupported features,
// the details exposed by the Go API.
type Warning struct {
	Object, Feature, Default, Text string
}

// Graphs renders each graph of src in a format already checked by the
// caller. On error it returns the output of the preceding graphs.
func Graphs(ctx context.Context, src, format string, defaults []dotlang.Default, warn func(Warning)) ([]byte, error) {
	file, lexWarnings, parseErr := dotlang.Parse(src)
	for _, w := range lexWarnings {
		warn(Warning{Text: w})
	}
	var out bytes.Buffer
	for _, decl := range file.Graphs {
		g := dotlang.Build(decl, defaults...)
		for _, w := range g.ResolveClusters() {
			warn(Warning{Text: w})
		}
		for _, w := range attrs.Check(g) {
			warn(Warning{Object: w.Object, Feature: w.Feature, Default: w.Default, Text: w.String()})
		}
		for _, w := range attrs.UnknownPorts(g) {
			warn(Warning{Text: w})
		}
		switch format {
		case "canon":
			out.Write(output.Canon(g))
			continue
		case "dot_json", "xdot_json":
			out.Write(output.GraphJSON(g))
			continue
		}
		res, err := layout.Layout(ctx, g)
		if err != nil {
			return out.Bytes(), err
		}
		switch format {
		case "plain":
			out.Write(output.Plain(res))
		case "plain-ext":
			out.Write(output.PlainExt(res))
		case "svg":
			out.Write(output.SVG(res))
		case "png":
			data, err := output.PNG(ctx, res)
			if err != nil {
				return out.Bytes(), err
			}
			out.Write(data)
		case "svg_inline":
			out.Write(output.SVGInline(res))
		case "dot", "gv":
			out.Write(output.Dot(res))
		case "xdot":
			out.Write(output.Xdot(res, "1.7"))
		case "xdot1.2", "xdot1.4":
			out.Write(output.Xdot(res, strings.TrimPrefix(format, "xdot")))
		case "json":
			out.Write(output.JSON(res, true))
		case "json0":
			out.Write(output.JSON(res, false))
		}
	}
	return out.Bytes(), parseErr
}
