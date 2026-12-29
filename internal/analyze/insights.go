package analyze

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/dennislee928/github-recap-2025/internal/model"
)

type InsightInput struct {
	Current        *model.ContributionsCollection
	Previous       *model.ContributionsCollection // nil if unavailable
	PRs            []model.PRItem
	Issues         []model.IssueItem
	Releases       int
	Discussions    int
	Location       *time.Location
	IncludePrivate bool
}

const privateLabel = "private repository"

func repoMaps(cc *model.ContributionsCollection) []map[string]model.RepoContribLite {
	return []map[string]model.RepoContribLite{cc.ByRepoCommits, cc.ByRepoPRs, cc.ByRepoIssues, cc.ByRepoReviews}
}

func AddInsights(r *model.Recap, in InsightInput) {
	ins := &r.Insights

	// Monthly journey, weekend share and first/last active day come from the calendar.
	months := map[string]int{}
	total, weekend := 0, 0
	for _, d := range in.Current.Calendar {
		t, err := time.Parse("2006-01-02", d.Date)
		if err != nil || d.Count == 0 {
			continue
		}
		months[d.Date[:7]] += d.Count
		total += d.Count
		if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
			weekend += d.Count
		}
		ins.Milestones.ActiveDays++
		if ins.Milestones.FirstDay == "" {
			ins.Milestones.FirstDay = d.Date
		}
		ins.Milestones.LastDay = d.Date
	}
	for m := 1; m <= 12; m++ {
		k := fmt.Sprintf("%04d-%02d", r.Meta.Year, m)
		ins.Monthly = append(ins.Monthly, model.NamedCount{Name: k, Count: months[k]})
	}

	// Personality: night owl / early bird from PR and issue timestamps, else weekend habits.
	var stamps []time.Time
	for _, p := range in.PRs {
		stamps = append(stamps, p.CreatedAt)
	}
	for _, i := range in.Issues {
		stamps = append(stamps, i.CreatedAt)
	}
	night, morning := 0, 0
	for _, s := range stamps {
		switch h := s.In(in.Location).Hour(); {
		case h >= 22 || h < 4:
			night++
		case h >= 5 && h < 10:
			morning++
		}
	}
	p := &ins.Personality
	p.TimeZone = in.Location.String()
	morningShare := 0.0
	if len(stamps) > 0 {
		p.NightShare = float64(night) / float64(len(stamps))
		morningShare = float64(morning) / float64(len(stamps))
	}
	if total > 0 {
		p.WeekendShare = float64(weekend) / float64(total)
	}
	switch {
	case p.NightShare >= 0.3:
		p.Name, p.Reason = "Night Owl", fmt.Sprintf("%.0f%% of your PRs and issues were opened between 22:00 and 04:00", p.NightShare*100)
	case morningShare >= 0.3:
		p.Name, p.Reason = "Early Bird", fmt.Sprintf("%.0f%% of your PRs and issues were opened between 05:00 and 10:00", morningShare*100)
	case p.WeekendShare >= 0.3:
		p.Name, p.Reason = "Weekend Warrior", fmt.Sprintf("%.0f%% of your contributions landed on weekends", p.WeekendShare*100)
	default:
		p.Name, p.Reason = "Steady Builder", "Your work was spread across the week and the working day"
	}

	for i := range in.PRs {
		pr := in.PRs[i]
		if pr.IsPrivate && !in.IncludePrivate {
			continue
		}
		if f := ins.Milestones.FirstPR; f == nil || pr.CreatedAt.Before(f.CreatedAt) {
			ins.Milestones.FirstPR = &pr
		}
		if m := pr.MergedAt; m != nil && (ins.Milestones.LatestMerge == nil || m.After(*ins.Milestones.LatestMerge)) {
			ins.Milestones.LatestMerge = m
		}
	}

	if prev := in.Previous; prev != nil {
		c := in.Current
		ins.YearOverYear = []model.Compare{
			{Label: "Commits", Current: c.TotalCommits, Previous: prev.TotalCommits},
			{Label: "Pull requests", Current: c.TotalPRs, Previous: prev.TotalPRs},
			{Label: "Issues", Current: c.TotalIssues, Previous: prev.TotalIssues},
			{Label: "Reviews", Current: c.TotalReviews, Previous: prev.TotalReviews},
		}
	}

	// Repos and organizations.
	repos := map[string]bool{}
	orgs := map[string]int{}
	for _, m := range repoMaps(in.Current) {
		for name, v := range m {
			repos[name] = true
			if !v.IsOrg {
				continue
			}
			org := strings.SplitN(name, "/", 2)[0]
			if v.IsPrivate && !in.IncludePrivate {
				org = "private organization work"
			}
			orgs[org] += v.Count
		}
	}
	ins.TotalRepos = len(repos)
	ins.Organizations = topCounts(orgs, 8)
	if in.Previous != nil {
		old := map[string]bool{}
		for _, m := range repoMaps(in.Previous) {
			for name := range m {
				old[name] = true
			}
		}
		for name := range repos {
			if !old[name] {
				ins.NewRepos++
			}
		}
	}

	people := map[string]int{}
	for _, pr := range in.PRs {
		if pr.IsPrivate && !in.IncludePrivate {
			continue
		}
		for _, who := range pr.Reviewers {
			people[who]++
		}
	}
	ins.Collaborators = topCounts(people, 5)
	ins.Releases = in.Releases
	ins.Discussions = in.Discussions
	ins.Badges = badges(r)
}

func topCounts(m map[string]int, n int) []model.NamedCount {
	out := make([]model.NamedCount, 0, len(m))
	for k, v := range m {
		out = append(out, model.NamedCount{Name: k, Count: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Name < out[j].Name
		}
		return out[i].Count > out[j].Count
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func badges(r *model.Recap) []model.Badge {
	tiers := []string{"common", "rare", "epic", "legendary"}
	rules := []struct {
		name, unit string
		value      int
		steps      [4]int
	}{
		{"Streak Keeper", "day streak", r.Calendar.LongestStreak, [4]int{7, 30, 100, 365}},
		{"Committer", "commits", r.Totals.Commits, [4]int{100, 1000, 5000, 10000}},
		{"Shipper", "pull requests", r.Totals.PullRequests, [4]int{10, 100, 500, 2000}},
		{"Reviewer", "reviews", r.Totals.Reviews, [4]int{10, 50, 200, 1000}},
		{"Explorer", "repositories", r.Insights.TotalRepos, [4]int{5, 15, 40, 80}},
		{"Releaser", "releases", r.Insights.Releases, [4]int{1, 5, 20, 100}},
	}
	out := []model.Badge{}
	for _, rule := range rules {
		for i := 3; i >= 0; i-- {
			if rule.value >= rule.steps[i] {
				out = append(out, model.Badge{Name: rule.name, Tier: tiers[i], Detail: fmt.Sprintf("%d %s", rule.value, rule.unit)})
				break
			}
		}
	}
	return out
}

// Redact removes private repository names, PR titles and links from the recap.
// Counts are kept. Anything not known to be public is treated as private.
func Redact(r *model.Recap, cc *model.ContributionsCollection, prs []model.PRItem) {
	public := map[string]bool{}
	for _, m := range repoMaps(cc) {
		for name, v := range m {
			if !v.IsPrivate {
				public[name] = true
			}
		}
	}

	n := 0
	for i := range r.TopRepos {
		if !public[r.TopRepos[i].Repo] {
			n++
			r.TopRepos[i].Repo = fmt.Sprintf("%s #%d", privateLabel, n)
			r.TopRepos[i].IsPrivate = true
		}
	}

	reviews := []model.RepoContribLite{}
	for _, v := range r.Reviews.ByRepo {
		if public[v.Repo] {
			reviews = append(reviews, v)
		}
	}
	r.Reviews.ByRepo = reviews

	r.PRStats.BiggestPR = nil
	for i := range prs {
		p := prs[i]
		if p.IsPrivate {
			continue
		}
		if b := r.PRStats.BiggestPR; b == nil || p.Additions+p.Deletions > b.Additions+b.Deletions {
			r.PRStats.BiggestPR = &p
		}
	}

	if r.Growth != nil {
		kept := []model.GrowthRepo{}
		for _, g := range r.Growth.Repos {
			if !g.IsPrivate {
				kept = append(kept, g)
			}
		}
		r.Growth.Repos = kept
	}
}
