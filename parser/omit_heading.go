// Copyright 2026 md2confl contributors
// SPDX-License-Identifier: Apache-2.0

package parser

import (
	"html"
	"regexp"
	"strings"
)

// h1Re casa um H1 como o storageRenderer emite: a macro anchor opcional logo
// antes e o <h1> em seguida.
var (
	h1Re     = regexp.MustCompile(`(?:<ac:structured-macro ac:name="anchor"><ac:parameter ac:name="">[^<]*</ac:parameter></ac:structured-macro>\n)?<h1>(.*?)</h1>\n?`)
	tagRe    = regexp.MustCompile(`<[^>]+>`)
	mdMarkRe = regexp.MustCompile("[`*_]")
)

// omitHeading tira o primeiro H1 do documento quando o texto dele é igual a
// title (comparação sem marcação Markdown nem tags). Se o primeiro H1 for
// outro, nada muda.
func omitHeading(storage, title string) string {
	loc := h1Re.FindStringSubmatchIndex(storage)
	if loc == nil {
		return storage
	}
	text := html.UnescapeString(tagRe.ReplaceAllString(storage[loc[2]:loc[3]], ""))
	want := mdMarkRe.ReplaceAllString(title, "")
	if strings.TrimSpace(mdMarkRe.ReplaceAllString(text, "")) != strings.TrimSpace(want) {
		return storage
	}
	return storage[:loc[0]] + strings.TrimLeft(storage[loc[1]:], "\n")
}
