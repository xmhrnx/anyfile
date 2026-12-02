package ui

import _ "embed"

// iconPNG is the app icon, drawn once at design time (256×256).
//
//go:embed assets/icon.png
var iconPNG []byte

// licensesJSON lists the licenses of the modules AnyFile is built
// from. `giode licenses` writes it; Settings shows it.
//
//go:embed licenses.json
var licensesJSON []byte
