// SPDX-License-Identifier: MIT
// Provenance: doc https://graphviz.org/doc/info/shapes.html
// Provenance: observed dot 16.1.0

package label

import (
	"errors"
	"strings"
)

// Record is a group of fields or a leaf whose text still has its escapes.
type Record struct {
	Fields []Record
	Text   string
}

var (
	errRecord = errors.New("malformed record labels")
	errPort   = errors.New("record ports")
)

// ParseRecord splits a text record before Expand substitutes object names.
// A separator in a name belongs to the text of its field.
func ParseRecord(s string) (Record, error) {
	p := recordParser{s: s}
	r, err := p.group()
	if err == nil && p.s != "" {
		err = errRecord
	}
	return r, err
}

type recordParser struct {
	s string
}

// group leaves the closing brace for its caller.
func (p *recordParser) group() (Record, error) {
	var group Record
	for {
		p.s = strings.TrimLeft(p.s, " ")
		var field Record
		var err error
		if rest, ok := strings.CutPrefix(p.s, "{"); ok {
			p.s = rest
			field, err = p.group()
			if err == nil {
				if p.s == "" {
					return Record{}, errRecord
				}
				p.s = strings.TrimLeft(p.s[1:], " ")
			}
		} else {
			field.Text, err = p.text()
		}
		if err != nil {
			return Record{}, err
		}
		group.Fields = append(group.Fields, field)
		if p.s == "" || p.s[0] == '}' {
			return group, nil
		}
		if p.s[0] != '|' {
			return Record{}, errRecord
		}
		p.s = p.s[1:]
	}
}

func (p *recordParser) text() (string, error) {
	var b strings.Builder
	space := false
	for p.s != "" && p.s[0] != '|' && p.s[0] != '}' {
		c := p.s[0]
		p.s = p.s[1:]
		switch c {
		case '<':
			return "", errPort
		case '>', '{':
			return "", errRecord
		case ' ':
			space = true
			continue
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteByte(c)
		if c == '\\' && p.s != "" {
			b.WriteByte(p.s[0])
			p.s = p.s[1:]
		}
	}
	if b.Len() == 0 {
		return " ", nil
	}
	return b.String(), nil
}
