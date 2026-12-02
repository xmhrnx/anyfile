package ui

import "github.com/xmhrnx/giode"

// toolbarHeight is the toolbar under the system's title bar, its
// bottom border included.
const toolbarHeight = tabHeight + 1 // dp

// nativeFrame styles the system's title bar and border in the
// toolbar's colors, so the two read as one band: Windows 11 takes every
// color, macOS the title bar's, X11 window managers that read it the
// dark variant.
var nativeFrame = giode.NativeFrame{
	Appearance: giode.FrameAppearanceDark,
	TitleBar:   colSidebar,
	TitleText:  colTextSoft,
	Border:     colBorder,
	Corners:    giode.FrameCornersRound,
}

// toolbar is the band under the title bar: Open file, the opened
// files' tabs and Settings.
func (u *UI) toolbar() giode.Element {
	return giode.Stack(giode.Styles{Width: -1, Background: colSidebar},
		giode.Row(giode.Styles{
			Width: -1, Height: tabHeight, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
			Padding: giode.SymmetricInset(8, 0),
		},
			u.openBtn,
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1, Height: -1}, rawEl(u.tabStrip)),
			u.settingsBtn,
		),
		giode.Box(giode.Styles{Width: -1, Height: 1, Background: colBorder}),
	)
}
