package singboxagent

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"golang.org/x/net/http2"
)

// sing-box exposes per-user byte counters through a V2Ray-compatible stats gRPC
// service. There is no CLI for it (unlike `xray api statsquery`), so this is a
// small, dependency-free gRPC client: one unary call, QueryStats, spoken over
// HTTP/2 cleartext (h2c) with the two trivial protobuf messages hand-encoded.
// That keeps the one wui binary free of the grpc and protobuf libraries, the
// same restraint the xray agent keeps by shelling out.
//
// The service is v2ray.core.app.stats.command.StatsService; QueryStats takes a
// name pattern (empty for all) and a reset flag (read-and-zero), and returns a
// list of {name, value} counters.

const (
	statsService = "/v2ray.core.app.stats.command.StatsService/QueryStats"
	statsTimeout = 15 * time.Second
)

// queryStats reads every counter from the stats service at addr, zeroing them
// (reset) so each poll bills exactly the bytes since the last. It returns a map
// of counter name to value.
func queryStats(ctx context.Context, addr string) (map[string]int64, error) {
	ctx, cancel := context.WithTimeout(ctx, statsTimeout)
	defer cancel()

	body := grpcFrame(encodeQueryRequest(true))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+statsService, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/grpc")
	req.Header.Set("te", "trailers")

	resp, err := statsTransport().RoundTrip(req)
	if err != nil {
		return nil, fmt.Errorf("singboxagent: stats query: %w", err)
	}
	defer resp.Body.Close()

	msg, err := readGRPCFrame(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("singboxagent: reading stats: %w", err)
	}
	// Trailers carry the gRPC status, available once the body is drained.
	_, _ = io.Copy(io.Discard, resp.Body)
	if st := resp.Trailer.Get("grpc-status"); st != "" && st != "0" {
		return nil, fmt.Errorf("singboxagent: stats query failed: grpc-status %s %s", st, resp.Trailer.Get("grpc-message"))
	}
	return parseQueryResponse(msg)
}

// statsTransport is an HTTP/2 transport that speaks cleartext to the loopback
// stats listener, which serves gRPC over h2c with no TLS. AllowHTTP with a
// plain dialer is the standard way to do h2c with prior knowledge; the config
// the dialer is handed is ignored.
func statsTransport() *http2.Transport {
	return &http2.Transport{
		AllowHTTP: true,
		DialTLSContext: func(ctx context.Context, network, addr string, _ *tls.Config) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
}

// --- gRPC length-prefixed framing -------------------------------------------

// grpcFrame wraps a message in the gRPC data frame: a one-byte
// (uncompressed) flag and a four-byte big-endian length.
func grpcFrame(msg []byte) []byte {
	out := make([]byte, 5+len(msg))
	out[0] = 0 // not compressed
	binary.BigEndian.PutUint32(out[1:5], uint32(len(msg)))
	copy(out[5:], msg)
	return out
}

// readGRPCFrame reads one length-prefixed message from a gRPC response body. An
// empty body (no counters) yields an empty message, not an error.
func readGRPCFrame(r io.Reader) ([]byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		if err == io.EOF {
			return nil, nil
		}
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[1:5])
	if n == 0 {
		return nil, nil
	}
	msg := make([]byte, n)
	if _, err := io.ReadFull(r, msg); err != nil {
		return nil, err
	}
	return msg, nil
}

// --- protobuf (hand-encoded) -------------------------------------------------

// encodeQueryRequest builds a QueryStatsRequest{pattern:"", reset}. An empty
// pattern (field 1) is the default and omitted; reset is field 2, a bool.
func encodeQueryRequest(reset bool) []byte {
	if !reset {
		return nil
	}
	return []byte{0x10, 0x01} // field 2 (varint), value 1
}

// parseQueryResponse reads a QueryStatsResponse{repeated Stat stat = 1} into a
// name->value map. Each Stat is a submessage with name (field 1, string) and
// value (field 2, varint int64).
func parseQueryResponse(msg []byte) (map[string]int64, error) {
	out := map[string]int64{}
	i := 0
	for i < len(msg) {
		tag, n := binary.Uvarint(msg[i:])
		if n <= 0 {
			return nil, fmt.Errorf("singboxagent: bad protobuf tag")
		}
		i += n
		field := tag >> 3
		wire := tag & 7
		if field == 1 && wire == 2 { // a Stat submessage
			length, n := binary.Uvarint(msg[i:])
			if n <= 0 || i+n+int(length) > len(msg) {
				return nil, fmt.Errorf("singboxagent: truncated stat")
			}
			i += n
			name, value, err := parseStat(msg[i : i+int(length)])
			if err != nil {
				return nil, err
			}
			i += int(length)
			if name != "" {
				out[name] = value
			}
			continue
		}
		// An unknown field: skip it by its wire type.
		skip, err := skipField(msg[i:], wire)
		if err != nil {
			return nil, err
		}
		i += skip
	}
	return out, nil
}

// parseStat reads one Stat submessage: name (field 1, length-delimited) and
// value (field 2, varint).
func parseStat(b []byte) (name string, value int64, err error) {
	i := 0
	for i < len(b) {
		tag, n := binary.Uvarint(b[i:])
		if n <= 0 {
			return "", 0, fmt.Errorf("singboxagent: bad stat tag")
		}
		i += n
		field := tag >> 3
		wire := tag & 7
		switch {
		case field == 1 && wire == 2:
			length, n := binary.Uvarint(b[i:])
			if n <= 0 || i+n+int(length) > len(b) {
				return "", 0, fmt.Errorf("singboxagent: truncated stat name")
			}
			i += n
			name = string(b[i : i+int(length)])
			i += int(length)
		case field == 2 && wire == 0:
			// A protobuf int64 is a plain (non-zigzag) varint of its
			// two's-complement bits, so it is read as unsigned and reinterpreted,
			// not with binary.Varint, which is zigzag. Byte counters are
			// non-negative and well within int63.
			v, n := binary.Uvarint(b[i:])
			if n <= 0 {
				return "", 0, fmt.Errorf("singboxagent: bad stat value")
			}
			i += n
			value = int64(v)
		default:
			skip, err := skipField(b[i:], wire)
			if err != nil {
				return "", 0, err
			}
			i += skip
		}
	}
	return name, value, nil
}

// skipField advances past a field of the given wire type, returning how many
// bytes it consumed.
func skipField(b []byte, wire uint64) (int, error) {
	switch wire {
	case 0: // varint
		_, n := binary.Uvarint(b)
		if n <= 0 {
			return 0, fmt.Errorf("singboxagent: bad varint")
		}
		return n, nil
	case 1: // 64-bit
		if len(b) < 8 {
			return 0, fmt.Errorf("singboxagent: truncated 64-bit field")
		}
		return 8, nil
	case 2: // length-delimited
		length, n := binary.Uvarint(b)
		if n <= 0 || n+int(length) > len(b) {
			return 0, fmt.Errorf("singboxagent: truncated length-delimited field")
		}
		return n + int(length), nil
	case 5: // 32-bit
		if len(b) < 4 {
			return 0, fmt.Errorf("singboxagent: truncated 32-bit field")
		}
		return 4, nil
	default:
		return 0, fmt.Errorf("singboxagent: unknown wire type %d", wire)
	}
}
