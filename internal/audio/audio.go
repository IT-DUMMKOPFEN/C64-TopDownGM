// Package audio plays the sounds of the program (16 bit mono at 44100 Hz) through the operating
// system: Core Audio (AudioQueue) on macOS, waveOut on Windows and PipeWire, PulseAudio or ALSA
// (pw-cat, paplay or aplay) on Linux. Everything is pure Go; when no sound output is found the
// program stays silent.
package audio

import "sync"

// Rate: samples per second.
const Rate = 44100

var (
	mu      sync.Mutex
	queue   []int16
	once    sync.Once
	failed  error
	running bool
	backend string // the output in use (for the sound test)
)

// Backend: the name of the sound output ("" when there is none).
func Backend() string { ensure(); return backend }

func ensure() bool {
	once.Do(func() {
		failed = start()
		running = failed == nil
	})
	return running
}

// Available reports whether sound can be played (it starts the output the first time).
func Available() bool { return ensure() }

// Error: why there is no sound (nil when there is).
func Error() error { ensure(); return failed }

// Play replaces what is playing with these samples (for listening to one sound).
func Play(s []int16) {
	if !ensure() {
		return
	}
	mu.Lock()
	queue = append(queue[:0], s...)
	mu.Unlock()
}

// Push adds samples to the end (a stream, for example the game test); at most a second is kept.
func Push(s []int16) {
	if !ensure() {
		return
	}
	mu.Lock()
	queue = append(queue, s...)
	if len(queue) > Rate {
		queue = append(queue[:0], queue[len(queue)-Rate:]...)
	}
	mu.Unlock()
}

// Queued: samples not played yet.
func Queued() int {
	mu.Lock()
	defer mu.Unlock()
	return len(queue)
}

// Stop: silence at once.
func Stop() {
	mu.Lock()
	queue = queue[:0]
	mu.Unlock()
}

// pull fills dst (silence when nothing is queued); called by the output.
func pull(dst []int16) {
	mu.Lock()
	n := copy(dst, queue)
	queue = append(queue[:0], queue[n:]...)
	mu.Unlock()
	for i := n; i < len(dst); i++ {
		dst[i] = 0
	}
}
