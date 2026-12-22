// Package backup takes a copy of everything that cannot be regenerated.
//
// What is at stake is specific: the interface private keys and every customer's
// credentials. Lose those and no existing configuration works again — every
// customer has to be reissued, which for a reseller means contacting all of them
// at once. The panel binary and the packages around it are replaceable; this is
// not.
package backup

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/abolfazl/w-ui/internal/keyfile"
)

// Prefix and suffix of a backup file, used to recognise our own archives when
// applying retention. Anything else in the directory is left alone.
const (
	filePrefix = "wui-backup-"
	fileSuffix = ".tar.gz"
	// sealedSuffix follows fileSuffix on an archive sealed with the backup
	// password (seal.go), so nobody takes it for a plain one.
	sealedSuffix = ".enc"
	// passwordFile is the backup password, in the data directory's keys
	// (keyfile): never in the database, never in a backup.
	passwordFile = "backup.password"
	// MinPasswordLength is the shortest backup password taken.
	MinPasswordLength = 10
	timeLayout        = "20060102-150405"
)

// Archive is one backup on disk.
type Archive struct {
	Name  string    `json:"name"`
	Size  int64     `json:"size"`
	Taken time.Time `json:"taken"`
	// Encrypted is an archive sealed with the backup password.
	Encrypted bool `json:"encrypted"`
}

// Options configures the service.
type Options struct {
	// DataDir is what gets copied.
	DataDir string
	// Dir is where archives are written. It is deliberately allowed to be
	// inside DataDir; the writer skips its own output.
	Dir string
	// Keep is how many archives to retain. Zero keeps all of them.
	Keep int

	// Snapshot writes a consistent copy of the database to the given path.
	//
	// Copying the live file byte by byte can catch it mid-write, and a torn
	// database is worth nothing at the moment it is needed. SQLite can produce
	// a consistent copy of itself instead; this is how the panel asks for one.
	Snapshot func(ctx context.Context, dest string) error

	// DBFile is the SQLite file's name inside DataDir, or empty when the
	// panel runs on another engine. Any other .db in the directory is not
	// the database -- a file left behind by a move between engines -- and
	// archiving it would put a stale, empty or half-migrated one back on
	// a restore, in place of the dump that carries the real data.
	DBFile string

	// Dump streams the database as a portable dump (database.WriteDump):
	// independent of the engine, consistent, checksummed. It goes into every
	// archive beside the SQLite snapshot, in parts (dumpparts.go), so a
	// backup taken on one engine restores into the other -- and on
	// PostgreSQL it is the database.
	Dump func(ctx context.Context, w io.Writer) error

	Log *slog.Logger
}

// ExportFile is the first portable format's name inside an archive: every
// table in one JSON document. No longer written; an archive that has it
// still restores.
const ExportFile = "wui-export.json"

// Service takes and prunes backups.
type Service struct {
	dataDir  string
	dir      string
	keep     int
	snapshot func(context.Context, string) error
	dump     func(context.Context, io.Writer) error
	dbFile   string
	log      *slog.Logger

	// Only one backup runs at a time. Two at once would read the database
	// mid-write from two directions and cost more than they are worth.
	mu sync.Mutex
}

func New(o Options) *Service {
	log := o.Log
	if log == nil {
		log = slog.Default()
	}
	dir := o.Dir
	if dir == "" {
		dir = filepath.Join(o.DataDir, "backups")
	}
	return &Service{
		dataDir:  o.DataDir,
		dir:      dir,
		keep:     o.Keep,
		snapshot: o.Snapshot,
		dump:     o.Dump,
		dbFile:   o.DBFile,
		log:      log,
	}
}

// Dir is where archives are kept.
func (s *Service) Dir() string { return s.dir }

// Create writes a new archive and applies retention.
func (s *Service) Create(ctx context.Context) (Archive, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.createLocked(ctx, "")
}

// createLocked is Create with the lock already held.
//
// Restore needs a backup of what it is about to replace, and it holds the lock
// for the whole operation — so it cannot call Create without deadlocking on
// itself. Splitting it is the alternative to a restore that quietly skips its
// own safety copy.
//
// keep names an archive retention must not remove whatever its age: the one
// a restore is about to unpack, which its own safety copy would otherwise
// push past the number kept and delete before it was read.
func (s *Service) createLocked(ctx context.Context, keep string) (Archive, error) {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return Archive{}, fmt.Errorf("backup: create %s: %w", s.dir, err)
	}

	password, err := s.password()
	if err != nil {
		return Archive{}, err
	}
	now := time.Now().UTC()
	name := s.freeName(filePrefix+now.Format(timeLayout), password != "")
	final := filepath.Join(s.dir, name)

	// Written to a temporary name and renamed, so a backup interrupted halfway
	// never sits in the directory looking like a good one.
	tmp, err := os.CreateTemp(s.dir, ".wui-backup-*")
	if err != nil {
		return Archive{}, fmt.Errorf("backup: temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return Archive{}, fmt.Errorf("backup: secure archive: %w", err)
	}

	// A consistent copy of the database is taken first and archived in place of
	// the live file, which a plain byte copy can catch mid-write -- and which,
	// in write-ahead-log mode, lacks whatever has not been checkpointed yet. A
	// snapshot that fails leaves the portable dump to carry the database; the
	// live file is not archived in its place, because a restore would take it
	// over the dump and quietly lose the latest changes.
	snapshot, cleanup, err := s.snapshotDB(ctx)
	if err != nil {
		s.log.Warn("could not take a consistent copy of the database; the backup carries its portable dump instead",
			"error", err)
	}
	defer cleanup()

	// Sealed as it is written when there is a password: the archive is
	// never on disk in the clear.
	var out io.WriteCloser = nopCloser{tmp}
	if password != "" {
		if out, err = newSealer(tmp, password); err != nil {
			tmp.Close()
			return Archive{}, fmt.Errorf("backup: seal: %w", err)
		}
	}
	if err := s.writeArchive(ctx, out, snapshot); err != nil {
		tmp.Close()
		return Archive{}, err
	}
	if err := out.Close(); err != nil {
		tmp.Close()
		return Archive{}, fmt.Errorf("backup: seal: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return Archive{}, fmt.Errorf("backup: close archive: %w", err)
	}
	if err := os.Rename(tmpName, final); err != nil {
		return Archive{}, fmt.Errorf("backup: install archive: %w", err)
	}

	info, err := os.Stat(final)
	if err != nil {
		return Archive{}, fmt.Errorf("backup: stat archive: %w", err)
	}

	s.prune(keep)
	s.log.Info("backup written", "file", name, "bytes", info.Size(), "encrypted", password != "")
	return Archive{Name: name, Size: info.Size(), Taken: now, Encrypted: password != ""}, nil
}

// nopCloser is a writer whose Close does nothing: the file under it is
// closed by its owner.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// password is the backup password, "" when none is set.
func (s *Service) password() (string, error) {
	b, ok, err := keyfile.Read(s.dataDir, passwordFile)
	if err != nil || !ok {
		return "", err
	}
	return string(b), nil
}

// PasswordSet reports whether archives are sealed.
func (s *Service) PasswordSet() bool {
	p, err := s.password()
	return err == nil && p != ""
}

// SetPassword seals every archive taken from now on with password, or none
// when it is "". Archives already on disk stay as they were: a sealed one
// still needs the password it was sealed with.
func (s *Service) SetPassword(password string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if password == "" {
		return keyfile.Remove(s.dataDir, passwordFile)
	}
	if len([]rune(password)) < MinPasswordLength {
		return fmt.Errorf("%w: a backup password is at least %d characters", ErrInvalid, MinPasswordLength)
	}
	return keyfile.Write(s.dataDir, passwordFile, []byte(password))
}

// ErrInvalid is input the backup service refuses.
var ErrInvalid = errors.New("backup: invalid")

// open reads an archive as gzip, through its seal when it has one.
func (s *Service) open(path, label string) (*gzip.Reader, io.Closer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("backup: open %q: %w", label, err)
	}
	br := bufio.NewReader(f)
	var r io.Reader = br
	if isSealed(br) {
		password, err := s.password()
		if err != nil {
			f.Close()
			return nil, nil, err
		}
		if r, err = openSealed(br, password); err != nil {
			f.Close()
			return nil, nil, err
		}
	}
	gz, err := gzip.NewReader(r)
	if err != nil {
		f.Close()
		return nil, nil, fmt.Errorf("backup: %q is not a gzip archive", label)
	}
	return gz, f, nil
}

// snapshotDB asks the database for a consistent copy of itself.
//
// The returned path replaces the live database inside the archive. When no
// snapshot function was supplied — or it fails — the live file is archived
// instead, which is worth more than no backup at all.
func (s *Service) snapshotDB(ctx context.Context) (string, func(), error) {
	noop := func() {}
	if s.snapshot == nil {
		return "", noop, nil
	}

	dir, err := os.MkdirTemp("", "wui-snap-*")
	if err != nil {
		return "", noop, fmt.Errorf("backup: snapshot directory: %w", err)
	}
	// Cleanup on the way out: nothing is left to do if it fails, and the error that brought us here is the one reported.
	cleanup := func() { _ = os.RemoveAll(dir) }

	dest := filepath.Join(dir, "wui.db")
	if err := s.snapshot(ctx, dest); err != nil {
		cleanup()
		return "", noop, err
	}
	return dest, cleanup, nil
}

func (s *Service) writeArchive(ctx context.Context, w io.Writer, dbSnapshot string) error {
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)

	// Whether the archive carries the database in either shape. One without
	// it is not a backup -- a restore refuses it -- and is failed here rather
	// than kept looking like one.
	carriesDB := false

	root := filepath.Clean(s.dataDir)
	backupsDir := filepath.Clean(s.dir)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// A file that vanished mid-walk is not worth failing the whole
			// backup for; the rest is still worth having.
			s.log.Debug("skipping an unreadable path", "path", path, "error", err)
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}

		clean := filepath.Clean(path)
		// Never archive the archives. On a server left alone for a year that
		// would compound into backups of backups of backups.
		if clean == backupsDir {
			return filepath.SkipDir
		}
		// And the directory scheduled backups used to go to before the
		// installer pointed them outside: an install upgraded from then still
		// has it, full of archives.
		if d.IsDir() && clean == filepath.Join(root, "backups") {
			return filepath.SkipDir
		}
		// A restore staged but not yet applied. Archiving it would put a whole
		// second copy of the data inside the backup, and restoring that backup
		// would stage the older one again.
		if d.IsDir() && (d.Name() == PendingDirName || d.Name() == PreviousDirName) {
			return filepath.SkipDir
		}
		// SQLite's sidecar files are meaningless without the moment they
		// belonged to, and restoring a stale one corrupts the database.
		if strings.HasSuffix(clean, ".db-wal") || strings.HasSuffix(clean, ".db-shm") {
			return nil
		}
		// Only the database is the database.
		if strings.HasSuffix(clean, ".db") && d.Name() != s.dbFile {
			return nil
		}
		// And only a consistent copy of it. With a snapshot to take, the live
		// file is never archived: the snapshot replaces it, or, when that
		// failed, the portable dump carries the data.
		if s.dbFile != "" && d.Name() == s.dbFile && !d.IsDir() && dbSnapshot == "" && s.snapshot != nil {
			return nil
		}
		// What the root helpers read, and the panel's own keys: never data,
		// never archived (runtimeDirs).
		if d.IsDir() {
			if rel, err := filepath.Rel(root, clean); err == nil && isRuntime(filepath.ToSlash(rel)+"/") {
				return filepath.SkipDir
			}
		}
		// An OpenVPN interface writes while it runs: its log (log-append, so it
		// only ever grows), its status file every ten seconds, its pid and the
		// scratch files under tmp. None of it is data, and the log alone can
		// outgrow the archive -- a 509 MB log in a 50 MB backup that Telegram
		// then refuses. The interface's configuration, keys and credentials in
		// the same directory are data and are still archived (ovpnRuntime).
		if rel, err := filepath.Rel(root, clean); err == nil {
			if isOvpnRuntime(filepath.ToSlash(rel), d.IsDir()) {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		// A dump waiting to be loaded is not data yet.
		// Nor one that failed to load and was set aside for the operator to
		// look at: the whole database in the clear, which a backup would
		// otherwise carry along every time after.
		switch strings.TrimSuffix(strings.TrimSuffix(d.Name(), ".failed"), ".tmp") {
		case PendingImportFile, PendingDumpFile:
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}

		rel, err := filepath.Rel(root, clean)
		if err != nil {
			return nil
		}

		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return fmt.Errorf("backup: header for %s: %w", rel, err)
		}
		hdr.Name = filepath.ToSlash(rel)

		// The database is archived from its snapshot under its own name, so a
		// restore puts a consistent file back where the live one belongs.
		source := clean
		if dbSnapshot != "" && strings.HasSuffix(clean, ".db") {
			if snapInfo, err := os.Stat(dbSnapshot); err == nil {
				source = dbSnapshot
				hdr.Size = snapInfo.Size()
			}
		}

		// Opened before the header is written: a file that cannot be read is
		// skipped whole, rather than leaving a header with no body behind it,
		// which makes the rest of the archive unreadable.
		f, err := os.Open(source)
		if err != nil {
			s.log.Debug("skipping an unreadable file", "path", source, "error", err)
			return nil
		}
		defer f.Close()

		if err := tw.WriteHeader(hdr); err != nil {
			return fmt.Errorf("backup: write header for %s: %w", rel, err)
		}
		if s.dbFile != "" && d.Name() == s.dbFile {
			carriesDB = true
		}

		// Exactly the number of bytes the header promised, no more and no
		// less. The size came from a stat taken a moment ago, and several of
		// these files are being written to while the backup runs — the panel's
		// own log most of all. An unbounded copy of a growing file makes tar
		// reject the entry and fails the whole backup, which would mean backups
		// only failing on a busy server.
		written, err := io.Copy(tw, io.LimitReader(f, hdr.Size))
		if err != nil {
			return fmt.Errorf("backup: copy %s: %w", rel, err)
		}
		if written < hdr.Size {
			// It shrank instead. The header is already written, so the entry
			// is padded to match rather than left short and unreadable.
			if _, err := io.CopyN(tw, zeroes{}, hdr.Size-written); err != nil {
				return fmt.Errorf("backup: pad %s: %w", rel, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	// The portable dump, last, in parts as it is read from the database: a
	// part in memory at a time, however large the panel. A dump that fails
	// part way leaves the parts written so far in the archive, which a
	// restore refuses -- they lack the dump's end -- so a failure here fails
	// the backup rather than leave one that cannot be restored.
	if s.dump != nil {
		pw := newPartWriter(tw)
		err := s.dump(ctx, pw)
		if err == nil {
			err = pw.Close()
		}
		if err != nil {
			if !carriesDB {
				return fmt.Errorf("backup: the database could not be copied: %w", err)
			}
			return fmt.Errorf("backup: the portable copy of the database failed: %w", err)
		}
		carriesDB = true
	}
	if !carriesDB {
		return fmt.Errorf("backup: the database could not be copied, so no backup was written; see the log for why")
	}
	if err := tw.Close(); err != nil {
		return fmt.Errorf("backup: finish archive: %w", err)
	}
	if err := gz.Close(); err != nil {
		return fmt.Errorf("backup: compress archive: %w", err)
	}
	return nil
}

// List returns the archives on disk, newest first.
func (s *Service) List() ([]Archive, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Archive{}, nil
		}
		return nil, fmt.Errorf("backup: read %s: %w", s.dir, err)
	}

	out := make([]Archive, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !isArchive(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, Archive{
			Name:      e.Name(),
			Size:      info.Size(),
			Taken:     takenAt(e.Name(), info.ModTime()),
			Encrypted: strings.HasSuffix(e.Name(), sealedSuffix),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Taken.After(out[j].Taken) })
	return out, nil
}

// Open returns a reader for one archive.
//
// The name is checked rather than joined blindly: it arrives from an HTTP
// request, and a name containing a path would otherwise read any file the panel
// can reach.
func (s *Service) Open(name string) (*os.File, Archive, error) {
	if !isArchive(name) || name != filepath.Base(name) {
		return nil, Archive{}, fmt.Errorf("backup: %q is not a backup file", name)
	}

	path := filepath.Join(s.dir, name)
	info, err := os.Stat(path)
	if err != nil {
		return nil, Archive{}, fmt.Errorf("backup: %q not found", name)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, Archive{}, fmt.Errorf("backup: open %q: %w", name, err)
	}
	return f, Archive{Name: name, Size: info.Size(), Taken: takenAt(name, info.ModTime()), Encrypted: strings.HasSuffix(name, sealedSuffix)}, nil
}

// Delete removes one archive.
func (s *Service) Delete(name string) error {
	if !isArchive(name) || name != filepath.Base(name) {
		return fmt.Errorf("backup: %q is not a backup file", name)
	}
	if err := os.Remove(filepath.Join(s.dir, name)); err != nil {
		return fmt.Errorf("backup: delete %q: %w", name, err)
	}
	return nil
}

// prune keeps the newest `keep` archives.
func (s *Service) prune(keep string) {
	if s.keep <= 0 {
		return
	}
	list, err := s.List()
	if err != nil || len(list) <= s.keep {
		return
	}
	for _, a := range list[s.keep:] {
		if a.Name == keep {
			continue
		}
		if err := os.Remove(filepath.Join(s.dir, a.Name)); err != nil {
			s.log.Warn("could not remove an old backup", "file", a.Name, "error", err)
			continue
		}
		s.log.Debug("removed an old backup", "file", a.Name)
	}
}

// runtimeDirs are the directories in the data directory that are not the
// panel's data but how it talks to the processes that run as root, or its
// own keys. Every one is rebuilt from the database at start, so a backup
// never takes them, and a restore never puts them back -- whatever an
// archive carries, since an archive is a file that may have come from
// anywhere:
//
//   - update: a release waiting for the root update helper, and its answer;
//   - l2tp, pptp, ikev2, openconnect: what the panel tells the root PPP
//     agent to run, and its answers -- restored, a description would start
//     an agent on a tunnel the panel never described;
//   - firewall: the ports the root firewall helper opens the moment the
//     file changes -- restored from a crafted archive, any port at all,
//     open until the panel wrote the file again;
//   - keys: the panel's own session and backup keys (keyfile), which open
//     the panel they belong to.
var runtimeDirs = []string{updateStageDir, "l2tp", "pptp", "ikev2", "openconnect", "firewall", keyfile.Dir}

// updateStageDir is where a downloaded update waits for the root helper,
// inside the data directory.
const updateStageDir = "update"

// ovpnRuntimeFiles are the files an OpenVPN interface rewrites while it runs,
// inside its own directory under openvpn/ in the data directory. Every one is
// either recreated by OpenVPN at start or of no interest after a restart, and
// openvpn.log in particular is only ever appended to, so archiving it makes
// every backup carry the server's whole history.
var ovpnRuntimeFiles = []string{"openvpn.log", "status", "openvpn.pid", "management.sock"}

// isOvpnRuntime reports whether a path in the data directory, slash-separated
// and relative to it, is one of an OpenVPN interface's runtime files or the
// tmp directory it writes its short-lived scratch files into. The rest of the
// interface directory -- server.conf, the certificates, the keys, the
// credentials, ccd -- is data and stays in the archive.
func isOvpnRuntime(rel string, isDir bool) bool {
	parts := strings.Split(strings.Trim(filepath.ToSlash(filepath.Clean("/"+rel)), "/"), "/")
	if len(parts) != 3 || parts[0] != "openvpn" || parts[1] == "" {
		return false
	}
	if isDir {
		return parts[2] == "tmp"
	}
	for _, name := range ovpnRuntimeFiles {
		if parts[2] == name {
			return true
		}
	}
	return false
}

// isRuntime reports whether a path in an archive, slash-separated and
// relative to the data directory, lies under one of runtimeDirs.
func isRuntime(rel string) bool {
	rel = strings.Trim(filepath.ToSlash(filepath.Clean("/"+rel)), "/")
	for _, d := range runtimeDirs {
		if rel == d || strings.HasPrefix(rel, d+"/") {
			return true
		}
	}
	return false
}

// freeName is base with the archive suffix, or base-2, base-3... when an
// archive by that name exists: two taken within the same second -- a manual
// one beside a scheduled one, a restore's safety copy beside either -- used to
// be written over one another. A sealed archive's name says so.
func (s *Service) freeName(base string, sealed bool) string {
	suffix := fileSuffix
	if sealed {
		suffix += sealedSuffix
	}
	name := base + suffix
	for n := 2; ; n++ {
		if _, err := os.Lstat(filepath.Join(s.dir, name)); os.IsNotExist(err) {
			return name
		}
		name = fmt.Sprintf("%s-%d%s", base, n, suffix)
	}
}

// zeroes pads a shortened file so its entry still matches its header.
type zeroes struct{}

func (zeroes) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

func isArchive(name string) bool {
	return strings.HasPrefix(name, filePrefix) &&
		(strings.HasSuffix(name, fileSuffix) || strings.HasSuffix(name, fileSuffix+sealedSuffix))
}

// takenAt reads the timestamp out of the filename, falling back to the file's
// own time for an archive copied in from somewhere else.
func takenAt(name string, fallback time.Time) time.Time {
	stamp := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), sealedSuffix), fileSuffix)
	if t, err := time.Parse(timeLayout, stamp); err == nil {
		return t.UTC()
	}
	return fallback.UTC()
}
