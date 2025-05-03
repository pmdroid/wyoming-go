package audio

import (
	"github.com/ebitengine/oto/v3"
	"io"
	"os"
	"time"
)

func OpenWAV(otoCtx *oto.Context, filePath string) (*oto.Player, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}

	_, err = f.Seek(44, io.SeekStart)
	if err != nil {
		return nil, err
	}
	
	player := otoCtx.NewPlayer(f)
	player.Play()

	go func() {
		for {
			if !player.IsPlaying() {
				f.Close()
			}

			time.Sleep(1 * time.Second)
		}
	}()

	return player, nil
}
