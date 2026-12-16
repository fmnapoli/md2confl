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
		`<iframe src="https://drive.google.com/file/d/1AbC_d-9/preview"`,
		`<p><a href="https://drive.google.com/file/d/1AbC_d-9/view">Vídeo: logs (0:51)</a></p>`,
		`<iframe src="https://www.youtube.com/embed/dQw4w9WgXcQ"`,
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
