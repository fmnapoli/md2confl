// Copyright 2026 md2confl contributors
// SPDX-License-Identifier: Apache-2.0

package parser

import (
	"strings"
	"testing"
)

func TestConvertToStorageFormatOmitHeading(t *testing.T) {
	const md = "# Guia — Instalação & uso\n\nTexto.\n\n## Seção\n\n# Outro H1\n"

	got, err := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{OmitHeading: "Guia — Instalação & uso"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "<h1>Guia") || strings.Contains(got, ">guia--instalacao--uso<") {
		t.Errorf("o H1 igual ao título devia sair, com a âncora:\n%s", got)
	}
	if !strings.HasPrefix(got, "<p>Texto.</p>") {
		t.Errorf("o corpo devia começar no parágrafo:\n%s", got)
	}
	for _, want := range []string{"<h2>Seção</h2>", "<h1>Outro H1</h1>"} {
		if !strings.Contains(got, want) {
			t.Errorf("faltou %q:\n%s", want, got)
		}
	}

	// Primeiro H1 diferente do título: nada sai.
	other, _ := ConvertToStorageFormatWithOptions([]byte(md), StorageOptions{OmitHeading: "Outro H1"})
	if !strings.Contains(other, "<h1>Guia") || !strings.Contains(other, "<h1>Outro H1</h1>") {
		t.Errorf("só o primeiro H1 é candidato; com título diferente, nada muda:\n%s", other)
	}

	// Marcação no H1 não atrapalha a comparação.
	code, _ := ConvertToStorageFormatWithOptions([]byte("# O `kubectl`\n\nx\n"), StorageOptions{OmitHeading: "O `kubectl`"})
	if strings.Contains(code, "<h1>") {
		t.Errorf("H1 com código devia sair:\n%s", code)
	}

	// Sem a opção, nada muda.
	off, _ := ConvertToStorageFormat([]byte(md))
	if !strings.Contains(off, "<h1>Guia") {
		t.Errorf("sem a opção o H1 fica:\n%s", off)
	}
}
