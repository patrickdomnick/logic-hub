package core

const (
	NumThemes        = 4
	NumPaletteColors = 6
)

// ThemePalettes holds shared sRGB (0..1) visual palettes across all games.
// Shaders apply toLinear() once before lighting.
// Indices:
//   0: sky top
//   1: horizon / frame
//   2: board deck / slate
//   3: dormant piece / neutral base
//   4: satisfied / active accent
//   5: highlight / selection / shockwave gold
var ThemePalettes = [NumThemes][NumPaletteColors][4]float32{
	// 0: Jewel Atelier (Midnight Slate + Warm Sapphire + Champagne Gold)
	{
		{0.08, 0.11, 0.19, 1.0},
		{0.16, 0.21, 0.34, 1.0},
		{0.19, 0.23, 0.31, 1.0},
		{0.26, 0.31, 0.42, 1.0},
		{0.18, 0.78, 0.96, 1.0},
		{0.98, 0.76, 0.28, 1.0},
	},
	// 1: Cyber Arcade (Deep Indigo + Neon Magenta + Electric Cyan)
	{
		{0.06, 0.05, 0.16, 1.0},
		{0.15, 0.10, 0.32, 1.0},
		{0.14, 0.13, 0.24, 1.0},
		{0.27, 0.22, 0.40, 1.0},
		{0.96, 0.28, 0.72, 1.0},
		{0.20, 0.95, 0.88, 1.0},
	},
	// 2: Sunlit Studio (Warm Cream-Teal + Terracotta + Emerald)
	{
		{0.13, 0.22, 0.26, 1.0},
		{0.26, 0.37, 0.40, 1.0},
		{0.28, 0.31, 0.33, 1.0},
		{0.38, 0.40, 0.42, 1.0},
		{0.22, 0.88, 0.62, 1.0},
		{0.99, 0.56, 0.32, 1.0},
	},
	// 3: Cathedral Glass (Velvet Plum + Ruby + Amber Rose)
	{
		{0.12, 0.07, 0.15, 1.0},
		{0.25, 0.14, 0.28, 1.0},
		{0.22, 0.18, 0.25, 1.0},
		{0.34, 0.27, 0.37, 1.0},
		{0.98, 0.64, 0.22, 1.0},
		{0.96, 0.36, 0.52, 1.0},
	},
}
