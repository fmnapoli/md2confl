// Copyright 2026 md2confl contributors
// SPDX-License-Identifier: Apache-2.0

package parser

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
)

// loneLinkParagraphRe casa um parágrafo cujo único conteúdo é um link, como o
// renderer emite: <p><a href="...">texto</a></p>. Parágrafo com texto em volta
// do link não casa e fica como está.
var loneLinkParagraphRe = regexp.MustCompile(`<p><a href="([^"]+)">([^<]*)</a></p>`)

var (
	driveFileRe = regexp.MustCompile(`^/file/d/([A-Za-z0-9_-]+)(?:/[^/]*)?/?$`)
	youTubeIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{6,20}$`)
)

// videoEmbedURL devolve o endereço do player para um link de vídeo suportado,
// ou "" quando o link não é de vídeo.
func videoEmbedURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return ""
	}
	switch strings.ToLower(u.Host) {
	case "drive.google.com":
		if m := driveFileRe.FindStringSubmatch(u.Path); m != nil {
			return "https://drive.google.com/file/d/" + m[1] + "/preview"
		}
	case "www.youtube.com", "youtube.com", "m.youtube.com":
		if u.Path == "/watch" {
			if id := u.Query().Get("v"); youTubeIDRe.MatchString(id) {
				return "https://www.youtube.com/embed/" + id
			}
		}
	case "youtu.be":
		if id := strings.Trim(u.Path, "/"); youTubeIDRe.MatchString(id) {
			return "https://www.youtube.com/embed/" + id
		}
	}
	return ""
}

// videoMacroFmt é o player: macro html com o iframe, que ocupa a largura do
// bloco em que estiver (até 800 px) e mantém 16:9. O data-md2confl marca o
// bloco para o layoutVideoColumns achá-lo depois.
const videoMacroFmt = `<ac:structured-macro ac:name="html"><ac:plain-text-body><![CDATA[<iframe data-md2confl="video" src="%s" style="width:100%%;max-width:640px;aspect-ratio:16/9;border:0" allow="autoplay; fullscreen" allowfullscreen="true"></iframe>]]></ac:plain-text-body></ac:structured-macro>`

// embedVideoLinks põe um player antes de cada parágrafo que contém só um link
// de vídeo. O parágrafo original fica, como legenda e alternativa a quem não
// consegue abrir o player.
func embedVideoLinks(storage string) string {
	return loneLinkParagraphRe.ReplaceAllStringFunc(storage, func(p string) string {
		m := loneLinkParagraphRe.FindStringSubmatch(p)
		embed := videoEmbedURL(html.UnescapeString(m[1]))
		if embed == "" {
			return p
		}
		return fmt.Sprintf(videoMacroFmt, html.EscapeString(embed)) + "\n" + p
	})
}

var (
	// videoBlockRe casa o player e a legenda que embedVideoLinks gera.
	videoBlockRe = regexp.MustCompile(`<ac:structured-macro ac:name="html"><ac:plain-text-body><!\[CDATA\[<iframe data-md2confl="video" [^\]]*\]\]></ac:plain-text-body></ac:structured-macro>\n<p><a href="[^"]+">[^<]*</a></p>\n?`)
	// headingRe casa um heading com a macro anchor que o precede.
	headingRe = regexp.MustCompile(`(?:<ac:structured-macro ac:name="anchor"><ac:parameter ac:name="">[^<]*</ac:parameter></ac:structured-macro>\n)?<h[1-6]>.*?</h[1-6]>\n?`)
)

// minColumnText é o mínimo de texto (em caracteres, sem tags) para o trecho
// ir para duas colunas. Um player na coluna da direita tem cerca de 14 linhas
// de altura; abaixo disto o texto ocuparia só o topo da coluna da esquerda.
const minColumnText = 600

// layoutVideoColumns monta em duas colunas cada trecho entre headings que tem
// player e texto: o texto à esquerda e os players, com a legenda, à direita.
// Usa as macros section e column, nativas do Confluence. Trecho só com vídeo
// fica como está, com o player na largura do bloco; trecho com pouco texto
// (menos de minColumnText caracteres) também, porque ao lado de um player a
// coluna de texto ficaria quase vazia.
func layoutVideoColumns(storage string) string {
	var b strings.Builder
	last := 0
	for _, h := range headingRe.FindAllStringIndex(storage, -1) {
		b.WriteString(videoColumns(storage[last:h[0]]))
		b.WriteString(storage[h[0]:h[1]])
		last = h[1]
	}
	b.WriteString(videoColumns(storage[last:]))
	return b.String()
}

func videoColumns(chunk string) string {
	videos := videoBlockRe.FindAllString(chunk, -1)
	if len(videos) == 0 {
		return chunk
	}
	text := strings.TrimSpace(videoBlockRe.ReplaceAllString(chunk, ""))
	if len([]rune(strings.TrimSpace(html.UnescapeString(tagRe.ReplaceAllString(text, ""))))) < minColumnText {
		return chunk
	}
	return `<ac:structured-macro ac:name="section"><ac:rich-text-body>` + "\n" +
		`<ac:structured-macro ac:name="column"><ac:parameter ac:name="width">58%</ac:parameter><ac:rich-text-body>` + "\n" +
		text + "\n" +
		`</ac:rich-text-body></ac:structured-macro>` + "\n" +
		`<ac:structured-macro ac:name="column"><ac:parameter ac:name="width">42%</ac:parameter><ac:rich-text-body>` + "\n" +
		strings.TrimSpace(strings.Join(videos, "")) + "\n" +
		`</ac:rich-text-body></ac:structured-macro>` + "\n" +
		`</ac:rich-text-body></ac:structured-macro>` + "\n"
}
