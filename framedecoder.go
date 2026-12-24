// Copyright 2017 Hajime Hoshi
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mp3

import (
	"io"

	"github.com/crychic-dev/go-mp3/internal/frame"
)

// FrameDecoder decodes individual MP3 frames into interleaved float32
// PCM samples in the stream's native channel count.
type FrameDecoder struct {
	prev *frame.Frame
}

// DecodeFrame decodes a single MP3 frame from data, returning interleaved
// float32 samples with full scale in [-1, 1], the sample rate in Hz, and
// the frame's channel count. Frames whose bit reservoir begins in unread
// prior frames decode to silence while retaining their reservoir data.
func (d *FrameDecoder) DecodeFrame(data []byte) (samples []float32, sampleRate int, channels int, err error) {
	fr, _, err := frame.Read(&sliceSource{b: data}, 0, d.prev)
	if err != nil {
		d.prev = nil
		return nil, 0, 0, err
	}
	d.prev = fr
	rate, err := fr.SamplingFrequency()
	if err != nil {
		return nil, 0, 0, err
	}
	return fr.Decode(), rate, fr.Channels(), nil
}

// Reset clears the bit reservoir, overlap, and synthesis state.
func (d *FrameDecoder) Reset() {
	d.prev = nil
}

type sliceSource struct{ b []byte }

func (s *sliceSource) ReadFull(p []byte) (int, error) {
	n := copy(p, s.b)
	s.b = s.b[n:]
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
