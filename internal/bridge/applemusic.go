package bridge

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"limiu82214/lazyAppleMusic/internal/constant"
	"limiu82214/lazyAppleMusic/internal/model"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BigJk/imeji"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/davecgh/go-spew/spew"
)

type PlayerBridge interface {
	PlayPause() tea.Cmd
	Play() tea.Cmd
	Pause() tea.Cmd
	NextTrack() tea.Cmd
	PreviousTrack() tea.Cmd
	SetVolume(volume int) tea.Cmd
	IncreaseVolume() tea.Cmd
	DecreaseVolume() tea.Cmd
	PlayPlaylist(playlistName string) tea.Cmd
	PlayTrackById(id string) tea.Cmd
	FavoriteCurrentTrack() tea.Cmd
	FavoriteTrackByTrackId(id string) tea.Cmd

	// runtime controls
	ForceKitty(enabled bool)

	GetPlayerPosition() (int, error)
	GetCurrentAlbum(width, height int) (string, error)
	GetCurrentTrack() (model.Track, error)
	GetPlaylists() ([]string, error)
	GetCurrentPlaylist() (model.Playlist, error)
}
type appleMusicBridge struct {
	appName       string
	dump          io.Writer
	kittyOverride *bool // nil=auto, true=force kitty, false=force ascii
}

func NewAppleMusicBridge(dump io.Writer) PlayerBridge {
	return &appleMusicBridge{
		appName:       "Music",
		dump:          dump,
		kittyOverride: nil,
	}
}

func (a *appleMusicBridge) log(msg interface{}) {
	if a.dump != nil {

		spew.Fdump(a.dump, msg)
	}
}

func (a *appleMusicBridge) parseAppleRecord(input string) map[string]string {
	re := regexp.MustCompile(`(\w[\w ]*?):\s*([^,]*?)\s*(?:,|$)`)
	matches := re.FindAllStringSubmatch(input, -1)

	result := make(map[string]string)
	for _, m := range matches {
		key := strings.TrimSpace(m[1])
		val := strings.TrimSpace(m[2])
		result[key] = val
	}
	return result
}
func (a *appleMusicBridge) appleTrackRecordMap2Track(m map[string]string) model.Track {
	duration, _ := strconv.ParseFloat(m["duration"], 64)
	playedCount, _ := strconv.Atoi(m["played count"])

	track := model.Track{
		Id:          m["persistent ID"],
		Name:        m["name"],
		Time:        m["time"],
		Duration:    duration,
		PlayedCount: playedCount,
		Favorited:   m["favorited"] == "true",
		Album:       m["album"],
		AlbumArtist: m["album artist"],
		Artist:      m["artist"],
		Lyrics:      m["lyrics"],
	}
	return track
}

func (a *appleMusicBridge) GetCurrentTrack() (model.Track, error) {
    nullTrack := model.Track{Name: "No Track Playing"}
    script := fmt.Sprintf(`tell application "%s"
    if not (exists current track) then return "missing"
    set t to current track

    set _name to ""
    set _time to ""
    set _duration to ""
    set _playedCount to ""
    set _favorited to ""
    set _album to ""
    set _albumArtist to ""
    set _artist to ""
    set _lyrics to ""
    set _pid to ""

    try
        set _name to name of t
    end try
    try
        set _time to time of t
    end try
    try
        set _duration to (duration of t as string)
    end try
    try
        set _playedCount to (played count of t as string)
    end try
    try
        set _favorited to (favorited of t as string)
    end try
    try
        set _album to album of t
    end try
    try
        set _albumArtist to album artist of t
    end try
    try
        set _artist to artist of t
    end try
    try
        set _lyrics to lyrics of t
    end try
    try
        set _pid to persistent ID of t
    end try

    return "name:" & _name & ", time:" & _time & ", duration:" & _duration & ", played count:" & _playedCount & ", favorited:" & _favorited & ", album:" & _album & ", album artist:" & _albumArtist & ", artist:" & _artist & ", lyrics:" & _lyrics & ", persistent ID:" & _pid
end tell`, a.appName)
    cmd := exec.Command("osascript", "-e", script)
    output, err := cmd.Output()
    if err != nil {
        // Temporarily return the actual error for debugging
        return nullTrack, fmt.Errorf("AppleScript error: %v", err)
    }

    out := strings.TrimSpace(string(output))
    if out == "missing" || out == "" {
        return nullTrack, nil
    }

    track := a.appleTrackRecordMap2Track(a.parseAppleRecord(out))
    return track, nil
}

func (a *appleMusicBridge) PlayPause() tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s" to playpause`, a.appName))
		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error toggling play/pause: %v", err.Error()))
			return err
		}
		return nil
	}
}

func (a *appleMusicBridge) Play() tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s" to play`, a.appName))
		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error playing track: %v", err.Error()))
			return err
		}
		return nil
	}
}

func (a *appleMusicBridge) Pause() tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s" to pause`, a.appName))
		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error pausing track: %v", err.Error()))
			return err
		}
		return nil
	}
}

func (a *appleMusicBridge) NextTrack() tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s" to next track`, a.appName))
		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error skipping to next track: %v", err.Error()))
			return err
		}

		return constant.EventTrackChanged{}
	}
}

func (a *appleMusicBridge) PreviousTrack() tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s" to previous track`, a.appName))
		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error skipping to previous track: %v", err.Error()))
			return err
		}

		return constant.EventTrackChanged{}
	}
}

func (a *appleMusicBridge) SetVolume(volume int) tea.Cmd {
	return func() tea.Msg {
		if volume < 0 || volume > 100 {
			return fmt.Errorf("volume must be between 0 and 100")
		}

		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s" to set sound volume to %d`, a.appName, volume))
		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error setting volume: %v", err.Error()))
			return err
		}
		return nil
	}
}

func (a *appleMusicBridge) IncreaseVolume() tea.Cmd {
	return func() tea.Msg {
		script := fmt.Sprintf(`
		tell application "%s"
			set currentVolume to sound volume
			set sound volume to (currentVolume + 10)
		end tell
		`, a.appName)
		cmd := exec.Command("osascript", "-e", script)

		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error increasing volume: %v", err.Error()))
			return err
		}
		return nil
	}
}

func (a *appleMusicBridge) DecreaseVolume() tea.Cmd {
	return func() tea.Msg {
		script := fmt.Sprintf(`
		tell application "%s"
			set currentVolume to sound volume
			set sound volume to (currentVolume - 10)
		end tell
		`, a.appName)
		cmd := exec.Command("osascript", "-e", script)

		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error decreasing volume: %v", err.Error()))
			return err
		}
		return nil
	}
}

func (a *appleMusicBridge) PlayPlaylist(playlistName string) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s" to play playlist "%s"`, a.appName, playlistName))
		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error playing playlist '%s': %v", playlistName, err.Error()))
			return err
		}
		return nil
	}
}

func (a *appleMusicBridge) PlayTrackById(id string) tea.Cmd {
	return func() tea.Msg {
		script := fmt.Sprintf(`set targetID to "%s"
			set foundTrack to missing value
			tell application "%s"
				repeat with p in every playlist
					try
						set foundTrack to (first track of p whose persistent ID is targetID)
						if foundTrack is not missing value then
							exit repeat
						end if
					end try
				end repeat

				if foundTrack is not missing value then
					play foundTrack
					return "播放「" & (get name of foundTrack) & "」！"
				else
					return "錯誤：找不到 persistent ID 為 " & targetID & " 的歌曲。"
				end if
			end tell`, id, a.appName)

		cmd := exec.Command("osascript", "-e", script)

		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error play track byid: %v", err))
			return err
		}

		return constant.EventTrackChanged{}
	}
}

func (a *appleMusicBridge) FavoriteCurrentTrack() tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "%s"
			set aTrack to current track
			set persistentId to persistent ID of aTrack
			if favorited of aTrack then
				set favorited of aTrack to false
			else
				set favorited of aTrack to true
			end if
		end tell
		return persistentId
		`, a.appName))
		output, err := cmd.Output()
		if err != nil {
			a.log(fmt.Sprintf("Error favoriting track: %v", err.Error()))
			return err
		}

		return constant.EventFavoriteTrackId(strings.TrimSpace(string(output)))
	}
}

func (a *appleMusicBridge) FavoriteTrackByTrackId(id string) tea.Cmd {
	return func() tea.Msg {
		script := fmt.Sprintf(`set targetID to "%s"
			set foundTrack to missing value
			tell application "%s"
				repeat with p in every playlist
					try
						set foundTrack to (first track of p whose persistent ID is targetID)
						if foundTrack is not missing value then
							exit repeat
						end if
					end try
				end repeat

				if foundTrack is not missing value then
					if favorited of foundTrack then
						set favorited of foundTrack to false
					else
						set favorited of foundTrack to true
					end if
					return "成功將歌曲「" & (get name of foundTrack) & "」加入收藏！"
				else
					return "錯誤：找不到 persistent ID 為 " & targetID & " 的歌曲。"
				end if
			end tell`, id, a.appName)

		cmd := exec.Command("osascript", "-e", script)

		if err := cmd.Run(); err != nil {
			a.log(fmt.Sprintf("Error favoriting track byid: %v", err))
			return err
		}

		return constant.EventFavoriteTrackId(id)
	}
}

func (a *appleMusicBridge) GetPlaylists() ([]string, error) {
	// Return only user playlists and exclude the Library to avoid accidental selection
	// of the entire library as a playlist (which can be massive).
	script := fmt.Sprintf(`
	tell application "%s"
		set outNames to {}
		repeat with p in user playlists
			try
				if (class of p is not library playlist) then set end of outNames to (name of p)
			on error
				-- ignore
			end try
		end repeat
		return outNames as string
	end tell`, a.appName)

	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		a.log(fmt.Sprintf("Error getting playlists: %v", err.Error()))
		return nil, err
	}

	// Convert output to string and split by comma
	playlists := strings.Split(strings.TrimSpace(string(output)), ", ")
	playlistNames := []string{}
	for _, name := range playlists {
		name = strings.TrimSpace(name)
		if name != "" {
			playlistNames = append(playlistNames, name)
		}
	}
	return playlistNames, nil
}

// FIXME: if is big list, it will be slow
func (a *appleMusicBridge) GetCurrentPlaylist() (model.Playlist, error) {
    // Limit how many tracks we enumerate to avoid very slow AppleScript loops on large playlists.
    // Also enforce a timeout so the call cannot block the UI/smoke test indefinitely.
    const maxTracks = 50

    osa := fmt.Sprintf(`
    tell application "%s"
        try
            set currentList to current playlist

            -- If current playlist is the Library, skip enumeration entirely
            try
                if (class of currentList is library playlist) then return ""
            end try

            set output to ""

            set totalCount to 0
            try
                set totalCount to count of tracks of currentList
            end try
            if totalCount = 0 then return ""

            set endIndex to %d
            if totalCount < endIndex then set endIndex to totalCount

            repeat with i from 1 to endIndex
                set t to track i of currentList

                set _name to ""
                set _time to ""
                set _duration to ""
                set _playedCount to ""
                set _favorited to ""
                set _album to ""
                set _albumArtist to ""
                set _artist to ""
                set _lyrics to ""
                set _pid to ""

                try
                    set _name to name of t
                end try
                try
                    set _time to time of t
                end try
                try
                    set _duration to (duration of t as string)
                end try
                try
                    set _playedCount to (played count of t as string)
                end try
                try
                    set _favorited to (favorited of t as string)
                end try
                try
                    set _album to album of t
                end try
                try
                    set _albumArtist to album artist of t
                end try
                try
                    set _artist to artist of t
                end try
                try
                    set _lyrics to lyrics of t
                end try
                try
                    set _pid to persistent ID of t
                end try

                set output to output & ("name:" & _name & ", time:" & _time & ", duration:" & _duration & ", played count:" & _playedCount & ", favorited:" & _favorited & ", album:" & _album & ", album artist:" & _albumArtist & ", artist:" & _artist & ", lyrics:" & _lyrics & ", persistent ID:" & _pid & "######")
            end repeat
            return output
        on error
            return ""
        end try
    end tell
    `, a.appName, maxTracks)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    cmd := exec.CommandContext(ctx, "osascript", "-e", osa)

    output, err := cmd.Output()
    if err != nil {
        if ctx.Err() == context.DeadlineExceeded {
            return model.Playlist{}, fmt.Errorf("error getting current playlist: timed out after %s", 5*time.Second)
        }
        return model.Playlist{}, fmt.Errorf("error getting current playlist: %v", err)
    }

    if len(output) == 0 {
        return model.Playlist{}, nil
    }

    trackStrList := strings.Split(string(output), "######")
    if len(trackStrList) > 0 {
        trackStrList = trackStrList[:len(trackStrList)-1]
    }
    playlist := model.Playlist{}
    for _, trackStr := range trackStrList {
        m := a.parseAppleRecord(trackStr)
        if len(m) == 0 {
            continue
        }
        playlist.Tracks = append(playlist.Tracks, a.appleTrackRecordMap2Track(m))
    }

    return playlist, nil
}

func (a *appleMusicBridge) GetPlayerPosition() (int, error) {
    cmd := exec.Command("osascript", "-e", fmt.Sprintf(`
        tell application "%s"
            try
                set playerPosition to player position
            on error
                return "missing value"
            end try
        end tell
        return playerPosition
    `, a.appName))

    output, err := cmd.Output()
    if err != nil {
        return 0, fmt.Errorf("error getting player position: %v", err)
    }

    out := strings.TrimSpace(string(output))
    if out == "missing value" || out == "" {
        return 0, nil
    }

    position, err := strconv.ParseFloat(out, 64)
    if err != nil {
        return 0, fmt.Errorf("error parsing player position: %v", err)
    }

    return int(position), nil
}

// TODO: cache album img
// TODO: check img exist
func (a *appleMusicBridge) ForceKitty(enabled bool) {
	// Set runtime override
	if enabled {
		v := true
		a.kittyOverride = &v
	} else {
		v := false
		a.kittyOverride = &v
	}
}

func supportsKittyGraphics(override *bool) bool {
	// Runtime override first
	if override != nil {
		return *override
	}
	// Explicit opt-in via env
	if os.Getenv("LAM_KITTY") == "1" || os.Getenv("LAM_FORCE_KITTY") == "1" {
		return true
	}
	term := strings.ToLower(os.Getenv("TERM"))
	termProgram := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	// Common indicators
	if strings.Contains(term, "xterm-kitty") { // kitty terminal
		return true
	}
	if strings.Contains(termProgram, "ghostty") { // Ghostty implements Kitty graphics
		return true
	}
	if strings.Contains(termProgram, "warp") { // Warp implements Kitty graphics
		return true
	}
	// Fallback heuristic: some terminals export KITTY_WINDOW_ID when compatible
	if os.Getenv("KITTY_WINDOW_ID") != "" {
		return true
	}
	return false
}

func kittyImageFromFile(filePath string, widthCells, heightCells int) (string, error) {
    // Prefer chafa if available to generate proper Kitty image sequences.
    if _, err := exec.LookPath("chafa"); err == nil {
        // chafa will output the correct Kitty graphics escape sequences
        // -f kitty: kitty graphics protocol
        // -s WxH: size in terminal cells
        cmd := exec.Command("chafa", "-f", "kitty", "-s", fmt.Sprintf("%dx%d", widthCells, heightCells), filePath)
        var out bytes.Buffer
        var stderr bytes.Buffer
        cmd.Stdout = &out
        cmd.Stderr = &stderr
        if err := cmd.Run(); err == nil {
            return out.String(), nil
        }
        // If chafa failed, fall through to ASCII fallback
    }
    return "", fmt.Errorf("kitty not available")
}

func (a *appleMusicBridge) GetCurrentAlbum(width, height int) (string, error) {
    filePath := "/tmp/cover.jpg"
    out, err := exec.Command("osascript", "-e", fmt.Sprintf(`
        set tmpPath to POSIX file "%s"
        tell application "%s"
            if not (exists current track) then return "No Artwork"
            set aTrack to current track
            set ac to 0
            try
                set ac to count of artworks of aTrack
            end try
            if ac = 0 then return "No Artwork"
            set artData to data of artwork 1 of aTrack
        end tell
        set outFile to open for access tmpPath with write permission
        try
            set eof outFile to 0
            write artData to outFile
        end try
        close access outFile
        return POSIX path of tmpPath
    `, filePath, a.appName)).Output()

    if err != nil {
        spew.Fdump(a.dump, "Error getting current album artwork:", err)
        return "", fmt.Errorf("error getting current album artwork: %v", err)
    }

    if strings.Contains(string(out), "No Artwork") {
        return "No Artwork", nil
    }

    // If terminal supports Kitty graphics, try to render using Kitty protocol
    if supportsKittyGraphics(a.kittyOverride) {
        if img, err := kittyImageFromFile(filePath, width, height); err == nil {
            return img, nil
        }
    }

    // Fallback to ANSI art in truecolor
    asciiWidth := width * 2 // imeji expects wider width for aspect ratio in text mode
    sizeOpt := imeji.WithResize(asciiWidth, height)
    text, err := imeji.FileString(
        filePath,
        sizeOpt,
        imeji.WithTrueColor(), // 24-bit
    )
    if err != nil {
        return "", fmt.Errorf("imeji: %w", err)
    }
    return text, nil
}
