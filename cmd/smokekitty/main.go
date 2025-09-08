package main

import (
	"fmt"
	"io"
	"strings"

	"limiu82214/lazyAppleMusic/internal/bridge"
)

func hasKitty(s string) bool {
	return strings.Contains(s, "\x1b_G") || strings.Contains(s, "\u001b_G")
}

func main() {
	b := bridge.NewAppleMusicBridge(io.Discard)

	// Force kitty on
	b.ForceKitty(true)
	img1, err1 := b.GetCurrentAlbum(16, 16)
	fmt.Printf("force=on err=%v kitty=%v len=%d\n", err1, hasKitty(img1), len(img1))

	// Force kitty off
	b.ForceKitty(false)
	img2, err2 := b.GetCurrentAlbum(16, 16)
	fmt.Printf("force=off err=%v kitty=%v len=%d\n", err2, hasKitty(img2), len(img2))
}

