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

// Valores de StorageOptions.VideoLayout.
const (
	// VideoLayoutColumns põe o texto à esquerda e os players à direita.
	VideoLayoutColumns = "columns"
	// VideoLayoutStacked deixa cada player abaixo do texto, onde o link está
	// no Markdown, sem colunas.
	VideoLayoutStacked = "stacked"
)

// ValidVideoLayout diz se v é um valor aceito de video-layout. Vazio vale
// como VideoLayoutColumns.
func ValidVideoLayout(v string) bool {
	return v == "" || v == VideoLayoutColumns || v == VideoLayoutStacked
}

// Largura máxima do player: 640 px quando divide a linha com o texto (ou fica
// sozinho num trecho de página em colunas) e 800 px quando fica empilhado.
const (
	videoMaxWidthColumns = 640
	videoMaxWidthStacked = 800
)

// videoMacroFmt é o player: macro html com o iframe, que ocupa a largura do
// bloco em que estiver (até a largura máxima dada) e mantém 16:9. O
// data-md2confl marca o bloco para o layoutVideoColumns achá-lo depois.
const videoMacroFmt = `<ac:structured-macro ac:name="html"><ac:plain-text-body><![CDATA[<iframe data-md2confl="video" src="%s" style="width:100%%;max-width:%dpx;aspect-ratio:16/9;border:0" allow="autoplay; fullscreen" allowfullscreen="true"></iframe>]]></ac:plain-text-body></ac:structured-macro>`

// embedVideoLinks põe um player antes de cada parágrafo que contém só um link
// de vídeo. O parágrafo original fica, como legenda e alternativa a quem não
// consegue abrir o player. maxWidth é a largura máxima do player, em px.
func embedVideoLinks(storage string, maxWidth int) string {
	return loneLinkParagraphRe.ReplaceAllStringFunc(storage, func(p string) string {
		m := loneLinkParagraphRe.FindStringSubmatch(p)
		embed := videoEmbedURL(html.UnescapeString(m[1]))
		if embed == "" {
			return p
		}
		return fmt.Sprintf(videoMacroFmt, html.EscapeString(embed), maxWidth) + "\n" + p
	})
}

var (
	// videoBlockRe casa o player e a legenda que embedVideoLinks gera.
	videoBlockRe = regexp.MustCompile(`<ac:structured-macro ac:name="html"><ac:plain-text-body><!\[CDATA\[<iframe data-md2confl="video" [^\]]*\]\]></ac:plain-text-body></ac:structured-macro>\n<p><a href="[^"]+">[^<]*</a></p>\n?`)
	// headingRe casa um heading com a macro anchor que o precede.
	headingRe = regexp.MustCompile(`(?:<ac:structured-macro ac:name="anchor"><ac:parameter ac:name="">[^<]*</ac:parameter></ac:structured-macro>\n)?<h[1-6]>.*?</h[1-6]>\n?`)
)

// layoutVideoColumns monta em duas colunas os trechos entre headings de uma
// página com vídeo: o texto à esquerda (65%) e os players, com a legenda, à
// direita (35%). Usa as macros section e column, nativas do Confluence. Para a
// página ter um desenho só, todo trecho com texto vai para colunas, com ou sem
// vídeo e mesmo curto; trecho só com vídeo fica com o player na largura do
// bloco. Página sem vídeo não muda.
func layoutVideoColumns(storage string) string {
	if !videoBlockRe.MatchString(storage) {
		return storage
	}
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
	text := strings.TrimSpace(videoBlockRe.ReplaceAllString(chunk, ""))
	if text == "" {
		return chunk
	}
	right := strings.TrimSpace(strings.Join(videos, ""))
	if right == "" {
		right = "<p></p>"
	}
	return `<ac:structured-macro ac:name="section"><ac:rich-text-body>` + "\n" +
		`<ac:structured-macro ac:name="column"><ac:parameter ac:name="width">65%</ac:parameter><ac:rich-text-body>` + "\n" +
		text + "\n" +
		`</ac:rich-text-body></ac:structured-macro>` + "\n" +
		`<ac:structured-macro ac:name="column"><ac:parameter ac:name="width">35%</ac:parameter><ac:rich-text-body>` + "\n" +
		right + "\n" +
		`</ac:rich-text-body></ac:structured-macro>` + "\n" +
		`</ac:rich-text-body></ac:structured-macro>` + "\n"
}
