package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"limiu82214/lazyAppleMusic/internal/bridge"
)

func scaleFromEnv(height, width int) int {
	scaleH := 0.40
	scaleW := 0.33
	if v := strings.TrimSpace(os.Getenv("LAM_ALBUM_SCALE_H")); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 && f <= 1 {
			scaleH = f
		}
	}
	if v := strings.TrimSpace(os.Getenv("LAM_ALBUM_SCALE_W")); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 && f <= 1 {
			scaleW = f
		}
	}
	iH := int(float64(height) * scaleH)
	iW := int(float64(width) * scaleW)
	if iW < iH {
		iH = iW
	}
	if iH < 8 {
		iH = 8
	}
	return iH
}

func main() {
	b := bridge.NewAppleMusicBridge(io.Discard)
	tests := []struct{ h, w int }{
		{24, 80},   // classic
		{40, 120},  // medium
		{55, 180},  // wide
		{70, 220},  // very wide
	}
	for _, t := range tests {
		size := scaleFromEnv(t.h, t.w)
		img, err := b.GetCurrentAlbum(size, size)
		if err != nil {
			fmt.Printf("%dx%d -> img:%dx%d ERROR: %v\n", t.w, t.h, size, size, err)
			continue
		}
		fmt.Printf("%dx%d -> img:%dx%d bytes:%d\n", t.w, t.h, size, size, len(img))
	}
}

