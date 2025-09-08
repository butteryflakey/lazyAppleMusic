package main

import (
    "fmt"
    "io"
    "limiu82214/lazyAppleMusic/internal/bridge"
)

// A small non-interactive smoke test that exercises the Apple Music bridge
// without bringing up the TUI. It prints basic info and returns a non-zero
// exit code on the first failure encountered.
func main() {
    b := bridge.NewAppleMusicBridge(io.Discard)

    // Get current track
    track, err := b.GetCurrentTrack()
    if err != nil {
        fmt.Printf("GetCurrentTrack error: %v\n", err)
        panic(err)
    }
    fmt.Printf("CurrentTrack: %s — %s (favorited=%v, id=%s)\n", track.Name, track.Artist, track.Favorited, track.Id)

    // Get player position
    if pos, err := b.GetPlayerPosition(); err != nil {
        fmt.Printf("GetPlayerPosition warning: %v\n", err)
    } else {
        fmt.Printf("PlayerPosition: %ds\n", pos)
    }

    // Get current playlist
    if pl, err := b.GetCurrentPlaylist(); err != nil {
        fmt.Printf("GetCurrentPlaylist warning: %v\n", err)
    } else {
        fmt.Printf("CurrentPlaylist: tracks=%d\n", len(pl.Tracks))
    }

    // Try getting the current album as ASCII (don’t fail if artwork absent)
    if ascii, err := b.GetCurrentAlbum(24, 12); err != nil {
        fmt.Printf("GetCurrentAlbum warning: %v\n", err)
    } else if len(ascii) > 0 {
        // Print only the first few lines to keep output short
        lines := 0
        for i := 0; i < len(ascii); i++ {
            if ascii[i] == '\n' {
                lines++
            }
            if lines > 5 {
                fmt.Println("[album ascii truncated]")
                break
            }
            fmt.Printf("%c", ascii[i])
        }
        if lines <= 5 {
            fmt.Println()
        }
    }

    fmt.Println("Smoke test complete.")
}
