package frame

import (
	"math"
	"testing"

	"github.com/crychic-dev/go-mp3/internal/consts"
	"github.com/crychic-dev/go-mp3/internal/frameheader"
	"github.com/crychic-dev/go-mp3/internal/maindata"
	"github.com/crychic-dev/go-mp3/internal/sideinfo"
)

func TestStereoIntensityUsesRightPositionsAndFillsRight(t *testing.T) {
	// MPEG-1 Layer 3 Joint Stereo with Intensity + MS stereo (mode_ext = 3).
	header := frameheader.FrameHeader(0xFFE00000) |
		frameheader.FrameHeader(consts.Version1)<<19 |
		frameheader.FrameHeader(consts.Layer3)<<17 |
		frameheader.FrameHeader(1)<<16 |
		frameheader.FrameHeader(1)<<12 |
		frameheader.FrameHeader(consts.ModeJointStereo)<<6 |
		frameheader.FrameHeader(3)<<4

	md := &maindata.MainData{}
	// Band 0 (indices 0..3): both channels populated -> M/S stereo.
	md.Is[0][0][0] = 2.0
	md.Is[0][1][0] = 0.0
	md.Is[0][1][1] = 1.0 // non-zero in band 0 stops intensity stereo below band 1
	// Band 20 (indices 342..417): right channel empty, left has signal.
	// Right channel scalefac position = 3 (equal left/right = 0.5),
	// left channel scalefac = 7 (illegal, must be ignored).
	md.Is[0][0][342] = 4.0
	md.ScalefacL[0][0][20] = 7
	md.ScalefacL[0][1][20] = 3

	fr := &Frame{
		header:   header,
		sideInfo: &sideinfo.SideInfo{},
		mainData: md,
	}
	fr.stereo(0)

	// Band 20 should have left = right = 4.0 * 0.5 = 2.0.
	if math.Abs(float64(md.Is[0][0][342]-2.0)) > 1e-5 || math.Abs(float64(md.Is[0][1][342]-2.0)) > 1e-5 {
		t.Fatalf("band 20 = (%v, %v), want (2, 2)", md.Is[0][0][342], md.Is[0][1][342])
	}
	// Band 0 index 0 should have M/S applied: (2+0)/sqrt(2), (2-0)/sqrt(2).
	wantMS := float32(2.0 * math.Sqrt2 / 2)
	if math.Abs(float64(md.Is[0][0][0]-wantMS)) > 1e-5 || math.Abs(float64(md.Is[0][1][0]-wantMS)) > 1e-5 {
		t.Fatalf("band 0[0] = (%v, %v), want (%v, %v)", md.Is[0][0][0], md.Is[0][1][0], wantMS, wantMS)
	}
}
