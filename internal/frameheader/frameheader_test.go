package frameheader

import (
	"testing"

	"github.com/crychic-dev/go-mp3/internal/consts"
)

func TestMPEG25HeaderRatesAndBands(t *testing.T) {
	cases := []struct {
		name      string
		version   consts.Version
		sfreq     consts.SamplingFrequency
		wantRate  int
		wantSfb   int
		wantShort int
	}{
		{"mpeg1 44.1k", consts.Version1, 0, 44100, 0, 4},
		{"mpeg2 22.05k", consts.Version2, 0, 22050, 1, 4},
		{"mpeg2.5 11.025k", consts.Version2_5, 0, 11025, 2, 4},
		{"mpeg2.5 12k", consts.Version2_5, 1, 12000, 2, 4},
		{"mpeg2.5 8k", consts.Version2_5, 2, 8000, 2, 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Sync (11 bits) | ID (2 bits) | Layer3 (01) | no CRC (1) | bitrate idx 1 | sfreq (2 bits)
			h := FrameHeader(0xFFE00000) |
				FrameHeader(tc.version)<<19 |
				FrameHeader(consts.Layer3)<<17 |
				FrameHeader(1)<<16 |
				FrameHeader(1)<<12 |
				FrameHeader(tc.sfreq)<<10
			if got := h.SfbIndex(); got != tc.wantSfb {
				t.Fatalf("SfbIndex() = %d, want %d", got, tc.wantSfb)
			}
			rate, err := h.SamplingFrequencyValue()
			if err != nil {
				t.Fatalf("SamplingFrequencyValue() error = %v", err)
			}
			if rate != tc.wantRate {
				t.Fatalf("SamplingFrequencyValue() = %d, want %d", rate, tc.wantRate)
			}
			shortBands := consts.SfBandIndices[h.SfbIndex()][h.SamplingFrequency()][consts.SfBandIndicesShort]
			if shortBands[1] != tc.wantShort {
				t.Fatalf("short band[1] = %d, want %d", shortBands[1], tc.wantShort)
			}
		})
	}
}
