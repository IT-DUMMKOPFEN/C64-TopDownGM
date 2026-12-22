package audio

import (
	"errors"
	"syscall"
	"time"
	"unsafe"
)

var (
	winmm              = syscall.NewLazyDLL("winmm.dll")
	procWaveOutOpen    = winmm.NewProc("waveOutOpen")
	procWaveOutPrepare = winmm.NewProc("waveOutPrepareHeader")
	procWaveOutWrite   = winmm.NewProc("waveOutWrite")
)

type waveFormatEx struct {
	FormatTag      uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	BitsPerSample  uint16
	Size           uint16
}

type waveHdr struct {
	Data          uintptr
	BufferLength  uint32
	BytesRecorded uint32
	User          uintptr
	Flags         uint32
	Loops         uint32
	Next          uintptr
	Reserved      uintptr
}

const (
	nBuf      = 4
	bufFrames = 1024 // 23 ms each
	whdrDone  = 1
)

var (
	hwo    uintptr
	hdrs   [nBuf]waveHdr
	bufs   [nBuf][]int16
	queued [nBuf]bool
)

func start() error {
	if err := winmm.Load(); err != nil {
		return err
	}
	f := waveFormatEx{FormatTag: 1, Channels: 1, SamplesPerSec: Rate, AvgBytesPerSec: Rate * 2, BlockAlign: 2, BitsPerSample: 16}
	if r, _, _ := procWaveOutOpen.Call(uintptr(unsafe.Pointer(&hwo)), 0xFFFFFFFF, uintptr(unsafe.Pointer(&f)), 0, 0, 0); r != 0 {
		return errors.New("waveOutOpen failed")
	}
	for i := range hdrs {
		bufs[i] = make([]int16, bufFrames)
		hdrs[i] = waveHdr{Data: uintptr(unsafe.Pointer(&bufs[i][0])), BufferLength: bufFrames * 2}
		procWaveOutPrepare.Call(hwo, uintptr(unsafe.Pointer(&hdrs[i])), unsafe.Sizeof(hdrs[i]))
	}
	go loop()
	backend = "waveOut"
	return nil
}

func loop() {
	for {
		for i := range hdrs {
			h := &hdrs[i]
			if queued[i] && h.Flags&whdrDone == 0 {
				continue
			}
			pull(bufs[i])
			h.Flags &^= whdrDone
			procWaveOutWrite.Call(hwo, uintptr(unsafe.Pointer(h)), unsafe.Sizeof(*h))
			queued[i] = true
		}
		time.Sleep(4 * time.Millisecond)
	}
}
