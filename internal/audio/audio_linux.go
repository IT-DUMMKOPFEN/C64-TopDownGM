package audio

import (
	"errors"
	"io"
	"os/exec"
	"unsafe"
)

// start runs the first sound player that is installed and feeds it through a pipe.
func start() error {
	players := [][]string{
		{"pw-cat", "--playback", "--rate", "44100", "--channels", "1", "--format", "s16", "--latency", "60ms", "-"},
		{"paplay", "--raw", "--rate=44100", "--channels=1", "--format=s16le", "--latency-msec=60"},
		{"aplay", "-q", "-t", "raw", "-f", "S16_LE", "-r", "44100", "-c", "1", "--buffer-time=60000"},
	}
	for _, p := range players {
		path, err := exec.LookPath(p[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, p[1:]...)
		in, err := cmd.StdinPipe()
		if err != nil {
			continue
		}
		if err := cmd.Start(); err != nil {
			continue
		}
		go feed(in, cmd)
		backend = p[0]
		return nil
	}
	return errors.New("no sound player found (pw-cat, paplay or aplay)")
}

func feed(w io.WriteCloser, cmd *exec.Cmd) {
	buf := make([]int16, 441) // 10 ms; the pipe blocks while the player is full
	for {
		pull(buf)
		b := unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), len(buf)*2)
		if _, err := w.Write(b); err != nil {
			_ = cmd.Wait()
			mu.Lock()
			running = false
			mu.Unlock()
			return
		}
	}
}
