package factory

import (
	"context"
	"os/exec"
	"testing"

	"github.com/bornholm/conclave/internal/config"
	"github.com/bornholm/conclave/internal/gitrepo"
)

func TestRepository(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"remote", "add", "origin", "https://gitlab.com/gammeo/hello/prospection.git"},
		{"remote", "add", "gitea", "https://git.example.com/gitea/owner/repo.git"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	ctx := context.Background()
	git, err := gitrepo.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		cfg         config.ForgeConfig
		owner, name string
	}{
		{config.ForgeConfig{Provider: config.ProviderGitLab, Remote: "origin", BaseURL: "https://gitlab.com"}, "gammeo/hello", "prospection"},
		{config.ForgeConfig{Provider: config.ProviderGitLab, Remote: "origin", BaseURL: "https://gitlab.com/api/v4/"}, "gammeo/hello", "prospection"},
		// Gitea keeps owner/repo, whatever sub-path its instance is served under.
		{config.ForgeConfig{Provider: config.ProviderGitea, Remote: "gitea", BaseURL: "https://git.example.com/gitea"}, "owner", "repo"},
	}
	for _, c := range cases {
		repo, err := Repository(ctx, git, c.cfg)
		if err != nil {
			t.Errorf("%s %s: %v", c.cfg.Provider, c.cfg.BaseURL, err)
			continue
		}
		if repo.Owner != c.owner || repo.Name != c.name {
			t.Errorf("%s %s: got %s/%s, want %s/%s", c.cfg.Provider, c.cfg.BaseURL, repo.Owner, repo.Name, c.owner, c.name)
		}
	}
}

func TestInstancePath(t *testing.T) {
	for base, want := range map[string]string{
		"https://gitlab.com":                    "",
		"https://gitlab.com/":                   "",
		"https://gitlab.com/api/v4":             "",
		"https://git.example.com/gitlab":        "/gitlab",
		"https://git.example.com/gitlab/api/v4": "/gitlab",
	} {
		if got := instancePath(base); got != want {
			t.Errorf("%s: got %q, want %q", base, got, want)
		}
	}
}
