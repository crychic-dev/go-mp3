package maindata

import (
	"testing"

	"github.com/crychic-dev/go-mp3/internal/bits"
	"github.com/crychic-dev/go-mp3/internal/consts"
	"github.com/crychic-dev/go-mp3/internal/frameheader"
	"github.com/crychic-dev/go-mp3/internal/sideinfo"
)

func TestGetScaleFactorsMpeg2MixedBlock(t *testing.T) {
	// MPEG-2 Layer 3 mono header (22.05 kHz).
	header := frameheader.FrameHeader(0xFFE00000) |
		frameheader.FrameHeader(consts.Version2)<<19 |
		frameheader.FrameHeader(consts.Layer3)<<17 |
		frameheader.FrameHeader(1)<<16 |
		frameheader.FrameHeader(1)<<12 |
		frameheader.FrameHeader(consts.ModeSingleChannel)<<6

	si := &sideinfo.SideInfo{}
	si.WinSwitchFlag[0][0] = 1
	si.BlockType[0][0] = 2
	si.MixedBlockFlag[0][0] = 1
	// scalefac_compress = 1 => slen = 0,0,0,1 (1 bit for the last group in d=0).
	// Use scalefac_compress = 1*4*5*5 + 1*5*5 + 1*5 + 1 = 131 so every group reads 1 bit.
	si.ScalefacCompress[0][0] = 131
	// Part23Length = 33 bits (6 long + 27 short, 1 bit each), no Huffman bits.
	si.Part2_3Length[0][0] = 33

	// 6 ones (long bands 0..5), then 27 alternating bits (short bands 3..11).
	raw := []byte{0xFC, 0xAA, 0xAA, 0xAA, 0x80, 0x00, 0x00, 0x00}
	m := bits.New(raw)

	md, _, err := getScaleFactorsMpeg2(m, header, si)
	if err != nil {
		t.Fatalf("getScaleFactorsMpeg2() error = %v", err)
	}
	for i := 0; i < 6; i++ {
		if md.ScalefacL[0][0][i] != 1 {
			t.Fatalf("ScalefacL[0][0][%d] = %d, want 1", i, md.ScalefacL[0][0][i])
		}
	}
	if md.ScalefacL[0][0][6] != 0 {
		t.Fatalf("ScalefacL[0][0][6] = %d, want 0", md.ScalefacL[0][0][6])
	}
	for x := 0; x < 3; x++ {
		for w := 0; w < 3; w++ {
			if md.ScalefacS[0][0][x][w] != 0 {
				t.Fatalf("ScalefacS[0][0][%d][%d] = %d, want 0", x, w, md.ScalefacS[0][0][x][w])
			}
		}
	}
}
