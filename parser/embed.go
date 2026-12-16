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

// embedVideoLinks põe um player (macro html com iframe) antes de cada
// parágrafo que contém só um link de vídeo. O parágrafo original fica, para
// servir de legenda e de alternativa a quem não consegue abrir o player.
func embedVideoLinks(storage string) string {
	return loneLinkParagraphRe.ReplaceAllStringFunc(storage, func(p string) string {
		m := loneLinkParagraphRe.FindStringSubmatch(p)
		embed := videoEmbedURL(html.UnescapeString(m[1]))
		if embed == "" {
			return p
		}
		return fmt.Sprintf(`<ac:structured-macro ac:name="html"><ac:plain-text-body><![CDATA[<iframe src="%s" width="800" height="450" style="border:0;max-width:100%%" allow="autoplay; fullscreen" allowfullscreen="true"></iframe>]]></ac:plain-text-body></ac:structured-macro>`+"\n%s", html.EscapeString(embed), p)
	})
}
