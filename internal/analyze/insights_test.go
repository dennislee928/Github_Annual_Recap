package analyze

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/dennislee928/github-recap-2025/internal/model"
)

func TestRedactHidesPrivateNames(t *testing.T) {
	cc := &model.ContributionsCollection{
		ByRepoCommits: map[string]model.RepoContribLite{
			"secretorg/secret": {Repo: "secretorg/secret", Count: 9, IsPrivate: true, IsOrg: true},
			"me/open":          {Repo: "me/open", Count: 1},
		},
		ByRepoReviews: map[string]model.RepoContribLite{
			"secretorg/secret": {Repo: "secretorg/secret", Count: 2, IsPrivate: true, IsOrg: true},
		},
	}
	now := time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC)
	prs := []model.PRItem{{Repo: "secretorg/secret", Title: "secret title", Additions: 100, CreatedAt: now, IsPrivate: true, Reviewers: []string{"secretperson"}}}
	growth := &model.GrowthMetrics{Repos: []model.GrowthRepo{{Repo: "me/secret2", IsPrivate: true}}}
	r := BuildRecap("me", 2025, cc, prs, nil, nil, nil, growth)
	AddInsights(r, InsightInput{Current: cc, PRs: prs, Location: time.UTC})
	Redact(r, cc, prs)

	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "secret") {
		t.Fatalf("private data leaked: %s", b)
	}
	if !strings.Contains(string(b), "me/open") {
		t.Fatal("public repo missing")
	}
}
