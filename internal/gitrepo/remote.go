// Package gitrepo wraps the git command line for the operations Conclave needs.
package gitrepo

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/bornholm/conclave/internal/domain"
)

var scpLikeRe = regexp.MustCompile(`^(?:[\w.-]+@)?([\w.-]+):(.+)$`)

// ParseRemoteURL extracts host, owner and repository name from the URL
// formats used by Git remotes:
//
//	git@github.com:owner/repo.git
//	https://github.com/owner/repo.git
//	ssh://git@git.example.com:2222/owner/repo.git
//	https://git.example.com/gitea/owner/repo
//
// The owner is the second to last segment of the path, which suits forges
// whose repositories always live at owner/repo. GitLab nests projects in
// subgroups: use ParseNamespacedRemoteURL for it.
func ParseRemoteURL(raw string) (domain.Repository, error) {
	host, segs, err := splitRemoteURL(raw)
	if err != nil {
		return domain.Repository{}, err
	}
	return newRepository(raw, host, segs[len(segs)-2], segs[len(segs)-1])
}

// ParseNamespacedRemoteURL is ParseRemoteURL for a forge that nests projects
// in groups, GitLab: the owner is the whole namespace, every segment between
// the instance root and the project name ("group/subgroup"). basePath is the
// path the instance is served under ("/gitlab" for
// https://git.example.com/gitlab), empty at the root of its host. It is
// removed from the start of the remote path when it is there, which an SSH
// remote usually does not carry.
func ParseNamespacedRemoteURL(raw, basePath string) (domain.Repository, error) {
	host, segs, err := splitRemoteURL(raw)
	if err != nil {
		return domain.Repository{}, err
	}
	if base := strings.Split(strings.Trim(basePath, "/"), "/"); base[0] != "" && len(segs) > len(base)+1 && hasPrefixFold(segs, base) {
		segs = segs[len(base):]
	}
	return newRepository(raw, host, strings.Join(segs[:len(segs)-1], "/"), segs[len(segs)-1])
}

// splitRemoteURL returns the lowercased host of a remote URL and the segments
// of its path, without the .git suffix. There are at least two of them.
func splitRemoteURL(raw string) (string, []string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil, errors.New("empty remote URL")
	}
	var host, path string
	switch {
	case strings.Contains(raw, "://"):
		u, err := url.Parse(raw)
		if err != nil {
			return "", nil, fmt.Errorf("parse remote URL: %w", err)
		}
		host, path = u.Hostname(), u.Path
	default:
		m := scpLikeRe.FindStringSubmatch(raw)
		if m == nil {
			return "", nil, fmt.Errorf("unrecognized remote URL %q", raw)
		}
		host, path = m[1], m[2]
	}
	path = strings.Trim(path, "/")
	path = strings.TrimSuffix(path, ".git")
	segs := strings.Split(path, "/")
	if len(segs) < 2 {
		return "", nil, fmt.Errorf("remote URL %q does not contain owner/repo", raw)
	}
	return strings.ToLower(host), segs, nil
}

func newRepository(raw, host, owner, name string) (domain.Repository, error) {
	repo := domain.Repository{Host: host, Owner: owner, Name: name}
	if repo.Host == "" || repo.Owner == "" || repo.Name == "" || strings.HasPrefix(owner, "/") || strings.HasSuffix(owner, "/") || strings.Contains(owner, "//") {
		return domain.Repository{}, fmt.Errorf("remote URL %q is incomplete", raw)
	}
	return repo, nil
}

func hasPrefixFold(segs, prefix []string) bool {
	for i, p := range prefix {
		if !strings.EqualFold(segs[i], p) {
			return false
		}
	}
	return true
}
