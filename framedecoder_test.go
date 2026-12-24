package mp3

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/crychic-dev/go-mp3/internal/consts"
	"github.com/crychic-dev/go-mp3/internal/frameheader"
)

func TestFrameDecoderAndStreamDecoder(t *testing.T) {
	for _, path := range []string{"example/classic.mp3", "example/mpeg2.mp3"} {
		t.Run(path, func(t *testing.T) {
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			// Stream decoder preserves 16-bit LE stereo public API.
			sd, err := NewDecoder(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("NewDecoder: %v", err)
			}
			buf := make([]byte, 4096)
			n, err := io.ReadFull(sd, buf)
			if err != nil {
				t.Fatalf("ReadFull: %v", err)
			}
			if n != len(buf) {
				t.Fatalf("stream output len = %d", n)
			}

			// Split frames using frameheader and decode via FrameDecoder.
			src := &source{reader: bytes.NewReader(raw)}
			if err := src.skipTags(); err != nil {
				t.Fatal(err)
			}
			var fd FrameDecoder
			var frames int
			var nonZero bool
			for frames < 50 {
				h, _, err := frameheader.Read(src, src.pos)
				if err == io.EOF {
					break
				}
				if _, ok := err.(*consts.UnexpectedEOF); ok {
					break
				}
				if err != nil {
					t.Fatalf("frameheader.Read: %v", err)
				}
				fsize, err := h.FrameSize()
				if err != nil {
					t.Fatalf("FrameSize: %v", err)
				}
				pkt := make([]byte, fsize)
				pkt[0] = byte(h >> 24)
				pkt[1] = byte(h >> 16)
				pkt[2] = byte(h >> 8)
				pkt[3] = byte(h)
				if _, err := src.ReadFull(pkt[4:]); err != nil {
					if err == io.EOF {
						break
					}
					t.Fatalf("ReadFull: %v", err)
				}
				samples, rate, ch, err := fd.DecodeFrame(pkt)
				if err != nil {
					t.Fatalf("DecodeFrame(%d): %v", frames, err)
				}
				if rate != sd.SampleRate() {
					t.Fatalf("sampleRate = %d, want %d", rate, sd.SampleRate())
				}
				if ch != 1 && ch != 2 {
					t.Fatalf("channels = %d", ch)
				}
				for _, v := range samples {
					if v != 0 {
						nonZero = true
						break
					}
				}
				frames++
				if frames == 10 {
					fd.Reset()
				}
			}
			if frames == 0 || !nonZero {
				t.Fatalf("decoded %d frames, nonZero=%v", frames, nonZero)
			}
		})
	}
}
