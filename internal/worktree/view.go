package worktree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ContainerGitDirectory = "/gondon/worktree/git"

type View struct {
	Directory string
	Objects   string
	Gitfile   string
}

// NewView creates a snapshot below a fresh private directory supplied by the caller.
// Mount all three returned paths read-only, with Objects over Directory/objects.
func NewView(ctx context.Context, tree, private, name string) (View, error) {
	var view View
	ref := "refs/heads/gondon/" + name
	if _, err := git(ctx, tree, "check-ref-format", ref); err != nil {
		return view, err
	}
	actual, err := value(ctx, tree, "symbolic-ref", "HEAD")
	if err != nil {
		return view, err
	}
	if actual != ref {
		return view, fmt.Errorf("expected branch %q, found %q", ref, actual)
	}
	split, err := value(ctx, tree, "rev-parse", "--shared-index-path")
	if err != nil {
		return view, err
	}
	if split != "" {
		return view, fmt.Errorf("split index is unsupported")
	}
	config, err := viewConfig(ctx, tree)
	if err != nil {
		return view, err
	}
	oid, err := value(ctx, tree, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return view, err
	}
	view.Directory = filepath.Join(private, "git")
	view.Gitfile = filepath.Join(private, "gitfile")
	view.Objects, err = value(ctx, tree, "rev-parse", "--path-format=absolute", "--git-path", "objects")
	if err != nil {
		return view, err
	}
	index, err := readIndex(ctx, tree)
	if err != nil {
		return view, err
	}
	for _, dir := range []string{"objects", filepath.Dir(ref)} {
		if err := os.MkdirAll(filepath.Join(view.Directory, dir), 0700); err != nil {
			return view, err
		}
	}
	for path, data := range map[string][]byte{
		view.Gitfile:                            []byte("gitdir: " + ContainerGitDirectory + "\n"),
		filepath.Join(view.Directory, "index"):  index,
		filepath.Join(view.Directory, "config"): []byte(config),
		filepath.Join(view.Directory, "HEAD"):   []byte("ref: " + ref + "\n"),
		filepath.Join(view.Directory, ref):      []byte(strings.TrimSpace(oid) + "\n"),
	} {
		if err := os.WriteFile(path, data, 0600); err != nil {
			return view, err
		}
	}
	return view, nil
}

func viewConfig(ctx context.Context, tree string) (string, error) {
	format, err := value(ctx, tree, "rev-parse", "--show-object-format")
	if err != nil {
		return "", err
	}
	config := "[core]\n\tbare = false\n"
	switch format {
	case "sha1":
	case "sha256":
		config += "\trepositoryformatversion = 1\n[extensions]\n\tobjectFormat = sha256\n"
	default:
		return "", fmt.Errorf("unsupported Git object format %q", format)
	}
	return config, nil
}

func readIndex(ctx context.Context, tree string) ([]byte, error) {
	indexPath, err := value(ctx, tree, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(indexPath)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("unsafe worktree index %q", indexPath)
	}
	// #nosec G304 -- A regular index file located by Git in the verified task registration.
	index, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, err
	}
	return index, nil
}
