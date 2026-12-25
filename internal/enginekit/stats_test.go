package enginekit

import (
	"bytes"
	"encoding/binary"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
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
	got, err := pairs(msg, 1)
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
	got, err := pairs(nil, 1)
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
	got, err := pairs(response(stat("user>>>acct-9>>>traffic>>>downlink", big)), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got["user>>>acct-9>>>traffic>>>downlink"] != big {
		t.Errorf("big counter = %d, want %d", got["user>>>acct-9>>>traffic>>>downlink"], big)
	}
}

// The service is asked once a second for as long as the panel runs. A
// connection per question used the machine's local ports up within a day.
func TestStatsKeepsOneConnectionAndReadsWhoIsOnline(t *testing.T) {
	text := func(field byte, s string) []byte {
		return append(appendUvarint([]byte{field<<3 | 2}, uint64(len(s))), s...)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req, _ := readGRPCFrame(r.Body)
		w.Header().Set("Trailer", "grpc-status")
		status := "0"
		switch r.URL.Path {
		case "/stats/QueryStats":
			if !bytes.Equal(req, []byte{0x10, 0x01}) {
				t.Errorf("request = %x, want one that zeroes the counters", req)
			}
			w.Write(grpcFrame(response(stat("user>>>a@wui>>>traffic>>>uplink", 7))))
		case "/stats/GetAllOnlineUsers":
			w.Write(grpcFrame(append(append(text(1, "user>>>a@wui>>>online"), text(1, "user>>>gone@wui>>>online")...), text(1, "inbound>>>x>>>y")...)))
		case "/stats/GetStatsOnlineIpList":
			if bytes.Equal(req, text(1, "user>>>gone@wui>>>online")) {
				status = "2"
				break
			}
			entry := stat("203.0.113.7", 1796100264)
			other := stat("198.51.100.4", 1796100300)
			msg := text(1, "user>>>a@wui>>>online")
			for _, e := range [][]byte{entry, other} {
				msg = append(appendUvarint(append(msg, 0x12), uint64(len(e))), e...)
			}
			w.Write(grpcFrame(msg))
		}
		w.Header().Set("grpc-status", status)
	}))
	var conns atomic.Int32
	srv.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	srv.Config.Protocols = new(http.Protocols)
	srv.Config.Protocols.SetUnencryptedHTTP2(true)
	srv.Start()
	defer srv.Close()

	s := NewStats(srv.Listener.Addr().String(), "stats")
	for range 30 {
		got, err := s.Take(t.Context())
		if err != nil || got["user>>>a@wui>>>traffic>>>uplink"] != 7 {
			t.Fatalf("Take = %v, %v", got, err)
		}
	}
	online, err := s.Online(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string][]string{"a@wui": {"198.51.100.4", "203.0.113.7"}}; !reflect.DeepEqual(online, want) {
		t.Errorf("online = %v, want %v", online, want)
	}
	if n := conns.Load(); n != 1 {
		t.Errorf("%d connections were made, want one", n)
	}
	s.tr.CloseIdleConnections()
}

// What is cut short or says it is longer than it is is refused, not read past.
func TestStatsRefusesABrokenAnswer(t *testing.T) {
	whole := response(stat("user>>>a>>>traffic>>>uplink", 9))
	for i := 1; i < len(whole); i++ {
		if got, err := pairs(whole[:i], 1); err == nil {
			t.Errorf("cut to %d bytes it read as %v", i, got)
		}
	}
	if _, err := pairs(append([]byte{0x0A}, binary.AppendUvarint(nil, 1<<63)...), 1); err == nil {
		t.Error("a length past the end was taken")
	}
}
