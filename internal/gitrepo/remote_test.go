package gitrepo

import "testing"

func TestParseRemoteURL(t *testing.T) {
	cases := map[string][3]string{
		"git@github.com:owner/repo.git":                 {"github.com", "owner", "repo"},
		"https://github.com/owner/repo.git":             {"github.com", "owner", "repo"},
		"ssh://git@git.example.com:2222/owner/repo.git": {"git.example.com", "owner", "repo"},
		"https://git.example.com/gitea/owner/repo":      {"git.example.com", "owner", "repo"},
		"HTTPS://GitHub.com/Owner/Repo":                 {"github.com", "Owner", "Repo"},
	}
	for raw, want := range cases {
		got, err := ParseRemoteURL(raw)
		if err != nil {
			t.Errorf("%s: %v", raw, err)
			continue
		}
		if got.Host != want[0] || got.Owner != want[1] || got.Name != want[2] {
			t.Errorf("%s: got %+v", raw, got)
		}
	}
	for _, bad := range []string{"", "https://github.com/repo", "nonsense", "/local/path"} {
		if _, err := ParseRemoteURL(bad); err == nil {
			t.Errorf("%q: expected error", bad)
		}
	}
}

func TestParseNamespacedRemoteURL(t *testing.T) {
	cases := []struct {
		raw, base string
		want      [3]string
	}{
		{"https://gitlab.com/group/project.git", "", [3]string{"gitlab.com", "group", "project"}},
		{"https://gitlab.com/gammeo/hello/prospection", "", [3]string{"gitlab.com", "gammeo/hello", "prospection"}},
		{"git@gitlab.com:gammeo/hello/prospection.git", "", [3]string{"gitlab.com", "gammeo/hello", "prospection"}},
		{"ssh://git@gitlab.com:2222/a/b/c/d.git", "", [3]string{"gitlab.com", "a/b/c", "d"}},
		// An instance under a sub-path: the HTTPS remote carries it, the SSH one does not.
		{"https://git.example.com/gitlab/group/sub/project.git", "/gitlab", [3]string{"git.example.com", "group/sub", "project"}},
		{"git@git.example.com:group/sub/project.git", "/gitlab", [3]string{"git.example.com", "group/sub", "project"}},
		// An SSH remote never carries the sub-path: a group named like it stays in the namespace.
		{"git@git.example.com:gitlab/sub/project.git", "/gitlab", [3]string{"git.example.com", "gitlab/sub", "project"}},
		{"ssh://git@git.example.com:2222/gitlab/sub/project.git", "/gitlab", [3]string{"git.example.com", "gitlab/sub", "project"}},
		{"http://git.example.com/gitlab/gitlab/sub/project.git", "/gitlab", [3]string{"git.example.com", "gitlab/sub", "project"}},
		{"https://git.example.com/GitLab/group/project", "gitlab/", [3]string{"git.example.com", "group", "project"}},
		// A group named like the sub-path, with nothing after it but the project, is a group.
		{"https://git.example.com/gitlab/project", "/gitlab", [3]string{"git.example.com", "gitlab", "project"}},
	}
	for _, c := range cases {
		got, err := ParseNamespacedRemoteURL(c.raw, c.base)
		if err != nil {
			t.Errorf("%s (base %q): %v", c.raw, c.base, err)
			continue
		}
		if got.Host != c.want[0] || got.Owner != c.want[1] || got.Name != c.want[2] {
			t.Errorf("%s (base %q): got %+v", c.raw, c.base, got)
		}
	}
	for _, bad := range []string{"", "https://gitlab.com/project", "nonsense", "https://gitlab.com/a//b"} {
		if _, err := ParseNamespacedRemoteURL(bad, ""); err == nil {
			t.Errorf("%q: expected error", bad)
		}
	}
}
