# go-carregador-atlas (`package gocarregaratlas`)

Pacote Go sem dependências externas para carregar arquivos JSON de atlas gerados pelo [Free Texture Packer](https://free-tex-packer.com/) em structs Go.

Por utilizar apenas a biblioteca padrão do Go, pode ser usado em conjunto com qualquer engine ou biblioteca gráfica (Raylib, Ebitengine, SDL, etc.).

## Instalação

```bash
go get github.com/gleberphant/go-carregador-atlas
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
	"log"

	gocarregaratlas "github.com/gleberphant/go-carregador-atlas"
)

func main() {
	var dados gocarregaratlas.PackageData
	if err := dados.LoadAtlas("./recursos/sprite-atlas.json"); err != nil {
		log.Fatal(err)
	}

	// Acessando metadados do atlas
	fmt.Println("Imagem:", dados.Meta.Image)
	fmt.Println("Tamanho:", dados.Meta.Size.W, "x", dados.Meta.Size.H)

	// Acessando os dados de um frame específico
	frame := dados.Frames["gato/parado/10"]
	fmt.Printf("Recorte: x=%.0f y=%.0f w=%.0f h=%.0f\n",
		frame.Frame.X, frame.Frame.Y, frame.Frame.W, frame.Frame.H,
	)
	fmt.Printf("Pivot: x=%.2f y=%.2f\n", frame.Pivot.X, frame.Pivot.Y)

	// Imprime todos os frames e metadados no terminal (debug)
	dados.PrintFrames()
}
```

## Referência da API

### Structs

- **`PackageData`**: estrutura principal do atlas.
  - `Frames map[string]Frame`: mapa com todos os frames indexados pela chave do sprite.
  - `Meta`: metadados do atlas (`App`, `Version`, `Image`, `Format`, `Size.W`, `Size.H`).
- **`Frame`**: dados de um sprite individual.
  - `Frame Rect`: posição e dimensões do sprite na textura do atlas.
  - `SpriteSourceSize Rect`: posição e tamanho do sprite após o recorte (`trim`).
  - `SourceSize Rect`: dimensões originais do sprite antes do recorte.
  - `Rotated bool`: indica se o sprite foi rotacionado no empacotamento.
  - `Trimmed bool`: indica se bordas transparentes foram removidas.
  - `Pivot`: ponto de pivô normalizado (`X`, `Y` do tipo `float32`).
- **`Rect`**: coordenadas e dimensões (`X`, `Y`, `W`, `H` do tipo `float32`).

### Métodos

- **`(*PackageData).LoadAtlas(atlasPath string) error`**: lê o arquivo JSON no caminho informado e preenche a struct `PackageData`, retornando erro caso ocorra falha na leitura do arquivo ou na decodificação do JSON.
- **`(*PackageData).PrintFrames()`**: exibe os frames e metadados carregados no terminal para depuração.

## Testes

```bash
go test -v ./...
```



## Autor

Desenvolvido por **Handerson Gleber de Lima Cavalcanti** ([@gleberphant](https://github.com/gleberphant)).

Se o projeto lhe ajudou, considere me doar um café :
<a href="http://link.mercadopago.com.br/handersongleber" ><img src="https://img.shields.io/badge/Mercado%20Pago-00B1EA?logo=mercadopago&logoColor=fff&style=flat"></a>
<a href="https://www.paypal.com/donate/?business=GZCPGEVTCZ8VW&no_recurring=0&currency_code=USD" ><img src="https://img.shields.io/badge/PayPal-003087?logo=paypal&logoColor=fff&style=flat"></a>


</div>

## Licença

Distribuído sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.
