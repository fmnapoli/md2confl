// Copyright 2026 md2confl contributors
// SPDX-License-Identifier: Apache-2.0

package parser

import (
	"strings"
	"testing"
)

func TestVideoEmbedURL(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"https://drive.google.com/file/d/1AbC_d-9/view", "https://drive.google.com/file/d/1AbC_d-9/preview"},
		{"https://drive.google.com/file/d/1AbC_d-9/view?usp=sharing", "https://drive.google.com/file/d/1AbC_d-9/preview"},
		{"https://drive.google.com/file/d/1AbC_d-9", "https://drive.google.com/file/d/1AbC_d-9/preview"},
		{"https://drive.google.com/file/d/1AbC_d-9/preview", "https://drive.google.com/file/d/1AbC_d-9/preview"},
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=10", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		{"https://youtu.be/dQw4w9WgXcQ", "https://www.youtube.com/embed/dQw4w9WgXcQ"},
		// não são vídeo
		{"https://drive.google.com/drive/folders/1AbC", ""},
		{"https://docs.google.com/document/d/1AbC/edit", ""},
		{"http://drive.google.com/file/d/1AbC/view", ""},
		{"https://www.youtube.com/watch?v=<x>", ""},
		{"https://example.com/file/d/1AbC/view", ""},
	}
	for _, tt := range tests {
		if got := videoEmbedURL(tt.in); got != tt.want {
			t.Errorf("videoEmbedURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestConvertToStorageFormatEmbedVideo(t *testing.T) {
	const md = "Intro.\n\n[Vídeo: logs (0:51)](https://drive.google.com/file/d/1AbC_d-9/view)\n\n" +
		"Veja [este vídeo](https://drive.google.com/file/d/2XyZ/view) no meio do texto.\n\n" +
		"<https://youtu.be/dQw4w9WgXcQ>\n\n" +
		"- [na lista](https://drive.google.com/file/d/3Lst/view)\n"

	off, err := ConvertToStorageFormat([]byte(md))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(off, `ac:name="html"`) {
		t.Errorf("sem a opção não deve embutir:\n%s", off)
	}

	on, err := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{EmbedVideo: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`src="https://drive.google.com/file/d/1AbC_d-9/preview"`,
		`<p><a href="https://drive.google.com/file/d/1AbC_d-9/view">Vídeo: logs (0:51)</a></p>`,
		`src="https://www.youtube.com/embed/dQw4w9WgXcQ"`,
	} {
		if !strings.Contains(on, want) {
			t.Errorf("faltou %q em:\n%s", want, on)
		}
	}
	for _, absent := range []string{"file/d/2XyZ/preview", "file/d/3Lst/preview"} {
		if strings.Contains(on, absent) {
			t.Errorf("link no meio do texto ou em lista não deve virar player (%s):\n%s", absent, on)
		}
	}
	if n := strings.Count(on, `ac:name="html"`); n != 2 {
		t.Errorf("esperava 2 players, veio %d", n)
	}
}

var longText = strings.Repeat("Texto longo o bastante para a coluna. ", 20)

func TestLayoutVideoColumns(t *testing.T) {
	md := "## Com texto\n\nAntes. " + longText + "\n\n[Vídeo A](https://drive.google.com/file/d/AAA/view)\n\n- item\n\n" +
		"## Só vídeo\n\n[Vídeo B](https://drive.google.com/file/d/BBB/view)\n\n" +
		"## Sem vídeo\n\nTexto.\n"
	got, err := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{EmbedVideo: true})
	if err != nil {
		t.Fatal(err)
	}
	// "Com texto" (texto e vídeo) e "Sem vídeo" (só texto, mas na mesma
	// página): 2 sections. "Só vídeo" fica fora.
	if n := strings.Count(got, `ac:name="section"`); n != 2 {
		t.Fatalf("esperava 2 sections, veio %d:\n%s", n, got)
	}
	sec := got[strings.Index(got, `ac:name="section"`):strings.Index(got, "<h2>Só vídeo</h2>")]
	left := sec[:strings.LastIndex(sec, `ac:name="column"`)]
	right := sec[strings.LastIndex(sec, `ac:name="column"`):]
	if !strings.Contains(left, "<p>Antes. Texto longo") || !strings.Contains(left, "<li>item</li>") || strings.Contains(left, "<iframe") {
		t.Errorf("coluna da esquerda devia ter só o texto:\n%s", left)
	}
	if !strings.Contains(right, "file/d/AAA/preview") || !strings.Contains(right, ">Vídeo A</a>") {
		t.Errorf("coluna da direita devia ter o player e a legenda:\n%s", right)
	}
	if !strings.Contains(got, "file/d/BBB/preview") {
		t.Errorf("trecho só com vídeo mantém o player:\n%s", got)
	}
	if strings.Index(got, "<h2>Com texto</h2>") > strings.Index(got, `ac:name="section"`) {
		t.Errorf("o heading fica fora (acima) da section:\n%s", got)
	}
}

func TestLayoutVideoColumnsShortText(t *testing.T) {
	const md = "## Curto\n\nPouco texto.\n\n[Vídeo](https://drive.google.com/file/d/CCC/view)\n"
	got, err := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{EmbedVideo: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `ac:name="section"`) {
		t.Errorf("texto curto também vai para colunas, para a página ficar uniforme:\n%s", got)
	}
}

func TestLayoutVideoColumnsPageWithoutVideo(t *testing.T) {
	const md = "## A\n\nTexto.\n\n## B\n\nMais texto.\n"
	got, err := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{EmbedVideo: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `ac:name="section"`) {
		t.Errorf("página sem vídeo não muda:\n%s", got)
	}
}

func TestVideoLayoutStacked(t *testing.T) {
	md := "## Objetivo\n\nAntes. " + longText + "\n\n[Vídeo A](https://drive.google.com/file/d/AAA/view)\n\n" +
		"## Passo a passo\n\n1. item\n"
	got, err := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{EmbedVideo: true, VideoLayout: VideoLayoutStacked})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, `ac:name="section"`) || strings.Contains(got, `ac:name="column"`) {
		t.Errorf("stacked não usa colunas:\n%s", got)
	}
	text, player, caption, next := strings.Index(got, "<p>Antes."), strings.Index(got, "file/d/AAA/preview"), strings.Index(got, ">Vídeo A</a>"), strings.Index(got, "<h2>Passo a passo</h2>")
	if text < 0 || player < text || caption < player || next < caption {
		t.Errorf("ordem esperada: texto, player, legenda, próximo heading (%d, %d, %d, %d):\n%s", text, player, caption, next, got)
	}
	if !strings.Contains(got, "max-width:800px") {
		t.Errorf("player empilhado vai até 800 px:\n%s", got)
	}
}

func TestVideoLayoutDefaultIsColumns(t *testing.T) {
	const md = "## Curto\n\nPouco texto.\n\n[Vídeo](https://drive.google.com/file/d/CCC/view)\n"
	for _, layout := range []string{"", VideoLayoutColumns} {
		got, err := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{EmbedVideo: true, VideoLayout: layout})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(got, `ac:name="section"`) || !strings.Contains(got, "max-width:640px") {
			t.Errorf("layout %q devia manter colunas e 640 px:\n%s", layout, got)
		}
	}
}

func TestValidVideoLayout(t *testing.T) {
	for v, want := range map[string]bool{"": true, "columns": true, "stacked": true, "Stacked": false, "below": false} {
		if got := ValidVideoLayout(v); got != want {
			t.Errorf("ValidVideoLayout(%q) = %v, want %v", v, got, want)
		}
	}
}
