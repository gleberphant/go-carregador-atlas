package gocarregaratlas

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

const atlasJSONValido = `{
  "frames": {
    "gato/parado/0": {
      "frame": { "x": 0, "y": 0, "w": 50, "h": 99 },
      "rotated": false,
      "trimmed": true,
      "spriteSourceSize": { "x": 25, "y": 12, "w": 50, "h": 99 },
      "sourceSize": { "w": 109, "h": 111 },
      "pivot": { "x": 0.5, "y": 0.5 }
    },
    "gato/andar/0": {
      "frame": { "x": 50, "y": 0, "w": 64, "h": 80 },
      "rotated": true,
      "trimmed": false,
      "spriteSourceSize": { "x": 0, "y": 0, "w": 64, "h": 80 },
      "sourceSize": { "w": 64, "h": 80 },
      "pivot": { "x": 0.25, "y": 0.75 }
    }
  },
  "meta": {
    "app": "http://free-tex-packer.com",
    "version": "0.6.7",
    "image": "sprite-atlas.png",
    "format": "RGBA8888",
    "size": { "w": 1024, "h": 1024 }
  }
}`

func criarArquivoTemp(t *testing.T, nome, conteudo string) string {
	t.Helper()
	caminho := filepath.Join(t.TempDir(), nome)
	if err := os.WriteFile(caminho, []byte(conteudo), 0644); err != nil {
		t.Fatalf("erro ao criar arquivo temporário: %v", err)
	}
	return caminho
}

func TestLoadAtlas_Valido(t *testing.T) {
	caminho := criarArquivoTemp(t, "atlas.json", atlasJSONValido)

	var dados PackageData
	if err := dados.LoadAtlas(caminho); err != nil {
		t.Fatalf("LoadAtlas retornou erro inesperado: %v", err)
	}

	// Verifica metadados
	if dados.Meta.App != "http://free-tex-packer.com" {
		t.Errorf("Meta.App = %q, esperado %q", dados.Meta.App, "http://free-tex-packer.com")
	}
	if dados.Meta.Version != "0.6.7" {
		t.Errorf("Meta.Version = %q, esperado %q", dados.Meta.Version, "0.6.7")
	}
	if dados.Meta.Image != "sprite-atlas.png" {
		t.Errorf("Meta.Image = %q, esperado %q", dados.Meta.Image, "sprite-atlas.png")
	}
	if dados.Meta.Format != "RGBA8888" {
		t.Errorf("Meta.Format = %q, esperado %q", dados.Meta.Format, "RGBA8888")
	}
	if dados.Meta.Size.W != 1024 || dados.Meta.Size.H != 1024 {
		t.Errorf("Meta.Size = (%d, %d), esperado (1024, 1024)", dados.Meta.Size.W, dados.Meta.Size.H)
	}

	// Verifica quantidade de frames
	if len(dados.Frames) != 2 {
		t.Fatalf("len(Frames) = %d, esperado 2", len(dados.Frames))
	}

	// Verifica todos os campos do primeiro frame
	f1, ok := dados.Frames["gato/parado/0"]
	if !ok {
		t.Fatal("frame \"gato/parado/0\" não encontrado")
	}

	esperadoFrame := Rect{X: 0, Y: 0, W: 50, H: 99}
	if f1.Frame != esperadoFrame {
		t.Errorf("Frame = %+v, esperado %+v", f1.Frame, esperadoFrame)
	}

	esperadoSpriteSource := Rect{X: 25, Y: 12, W: 50, H: 99}
	if f1.SpriteSourceSize != esperadoSpriteSource {
		t.Errorf("SpriteSourceSize = %+v, esperado %+v", f1.SpriteSourceSize, esperadoSpriteSource)
	}

	esperadoSourceSize := Rect{X: 0, Y: 0, W: 109, H: 111}
	if f1.SourceSize != esperadoSourceSize {
		t.Errorf("SourceSize = %+v, esperado %+v", f1.SourceSize, esperadoSourceSize)
	}

	if f1.Rotated != false {
		t.Errorf("Rotated = %v, esperado false", f1.Rotated)
	}
	if f1.Trimmed != true {
		t.Errorf("Trimmed = %v, esperado true", f1.Trimmed)
	}
	if f1.Pivot.X != 0.5 || f1.Pivot.Y != 0.5 {
		t.Errorf("Pivot = (%v, %v), esperado (0.5, 0.5)", f1.Pivot.X, f1.Pivot.Y)
	}

	// Verifica o segundo frame (com rotated: true e pivot diferente)
	f2, ok := dados.Frames["gato/andar/0"]
	if !ok {
		t.Fatal("frame \"gato/andar/0\" não encontrado")
	}
	if f2.Rotated != true {
		t.Errorf("Rotated = %v, esperado true", f2.Rotated)
	}
	if f2.Pivot.X != 0.25 || f2.Pivot.Y != 0.75 {
		t.Errorf("Pivot = (%v, %v), esperado (0.25, 0.75)", f2.Pivot.X, f2.Pivot.Y)
	}
}

func TestLoadAtlas_ArquivoInexistente(t *testing.T) {
	caminhoInexistente := filepath.Join(t.TempDir(), "nao-existe.json")

	var dados PackageData
	err := dados.LoadAtlas(caminhoInexistente)
	if err == nil {
		t.Fatal("esperado erro para arquivo inexistente, obtido nil")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("esperado erro envolvendo os.ErrNotExist, obtido: %v", err)
	}

	if len(dados.Frames) != 0 {
		t.Errorf("esperado 0 frames para arquivo inexistente, obtido %d", len(dados.Frames))
	}
	if dados.Meta.Image != "" {
		t.Errorf("esperado Meta.Image vazio, obtido %q", dados.Meta.Image)
	}
}

func TestLoadAtlas_JSONInvalido(t *testing.T) {
	caminho := criarArquivoTemp(t, "invalido.json", `{ "frames": [invalido `)

	var dados PackageData
	err := dados.LoadAtlas(caminho)
	if err == nil {
		t.Fatal("esperado erro para JSON inválido, obtido nil")
	}

	if len(dados.Frames) != 0 {
		t.Errorf("esperado 0 frames para JSON inválido, obtido %d", len(dados.Frames))
	}
}

func TestPrintFrames(t *testing.T) {
	caminho := criarArquivoTemp(t, "atlas.json", atlasJSONValido)

	var dados PackageData
	if err := dados.LoadAtlas(caminho); err != nil {
		t.Fatalf("LoadAtlas retornou erro inesperado: %v", err)
	}

	// Garante que PrintFrames executa sem panic (tanto populado quanto vazio)
	dados.PrintFrames()

	var vazio PackageData
	vazio.PrintFrames()
}
