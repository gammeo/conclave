package factory

import (
	"context"
	"net/url"
	"strings"

	"github.com/bornholm/conclave/internal/config"
	"github.com/bornholm/conclave/internal/domain"
	"github.com/bornholm/conclave/internal/gitrepo"
)

// Repository resolves the configured remote into the repository identity the
// forge backend expects. GitLab nests projects in groups, so its owner is the
// whole namespace ("group/subgroup"): reading only the last two segments of
// the remote would send the API to another project, or to none. The other
// forges keep owner/repo.
func Repository(ctx context.Context, git *gitrepo.Git, cfg config.ForgeConfig) (domain.Repository, error) {
	if cfg.Provider == config.ProviderGitLab {
		return git.NamespacedRepository(ctx, cfg.Remote, instancePath(cfg.BaseURL))
	}
	return git.Repository(ctx, cfg.Remote)
}

// instancePath is the path a GitLab instance is served under, "/gitlab" for
// https://git.example.com/gitlab, without the /api/v4 suffix base_url may
// carry. It is empty for an instance at the root of its host.
func instancePath(baseURL string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.TrimRight(u.Path, "/"), "/api/v4")
}
