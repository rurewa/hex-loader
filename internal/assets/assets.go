package assets

import "embed"

//go:embed hex-loader.png
var IconPNG []byte

//go:embed translations
var Translations embed.FS
