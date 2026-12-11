package channel

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const defaultTTSVoice = "es-UY-MateoNeural"

// SynthesizeSpeechToOpus sintetiza texto mediante edge-tts y lo convierte a OGG Opus PTT temporal.
func SynthesizeSpeechToOpus(ctx context.Context, text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("el texto a sintetizar no puede estar vacio")
	}

	voice := os.Getenv("FELIX_TTS_VOICE")
	if voice == "" {
		voice = defaultTTSVoice
	}

	ttsBin := "edge-tts"
	if p, err := exec.LookPath("edge-tts"); err == nil {
		ttsBin = p
	} else if home, _ := os.UserHomeDir(); home != "" {
		localBin := filepath.Join(home, ".local", "bin", "edge-tts")
		if _, err := os.Stat(localBin); err == nil {
			ttsBin = localBin
		}
	}

	ts := time.Now().UnixNano()
	tmpMp3 := filepath.Join(os.TempDir(), fmt.Sprintf("felix_tts_%d.mp3", ts))
	tmpOgg := filepath.Join(os.TempDir(), fmt.Sprintf("felix_voice_%d.ogg", ts))
	defer os.Remove(tmpMp3)

	cmdTTS := exec.CommandContext(ctx, ttsBin, "--voice", voice, "--text", text, "--write-media", tmpMp3)
	if out, err := cmdTTS.CombinedOutput(); err != nil {
		return "", fmt.Errorf("error generando audio TTS: %v (%s)", err, string(out))
	}

	cmdFFmpeg := exec.CommandContext(ctx, "ffmpeg", "-y", "-i", tmpMp3, "-c:a", "libopus", "-b:a", "32k", "-vbr", "on", tmpOgg)
	if out, err := cmdFFmpeg.CombinedOutput(); err != nil {
		_ = os.Remove(tmpOgg)
		return "", fmt.Errorf("error convirtiendo audio a opus: %v (%s)", err, string(out))
	}

	return tmpOgg, nil
}
