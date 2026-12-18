package worktree

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/pixel365/gondon/internal/filelock"
)

var taskName = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,47}$")
var deviceName = regexp.MustCompile("^(con|prn|aux|nul|com[0-9]|lpt[0-9])$")

const (
	phaseCreating = "creating"
	PhaseReady    = "ready"
	phaseRemoving = "removing"
)

type Store struct {
	Source, Common, ID, Trees, State, Base string
	Dirty                                  bool
}
type Record struct {
	Created      time.Time
	Path         string
	Branch       string
	RepoID       string
	Name         string
	Source       string
	DirectoryID  string
	Registration string
	RemovalOID   string
	Base         string
	Config       string
	Phase        string
	Engine       string
	Run          string
	Version      int
}

func ValidateName(name string) error {
	if !taskName.MatchString(name) || deviceName.MatchString(name) {
		return fmt.Errorf("invalid worktree name %q", name)
	}
	return nil
}

// Canonical resolves existing ancestors even when the final path does not exist.
func Canonical(p string) (string, error) {
	p, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	// #nosec G703 -- This function resolves the supplied path to check containment.
	if _, err = os.Lstat(p); errors.Is(err, os.ErrNotExist) && filepath.Dir(p) != p {
		parent, err := Canonical(filepath.Dir(p))
		if err != nil {
			return "", err
		}
		return filepath.Join(parent, filepath.Base(p)), nil
	}
	return filepath.EvalSymlinks(p)
}

func Contains(parent, p string) bool {
	rel, err := filepath.Rel(parent, p)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

func Overlap(a, b string) bool { return Contains(a, b) || Contains(b, a) }

func Open(ctx context.Context, launch bool) (Store, error) {
	var s Store
	cwd, err := os.Getwd()
	if err != nil {
		return s, err
	}
	cwd, err = Canonical(cwd)
	if err != nil {
		return s, err
	}
	list, err := git(ctx, cwd, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return s, err
	}
	primary, _, _ := bytes.Cut(list, []byte{0})
	if !bytes.HasPrefix(primary, []byte("worktree ")) {
		return s, fmt.Errorf("missing primary worktree")
	}
	s.Source, err = Canonical(strings.TrimPrefix(string(primary), "worktree "))
	if err != nil {
		return s, err
	}
	if _, err = value(ctx, cwd, "rev-parse", "--show-toplevel"); err != nil {
		return s, err
	}
	if launch && cwd != s.Source {
		return s, fmt.Errorf("run from primary worktree root %q", s.Source)
	}
	common, err := value(ctx, cwd, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return s, err
	}
	s.Common, err = Canonical(common)
	if err != nil {
		return s, err
	}
	s.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(s.Common)))
	if err = s.storage(); err != nil {
		return s, err
	}
	if launch {
		s.Base, err = value(ctx, s.Source, "rev-parse", "--verify", "HEAD^{commit}")
		if err != nil {
			return s, err
		}
		status, err := git(ctx, s.Source, "status", "--porcelain=v1", "-z", "--untracked-files=all")
		if err != nil {
			return s, err
		}
		s.Dirty = len(status) > 0
	}
	return s, nil
}

func (s Store) Lock(name string) (*os.File, error) {
	if err := ValidateName(name); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.State, 0700); err != nil {
		return nil, err
	}
	p := filepath.Join(s.State, name+".lock")
	real, err := Canonical(p)
	if err != nil || real != p {
		return nil, fmt.Errorf("unsafe lock path %q", p)
	}
	lock, err := filelock.Acquire(p, false)
	if err != nil {
		return nil, fmt.Errorf("worktree %q busy or inaccessible: %w", name, err)
	}
	return lock, nil
}

func (s Store) Read(name string) (Record, error) {
	var r Record
	if err := ValidateName(name); err != nil {
		return r, err
	}
	p := filepath.Join(s.State, name+".json")
	info, err := os.Lstat(p)
	if err != nil {
		return r, err
	}
	if !info.Mode().IsRegular() {
		return r, fmt.Errorf("unsafe metadata file %q", p)
	}
	real, err := Canonical(p)
	if err != nil || real != p {
		return r, fmt.Errorf("unsafe metadata path %q", p)
	}
	// #nosec G304 -- A regular file under the verified private state directory.
	data, err := os.ReadFile(p)
	if err != nil {
		return r, err
	}
	if err = json.Unmarshal(data, &r); err != nil {
		return r, err
	}
	if r.Version != 1 || r.RepoID != s.ID || r.Source != s.Source || r.Path != filepath.Join(s.Trees, name) ||
		r.Name != name ||
		r.Branch != "gondon/"+name ||
		!validOID(r.Base) {
		return r, fmt.Errorf("inconsistent metadata for %q", name)
	}
	return r, nil
}

func validOID(oid string) bool {
	_, err := hex.DecodeString(oid)
	return err == nil && (len(oid) == 40 || len(oid) == 64)
}

func (s Store) Save(r Record) error {
	f, err := os.CreateTemp(s.State, ".record-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	err = json.NewEncoder(f).Encode(r)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(s.State, r.Name+".json"))
}

func RandomID() (string, error) {
	var buf [16]byte
	_, err := rand.Read(buf[:])
	return hex.EncodeToString(buf[:]), err
}

var ErrTaskExists = errors.New("managed worktree already exists")

func (s Store) Available(ctx context.Context, name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if _, err := s.Read(name); err == nil {
		return fmt.Errorf("%w: %q", ErrTaskExists, name)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if _, err := os.Lstat(filepath.Join(s.Trees, name)); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("worktree path for %q is occupied or inaccessible", name)
	}
	ref := "refs/heads/gondon/" + name
	if _, err := git(ctx, s.Source, "check-ref-format", ref); err != nil {
		return err
	}
	refs, err := git(ctx, s.Source, "for-each-ref", "--format=%(refname)", ref)
	if err != nil {
		return err
	}
	if len(refs) > 0 {
		return fmt.Errorf("branch gondon/%s exists; choose a different worktree name", name)
	}
	return nil
}

func (s Store) Create(ctx context.Context, name, config string) (Record, error) {
	r := Record{
		Version: 1,
		RepoID:  s.ID,
		Name:    name,
		Source:  s.Source,
		Path:    filepath.Join(s.Trees, name),
		Branch:  "gondon/" + name,
		Base:    s.Base,
		Config:  config,
		Created: time.Now().UTC(),
		Phase:   phaseCreating,
	}
	if err := s.Available(ctx, name); err != nil {
		return r, err
	}
	if err := os.MkdirAll(s.Trees, 0700); err != nil {
		return r, err
	}
	if err := s.Save(r); err != nil {
		return r, err
	}
	// Reserve the directory exclusively and record its identity before Git registers it.
	if err := os.Mkdir(r.Path, 0o700); err != nil {
		return r, err
	}
	id, err := directoryID(r.Path)
	if err != nil {
		return r, err
	}
	r.DirectoryID = id
	if err := s.Save(r); err != nil {
		return r, err
	}
	if _, err := git(ctx, s.Source, "worktree", "add", "-b", r.Branch, "--", r.Path, r.Base); err != nil {
		return r, fmt.Errorf("inspect %q and %s: %w", r.Path, r.Branch, err)
	}
	reg, err := s.registration(ctx, r)
	if err != nil {
		return r, err
	}
	r.Registration = reg
	r.Phase = PhaseReady
	if err := s.Verify(ctx, r); err != nil {
		return r, err
	}
	if err := s.Save(r); err != nil {
		return r, fmt.Errorf("record %q at %q: %w", r.Branch, r.Path, err)
	}
	return r, nil
}

func (s Store) registration(ctx context.Context, r Record) (string, error) {
	p, err := filepath.EvalSymlinks(r.Path)
	if err != nil {
		return "", err
	}
	if p != r.Path {
		return "", fmt.Errorf("worktree path changed: %q", p)
	}
	list, err := git(ctx, s.Source, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return "", err
	}
	for entry := range bytes.SplitSeq(list, []byte{0, 0}) {
		fields := strings.Split(string(entry), "\x00")
		if fields[0] != "worktree "+r.Path {
			continue
		}
		if err := checkFields(fields[1:], r.Branch); err != nil {
			return "", err
		}
		return s.verifyGitDirectory(ctx, p)
	}
	return "", fmt.Errorf("registration or branch changed for %q; inspect git worktree list --porcelain", r.Path)
}

func (s Store) Verify(ctx context.Context, r Record) error {
	if r.Phase != PhaseReady {
		return fmt.Errorf("worktree %q is %s; inspect git worktree list --porcelain", r.Path, r.Phase)
	}
	identity, err := directoryID(r.Path)
	if err != nil {
		return err
	}
	if identity != r.DirectoryID {
		return fmt.Errorf("directory identity changed for %q", r.Path)
	}
	id, err := s.registration(ctx, r)
	if err != nil {
		return err
	}
	if id != r.Registration {
		return fmt.Errorf("registration ID changed for %q", r.Path)
	}
	return nil
}

// Ready verifies a usable checkout without writing metadata. Callers that
// persist a recovered record must hold the task lock.
func (s Store) Ready(ctx context.Context, r Record) (Record, error) {
	switch r.Phase {
	case PhaseReady:
		return r, s.Verify(ctx, r)
	case phaseCreating:
		if r.DirectoryID == "" {
			return r, fmt.Errorf(
				"creation of %q did not record directory ownership; inspect git worktree list --porcelain",
				r.Path,
			)
		}
		reg, err := s.registration(ctx, r)
		if err != nil {
			return r, err
		}
		if r.Registration != "" && r.Registration != reg {
			return r, fmt.Errorf("registration changed during creation of %q", r.Path)
		}
		r.Registration = reg
	case phaseRemoving:
	default:
		return r, fmt.Errorf("unexpected worktree phase %q", r.Phase)
	}
	phase := r.Phase
	r.Phase = PhaseReady
	if err := s.Verify(ctx, r); err != nil {
		return r, err
	}
	if err := s.Supported(ctx, r.Path, "HEAD"); err != nil {
		return r, err
	}
	if phase == phaseCreating {
		if err := verifyCreatedCheckout(ctx, r); err != nil {
			return r, err
		}
	}
	r.RemovalOID = ""
	return r, nil
}

func verifyCreatedCheckout(ctx context.Context, r Record) error {
	head, err := value(ctx, r.Path, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	status, err := git(ctx, r.Path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return err
	}
	if head != r.Base || len(status) != 0 {
		return fmt.Errorf("incomplete or modified checkout at %q; inspect before recovery", r.Path)
	}
	return nil
}

type Engine interface {
	EngineID(context.Context) (string, error)
	RunPresent(context.Context, string) (bool, error)
}

func (s Store) CheckStopped(ctx context.Context, r Record, engine Engine) error {
	id, err := engine.EngineID(ctx)
	if err != nil {
		return err
	}
	if r.Engine != id {
		return fmt.Errorf("reconnect to Docker engine %q to verify run %q", r.Engine, r.Run)
	}
	present, err := engine.RunPresent(ctx, r.Run)
	if err != nil {
		return err
	}
	if present {
		return fmt.Errorf("worktree busy; inspect docker ps -a --filter label=app.gondon.worktree-run=%s", r.Run)
	}
	return nil
}

func (s *Store) storage() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	for _, loc := range []struct {
		dest     *string
		env      string
		fallback string
		sub      string
	}{
		{dest: &s.Trees, env: "XDG_DATA_HOME", fallback: "share", sub: "worktrees"},
		{dest: &s.State, env: "XDG_STATE_HOME", fallback: "state", sub: "worktree-state"},
	} {
		root := os.Getenv(loc.env)
		if root == "" {
			root = filepath.Join(home, ".local", loc.fallback)
		}
		root, err = Canonical(root)
		if err != nil {
			return err
		}
		path := filepath.Join(root, "gondon", loc.sub, s.ID)
		real, err := Canonical(path)
		if err != nil {
			return err
		}
		if path != real || Overlap(path, s.Source) || Overlap(path, s.Common) {
			return fmt.Errorf("unsafe worktree storage %q", path)
		}
		*loc.dest = path
	}
	if Overlap(s.Trees, s.State) {
		return fmt.Errorf("overlapping worktree and metadata directories")
	}
	return nil
}

func checkFields(fields []string, branch string) error {
	expected := false
	for _, f := range fields {
		if f == "branch refs/heads/"+branch {
			expected = true
		}
		if strings.HasPrefix(f, "locked") || strings.HasPrefix(f, "prunable") {
			return fmt.Errorf("unavailable registration: %q", f)
		}
	}
	if !expected {
		return fmt.Errorf("expected branch %q; inspect git worktree list --porcelain", branch)
	}
	return nil
}

func (s Store) verifyGitDirectory(ctx context.Context, p string) (string, error) {
	root, err := value(ctx, p, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	if filepath.Clean(root) != p {
		return "", fmt.Errorf("unexpected Git working directory %q", root)
	}
	info, err := os.Lstat(filepath.Join(p, ".git"))
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("invalid worktree metadata at %q", p)
	}
	actualCommon, err := value(ctx, p, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "", err
	}
	actualCommon, err = Canonical(actualCommon)
	if err != nil || actualCommon != s.Common {
		return "", fmt.Errorf("invalid worktree metadata at %q", p)
	}
	admin, err := value(ctx, p, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	real, err := Canonical(admin)
	if err != nil || real != admin || filepath.Dir(admin) != filepath.Join(s.Common, "worktrees") {
		return "", fmt.Errorf("invalid worktree metadata at %q", p)
	}
	// #nosec G304 -- admin is verified against the common worktrees directory above.
	back, err := os.ReadFile(filepath.Join(admin, "gitdir"))
	if err != nil {
		return "", err
	}
	if strings.TrimSuffix(string(back), "\n") != filepath.Join(p, ".git") {
		return "", fmt.Errorf("invalid worktree metadata at %q", p)
	}
	return filepath.Base(admin), nil
}
