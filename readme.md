# sprites (`go-carregar-atlas`)

Pacote Go sem dependências externas para carregar arquivos JSON de atlas gerados pelo [Free Texture Packer](https://free-tex-packer.com/) em structs Go.

Por utilizar apenas a biblioteca padrão do Go, pode ser usado em conjunto com qualquer engine ou biblioteca gráfica (Raylib, Ebitengine, SDL, etc.).

## Instalação

```bash
go get github.com/gleberphant/go-carregar-atlas/sprites
```

## Formato suportado

O pacote lê arquivos exportados pelo **Free Texture Packer** no formato **JSON (Hash)**, onde `frames` é um mapa associando a chave de cada sprite aos seus metadados:

```json
{
  "frames": {
    "gato/parado/10": {
      "frame": { "x": 0, "y": 0, "w": 50, "h": 99 },
      "rotated": false,
      "trimmed": true,
      "spriteSourceSize": { "x": 25, "y": 12, "w": 50, "h": 99 },
      "sourceSize": { "w": 109, "h": 111 },
      "pivot": { "x": 0.5, "y": 0.5 }
    }
  },
  "meta": {
    "app": "http://free-tex-packer.com",
    "version": "0.6.7",
    "image": "sprite-atlas.png",
    "format": "RGBA8888",
    "size": { "w": 1024, "h": 1024 }
  }
}
```

## Como usar

```go
package main

import (
	"fmt"

	"github.com/gleberphant/go-carregar-atlas/sprites"
)

func main() {
	var atlas sprites.AtlasDados
	atlas.CarregarAtlas("./recursos/sprite-atlas.json")

	// Acessando metadados do atlas
	fmt.Println("Imagem:", atlas.Meta.Image)
	fmt.Println("Tamanho:", atlas.Meta.Size.W, "x", atlas.Meta.Size.H)

	// Acessando os dados de um frame específico
	frame := atlas.Frames["gato/parado/10"]
	fmt.Printf("Recorte: x=%.0f y=%.0f w=%.0f h=%.0f\n",
		frame.Frame.X, frame.Frame.Y, frame.Frame.W, frame.Frame.H,
	)
	fmt.Printf("Pivot: x=%.2f y=%.2f\n", frame.Pivot.X, frame.Pivot.Y)

	// Imprime todos os frames e metadados no terminal (debug)
	atlas.Print()
}
```

## Referência da API

### Structs

- **`AtlasDados`**: estrutura principal do atlas.
  - `Frames map[string]Frame`: mapa com todos os frames indexados pela chave do sprite.
  - `Meta`: metadados do atlas (`App`, `Version`, `Image`, `Format`, `Size.W`, `Size.H`).
- **`Frame`**: dados de um sprite individual.
  - `Frame Retangulo`: posição e dimensões do sprite na textura do atlas.
  - `Rotated bool`: indica se o sprite foi rotacionado no empacotamento.
  - `Trimmed bool`: indica se bordas transparentes foram removidas.
  - `SpriteSourceSize Retangulo`: posição e tamanho do sprite após o recorte (`trim`).
  - `SourceSize Retangulo`: dimensões originais do sprite antes do recorte.
  - `Pivot Pivot`: ponto de pivô normalizado (`X`, `Y`).
- **`Retangulo`**: coordenadas e dimensões (`X`, `Y`, `W`, `H` do tipo `float32`).
- **`Pivot`**: coordenadas do ponto de origem (`X`, `Y` do tipo `float32`).

### Métodos

- **`(*AtlasDados).CarregarAtlas(atlasPath string)`**: lê o arquivo JSON no caminho informado e preenche a struct `AtlasDados`.
- **`(*AtlasDados).Print()`**: exibe os frames e metadados carregados no terminal para depuração.
