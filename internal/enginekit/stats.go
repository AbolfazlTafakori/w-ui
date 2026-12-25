package enginekit

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
)

// xray and sing-box both answer for what each user carried through a stats
// service spoken over gRPC on the loopback. This is a small client for it:
// unary calls over HTTP/2 cleartext, with the few trivial messages encoded by
// hand, which keeps the one wui binary free of the grpc and protobuf libraries.

const statsTimeout = 15 * time.Second

// Stats is a client of one engine's stats service. It keeps one connection for
// as long as it is used: a connection made for each question, once a second and
// never let go, used up the server's local ports within a day, and with them
// the counting.
type Stats struct {
	base string
	tr   *http.Transport
}

// NewStats asks the service, by its full gRPC name, at addr.
func NewStats(addr, service string) *Stats {
	// Go's own transport does h2c with prior knowledge once UnencryptedHTTP2 is
	// turned on: no TLS, no HTTP/1 upgrade, the plain dialer it already has.
	t := &http.Transport{IdleConnTimeout: time.Minute}
	t.Protocols = new(http.Protocols)
	t.Protocols.SetUnencryptedHTTP2(true)
	return &Stats{base: "http://" + addr + "/" + service + "/", tr: t}
}

// Take reads every counter and zeroes it, so each poll bills exactly the bytes
// since the last.
func (s *Stats) Take(ctx context.Context) (map[string]int64, error) {
	// QueryStatsRequest{pattern: "" for all, reset (field 2): true}
	msg, err := s.call(ctx, "QueryStats", []byte{0x10, 0x01})
	if err != nil {
		return nil, err
	}
	return pairs(msg, 1)
}

// Online is the addresses each user is connected from, by email. Only xray
// answers it.
func (s *Stats) Online(ctx context.Context) (map[string][]string, error) {
	msg, err := s.call(ctx, "GetAllOnlineUsers", nil)
	if err != nil {
		return nil, err
	}
	names, err := texts(msg, 1)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]string, len(names))
	for _, name := range names {
		parts := strings.Split(name, ">>>")
		if len(parts) != 3 || parts[0] != "user" || parts[2] != "online" {
			continue
		}
		// GetStatsRequest{name (field 1)}
		msg, err := s.call(ctx, "GetStatsOnlineIpList", append(binary.AppendUvarint([]byte{0x0A}, uint64(len(name))), name...))
		if errors.Is(err, errStatus) {
			continue // gone since the list was made
		}
		if err != nil {
			return nil, err
		}
		seen, err := pairs(msg, 2)
		if err != nil {
			return nil, err
		}
		if len(seen) > 0 {
			out[parts[1]] = slices.Sorted(maps.Keys(seen))
		}
	}
	return out, nil
}

// errStatus is an answer that is a refusal.
var errStatus = errors.New("stats query refused")

// call makes one unary call and returns the message it is answered with.
func (s *Stats) call(ctx context.Context, method string, msg []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, statsTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.base+method, bytes.NewReader(grpcFrame(msg)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/grpc")
	req.Header.Set("te", "trailers")

	resp, err := s.tr.RoundTrip(req)
	if err != nil {
		return nil, fmt.Errorf("enginekit: %s: %w", method, err)
	}
	defer resp.Body.Close()

	answer, err := readGRPCFrame(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("enginekit: reading %s: %w", method, err)
	}
	// Trailers carry the gRPC status, available once the body is drained. A
	// refusal with no message at all carries it in the headers.
	_, _ = io.Copy(io.Discard, resp.Body)
	for _, h := range []http.Header{resp.Trailer, resp.Header} {
		if st := h.Get("grpc-status"); st != "" && st != "0" {
			return nil, fmt.Errorf("enginekit: %s: %w: grpc-status %s %s", method, errStatus, st, h.Get("grpc-message"))
		}
	}
	return answer, nil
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

// fields hands each the length-delimited fields numbered want of msg, passing
// over the others.
func fields(msg []byte, want uint64, each func([]byte) error) error {
	for i := 0; i < len(msg); {
		tag, n := binary.Uvarint(msg[i:])
		if n <= 0 {
			return errors.New("enginekit: bad protobuf tag")
		}
		i += n
		size, err := skipField(msg[i:], tag&7)
		if err != nil {
			return err
		}
		if tag>>3 == want && tag&7 == 2 {
			_, n := binary.Uvarint(msg[i:])
			if err := each(msg[i+n : i+size]); err != nil {
				return err
			}
		}
		i += size
	}
	return nil
}

// pairs reads a repeated {name (field 1, string), value (field 2, int64)}, which
// is what a list of counters is, and a map of addresses to times.
func pairs(msg []byte, field uint64) (map[string]int64, error) {
	out := map[string]int64{}
	err := fields(msg, field, func(b []byte) error {
		name, value, err := parseStat(b)
		if err == nil && name != "" {
			out[name] = value
		}
		return err
	})
	return out, err
}

// texts reads a repeated string.
func texts(msg []byte, field uint64) ([]string, error) {
	var out []string
	err := fields(msg, field, func(b []byte) error { out = append(out, string(b)); return nil })
	return out, err
}

// parseStat reads one Stat submessage: name (field 1, length-delimited) and
// value (field 2, varint).
func parseStat(b []byte) (name string, value int64, err error) {
	i := 0
	for i < len(b) {
		tag, n := binary.Uvarint(b[i:])
		if n <= 0 {
			return "", 0, fmt.Errorf("enginekit: bad stat tag")
		}
		i += n
		field := tag >> 3
		wire := tag & 7
		switch {
		case field == 1 && wire == 2:
			length, n := binary.Uvarint(b[i:])
			if n <= 0 || length > uint64(len(b)-i-n) {
				return "", 0, fmt.Errorf("enginekit: truncated stat name")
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
				return "", 0, fmt.Errorf("enginekit: bad stat value")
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
			return 0, fmt.Errorf("enginekit: bad varint")
		}
		return n, nil
	case 1: // 64-bit
		if len(b) < 8 {
			return 0, fmt.Errorf("enginekit: truncated 64-bit field")
		}
		return 8, nil
	case 2: // length-delimited
		length, n := binary.Uvarint(b)
		if n <= 0 || length > uint64(len(b)-n) {
			return 0, fmt.Errorf("enginekit: truncated length-delimited field")
		}
		return n + int(length), nil
	case 5: // 32-bit
		if len(b) < 4 {
			return 0, fmt.Errorf("enginekit: truncated 32-bit field")
		}
		return 4, nil
	default:
		return 0, fmt.Errorf("enginekit: unknown wire type %d", wire)
	}
}
