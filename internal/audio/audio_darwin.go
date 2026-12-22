package audio

import (
	"errors"
	"unsafe"

	"github.com/ebitengine/purego"
)

type asbd struct {
	SampleRate       float64
	FormatID         uint32
	FormatFlags      uint32
	BytesPerPacket   uint32
	FramesPerPacket  uint32
	BytesPerFrame    uint32
	ChannelsPerFrame uint32
	BitsPerChannel   uint32
	Reserved         uint32
}

// the start of AudioQueueBuffer
type aqBuffer struct {
	Capacity uint32
	_        uint32
	Data     unsafe.Pointer
	ByteSize uint32
}

var (
	aqNewOutput      func(desc *asbd, cb uintptr, user uintptr, runLoop uintptr, mode uintptr, flags uint32, out *uintptr) int32
	aqAllocateBuffer func(q uintptr, size uint32, out **aqBuffer) int32
	aqEnqueueBuffer  func(q uintptr, buf *aqBuffer, n uint32, desc uintptr) int32
	aqStart          func(q uintptr, at uintptr) int32
	queueRef         uintptr
	callback         uintptr
)

const bufFrames = 1024

func start() error {
	lib, err := purego.Dlopen("/System/Library/Frameworks/AudioToolbox.framework/AudioToolbox", purego.RTLD_GLOBAL|purego.RTLD_LAZY)
	if err != nil {
		return err
	}
	purego.RegisterLibFunc(&aqNewOutput, lib, "AudioQueueNewOutput")
	purego.RegisterLibFunc(&aqAllocateBuffer, lib, "AudioQueueAllocateBuffer")
	purego.RegisterLibFunc(&aqEnqueueBuffer, lib, "AudioQueueEnqueueBuffer")
	purego.RegisterLibFunc(&aqStart, lib, "AudioQueueStart")
	d := asbd{SampleRate: Rate, FormatID: 0x6c70636d /* 'lpcm' */, FormatFlags: 4 | 8, /* signed, packed */
		BytesPerPacket: 2, FramesPerPacket: 1, BytesPerFrame: 2, ChannelsPerFrame: 1, BitsPerChannel: 16}
	callback = purego.NewCallback(render)
	if st := aqNewOutput(&d, callback, 0, 0, 0, 0, &queueRef); st != 0 {
		return errors.New("AudioQueueNewOutput failed")
	}
	for i := 0; i < 3; i++ {
		var b *aqBuffer
		if st := aqAllocateBuffer(queueRef, bufFrames*2, &b); st != 0 {
			return errors.New("AudioQueueAllocateBuffer failed")
		}
		render(0, queueRef, b)
	}
	if st := aqStart(queueRef, 0); st != 0 {
		return errors.New("AudioQueueStart failed")
	}
	backend = "Core Audio"
	return nil
}

// render fills a buffer of the queue and gives it back (called by Core Audio).
func render(_ uintptr, q uintptr, b *aqBuffer) {
	n := int(b.Capacity / 2)
	pull(unsafe.Slice((*int16)(b.Data), n))
	b.ByteSize = uint32(n * 2)
	aqEnqueueBuffer(q, b, 0, 0)
}
