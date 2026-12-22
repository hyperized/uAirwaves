package adsb

import (
	"bytes"
	"testing"
	"time"

	"github.com/hyperized/demod1090/beast"
	"github.com/hyperized/demod1090/demod"
	"github.com/hyperized/modes"
	"github.com/hyperized/uAirwaves/pkg/airplanes"
)

// fuzzPayloads returns the frames the fuzz targets start from: the DF 17
// identification frame the BEAST tests use, and a short DF 11 all-call reply.
func fuzzPayloads() [][]byte {
	return [][]byte{
		modes.AppendCRC24([]byte{0x8D, 0x40, 0x62, 0x1D, 0x20, 0x2C, 0xC3, 0x71, 0xC3, 0x2C, 0xE0}),
		modes.AppendCRC24([]byte{0x5D, 0x40, 0x62, 0x1D}),
	}
}

// FuzzBeastStream feeds arbitrary bytes through the BEAST parser and on into
// the frame handler, the way a remote receiver's stream travels. The stream
// is untrusted, so neither step may panic whatever the bytes are.
func FuzzBeastStream(f *testing.F) {
	for _, payload := range fuzzPayloads() {
		encoded, err := beast.Encode(nil, payload, 1, 0)
		if err != nil {
			f.Fatalf("encode seed: %v", err)
		}

		f.Add(encoded)
	}

	f.Fuzz(func(_ *testing.T, data []byte) {
		stream := New()
		planes := airplanes.New()
		reader := beast.NewReader(bytes.NewReader(data))

		for {
			frame, err := reader.Frame()
			if err != nil {
				return
			}

			stream.handleBeastFrame(frame, planes)
		}
	})
}

// FuzzHandleFrame feeds arbitrary frame bytes, CRC residuals and error counts
// to handleFrame. The demodulator only emits 7 and 14 byte frames, so other
// lengths are skipped: modes.Frame is documented for those two sizes.
func FuzzHandleFrame(f *testing.F) {
	for _, payload := range fuzzPayloads() {
		f.Add(payload, uint32(0), uint8(0))
	}

	f.Fuzz(func(_ *testing.T, data []byte, crc uint32, errs uint8) {
		const shortFrame, longFrame = 7, 14

		if len(data) != shortFrame && len(data) != longFrame {
			return
		}

		New().handleFrame(demod.Frame{
			Bytes:    data,
			CRC:      crc,
			Errors:   errs,
			WallTime: time.Unix(0, 0),
		}, airplanes.New())
	})
}
