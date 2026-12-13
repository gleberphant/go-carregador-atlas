package gocarregaratlas

type PackageData struct {
	Frames map[string]Frame `json:"frames,omitempty"`
	Meta   struct {
		App     string `json:"app"`
		Version string `json:"version"`
		Image   string `json:"image"`
		Format  string `json:"format"`
		Size    struct {
			W int `json:"w,omitempty"`
			H int `json:"h,omitempty"`
		} `json:"size"`
	} `json:"meta"`
}

type Frame struct {
	Frame            Rect `json:"frame"`
	SpriteSourceSize Rect `json:"spriteSourceSize"`
	SourceSize       Rect `json:"sourceSize"`
	Rotated          bool `json:"rotated,omitempty"`
	Trimmed          bool `json:"trimmed,omitempty"`
	Pivot            struct {
		X float32 `json:"x,omitempty"`
		Y float32 `json:"y,omitempty"`
	} `json:"pivot"`
}

type Rect struct {
	X float32 `json:"x,omitempty"`
	Y float32 `json:"y,omitempty"`
	W float32 `json:"w,omitempty"`
	H float32 `json:"h,omitempty"`
}
