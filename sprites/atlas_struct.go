package sprites

//var atlasPNGPath = "./recursos/sprite-atlas.png"
//var atlasJSONPath = "./recursos/sprite-atlas.json"

type AtlasDados struct {
	Frames map[string]Frame `json:"frames,omitempty"`
	Meta   struct {
		App     string `json:"app"`
		Version string `json:"version"`
		Image   string `json:"image"`
		Format  string `json:"format"`
		Size    struct {
			W int `json:"w,omitempty"`
			H int `json:"h,omitempty"`
		} `json:"size,omitempty"`
	} `json:"meta,omitempty"`
}

type Frame struct {
	Frame   Retangulo `json:"frame"`
	Rotated bool      `json:"rotated,omitempty"`
	Trimmed bool      `json:"trimmed,omitempty"`
	//SpriteSourceSize Retangulo `json:"spriteSourceSize"`
	SourceSize Retangulo `json:"sourceSize"`
	Pivot      Pivot     `json:"pivot"`
}

type Retangulo struct {
	X float32 `json:"x,omitempty"`
	Y float32 `json:"y,omitempty"`
	W float32 `json:"w,omitempty"`
	H float32 `json:"h,omitempty"`
}

type Pivot struct {
	X float32 `json:"x,omitempty"`
	Y float32 `json:"y,omitempty"`
}
