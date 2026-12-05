package singboxagent

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// stat builds one Stat submessage {name (field 1), value (field 2)}.
func stat(name string, value int64) []byte {
	var b []byte
	b = append(b, 0x0A)
	b = appendUvarint(b, uint64(len(name)))
	b = append(b, name...)
	b = append(b, 0x10)
	b = appendUvarint(b, uint64(value))
	return b
}

// response wraps stats in a QueryStatsResponse{repeated Stat stat = 1}.
func response(stats ...[]byte) []byte {
	var b []byte
	for _, s := range stats {
		b = append(b, 0x0A)
		b = appendUvarint(b, uint64(len(s)))
		b = append(b, s...)
	}
	return b
}

func appendUvarint(b []byte, v uint64) []byte {
	var tmp [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(tmp[:], v)
	return append(b, tmp[:n]...)
}

func TestEncodeQueryRequest(t *testing.T) {
	if got := encodeQueryRequest(true); !bytes.Equal(got, []byte{0x10, 0x01}) {
		t.Errorf("reset request = %x, want 1001", got)
	}
	if got := encodeQueryRequest(false); len(got) != 0 {
		t.Errorf("no-reset request = %x, want empty", got)
	}
}

func TestGRPCFrameRoundTrip(t *testing.T) {
	msg := []byte("hello")
	framed := grpcFrame(msg)
	if framed[0] != 0 {
		t.Errorf("compression flag = %d, want 0", framed[0])
	}
	if binary.BigEndian.Uint32(framed[1:5]) != uint32(len(msg)) {
		t.Errorf("length prefix wrong")
	}
	got, err := readGRPCFrame(bytes.NewReader(framed))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, msg) {
		t.Errorf("round trip = %q, want %q", got, msg)
	}
}

func TestReadGRPCFrameEmpty(t *testing.T) {
	got, err := readGRPCFrame(bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("empty body should not error: %v", err)
	}
	if got != nil {
		t.Errorf("empty body = %v, want nil", got)
	}
}

func TestParseQueryResponse(t *testing.T) {
	msg := response(
		stat("user>>>acct-1>>>traffic>>>uplink", 1000),
		stat("user>>>acct-1>>>traffic>>>downlink", 2_000_000_000),
		stat("inbound>>>in-7>>>traffic>>>uplink", 42),
	)
	got, err := parseQueryResponse(msg)
	if err != nil {
		t.Fatal(err)
	}
	if got["user>>>acct-1>>>traffic>>>uplink"] != 1000 {
		t.Errorf("uplink = %d, want 1000", got["user>>>acct-1>>>traffic>>>uplink"])
	}
	if got["user>>>acct-1>>>traffic>>>downlink"] != 2_000_000_000 {
		t.Errorf("downlink = %d, want 2e9", got["user>>>acct-1>>>traffic>>>downlink"])
	}
	if got["inbound>>>in-7>>>traffic>>>uplink"] != 42 {
		t.Errorf("inbound counter missing")
	}
}

func TestParseQueryResponseEmpty(t *testing.T) {
	got, err := parseQueryResponse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("empty response = %v, want empty map", got)
	}
}

// A large counter that uses the full varint length must decode intact.
func TestParseLargeCounter(t *testing.T) {
	const big = int64(1) << 60
	got, err := parseQueryResponse(response(stat("user>>>acct-9>>>traffic>>>downlink", big)))
	if err != nil {
		t.Fatal(err)
	}
	if got["user>>>acct-9>>>traffic>>>downlink"] != big {
		t.Errorf("big counter = %d, want %d", got["user>>>acct-9>>>traffic>>>downlink"], big)
	}
}
