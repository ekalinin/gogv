// SPDX-License-Identifier: MIT
// Provenance: doc https://graphviz.org/doc/info/command.html
// Provenance: observed dot 16.1.0

// Package cli is the dot command line: it reads DOT files or standard input
// and writes their layouts in the format chosen with -T.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ekalinin/gogv"
	"github.com/ekalinin/gogv/internal/dotlang"
	"github.com/ekalinin/gogv/internal/graph"
	"github.com/ekalinin/gogv/internal/render"
)

const usage = "Usage: dot [-V] [-T<format>] [-o<file>] [-Kdot] [-Gname=value] [-Nname=value] [-Ename=value] <dot files>"

// Run runs the command with args, without the program name, and returns the
// exit status.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	format := "dot"
	outFile := ""
	var files []string
	var defaults []dotlang.Default
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") {
			files = append(files, a)
			continue
		}
		if len(a) < 2 {
			fmt.Fprintf(stderr, "Error: dot: option %s is not supported yet\n", a)
			return 1
		}
		flag, value := a[1], a[2:]
		kind, attribute := map[byte]graph.Kind{'G': graph.GraphKind, 'N': graph.NodeKind, 'E': graph.EdgeKind}[flag]
		if value == "" && (attribute || flag == 'T' || flag == 'o' || flag == 'K') {
			if attribute || i+1 >= len(args) {
				fmt.Fprintf(stderr, "Missing argument for -%c flag\n%s\n", flag, usage)
				return 1
			}
			i++
			value = args[i]
		}
		if attribute {
			name, v, found := strings.Cut(value, "=")
			if !found {
				v = "true"
			}
			defaults = append(defaults, dotlang.Default{Kind: kind, Name: name, Value: v})
			continue
		}
		switch flag {
		case 'V':
			fmt.Fprintf(stderr, "dot - graphviz version %s (gogv %s)\n", gogv.GraphvizVersion, version)
			return 0
		case 'T':
			format = value
		case 'o':
			outFile = value
		case 'K':
			if value != "dot" {
				fmt.Fprintf(stderr, "Error: dot: layout engine %q is not supported yet\n", value)
				return 1
			}
		default:
			fmt.Fprintf(stderr, "Error: dot: option -%c is not supported yet\n", flag)
			return 1
		}
	}

	// Check the format before reading any input.
	if _, _, err := gogv.Render(ctx, "", format); err != nil {
		var fe *gogv.FormatError
		if errors.As(err, &fe) {
			fmt.Fprintln(stderr, fe.Error())
		} else {
			fmt.Fprintf(stderr, "Error: dot: %s\n", err)
		}
		return 1
	}

	out := stdout
	if outFile != "" {
		f, err := os.Create(outFile)
		if err != nil {
			fmt.Fprintf(stderr, "Error: dot: can't open %s: %s\n", outFile, reason(err))
			return 2
		}
		defer f.Close()
		out = f
	}

	status := 0
	write := func(name string, src []byte) {
		data, err := render.Graphs(ctx, string(src), format, defaults, func(w render.Warning) {
			text := w.Text
			if name != "<stdin>" {
				text = strings.ReplaceAll(text, " of <stdin> ", " of "+name+" ")
			}
			fmt.Fprintf(stderr, "Warning: %s\n", text)
		})
		out.Write(data)
		if err != nil {
			fmt.Fprintf(stderr, "Error: %s: %s\n", name, err)
			status = 1
		}
	}
	if len(files) == 0 {
		src, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "Error: dot: %s\n", err)
			return 2
		}
		write("<stdin>", src)
		return status
	}
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintf(stderr, "Error: dot: can't open %s: %s\n", name, reason(err))
			status = 2
			continue
		}
		write(name, src)
	}
	return status
}

// reason returns the system's reason for a file error, as the reference
// writes it.
func reason(err error) string {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "No such file or directory"
	case errors.Is(err, os.ErrPermission):
		return "Permission denied"
	}
	var pe *os.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}
