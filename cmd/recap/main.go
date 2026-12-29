package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/dennislee928/github-recap-2025/internal/analyze"
	"github.com/dennislee928/github-recap-2025/internal/config"
	"github.com/dennislee928/github-recap-2025/internal/githubapi"
	"github.com/dennislee928/github-recap-2025/internal/model"
)

func main() {
	var (
		user           = flag.String("user", "", "GitHub username (login)")
		year           = flag.Int("year", 0, "Year for recap (default: current year; previous year during January)")
		tz             = flag.String("tz", "UTC", "IANA time zone for time-of-day insights, e.g. Asia/Taipei")
		includePrivate = flag.Bool("include-private", false, "Show private repo names, PR titles and links in the output")
		out            = flag.String("out", "./web/recap.json", "Output JSON path")
		skipGrowth     = flag.Bool("skip-growth", false, "Skip stars/forks gained calculation (rate-limit heavy)")
		maxSearch      = flag.Int("max-search", 5000, "Max results to pull from GraphQL search queries")
	)
	flag.Parse()

	if *user == "" {
		log.Fatal("--user is required")
	}

	cfg, err := config.FromEnv()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	loc, err := time.LoadLocation(*tz)
	if err != nil {
		log.Fatalf("--tz: %v", err)
	}
	now := time.Now().UTC()
	if *year == 0 {
		*year = now.Year()
		if now.Month() == time.January {
			*year--
		}
	}

	from := time.Date(*year, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(*year, 12, 31, 23, 59, 59, 0, time.UTC)

	if to.After(now) {
		to = now.Truncate(time.Second)
	}

	client := githubapi.New(cfg)

	log.Printf("Fetching contributionsCollection for %s %d...", *user, *year)
	cc, err := client.FetchContributionsCollection(*user, from, to)
	if err != nil {
		log.Fatalf("FetchContributionsCollection: %v", err)
	}

	log.Printf("Fetching PR details via GraphQL search (max=%d)...", *maxSearch)
	prs, err := client.SearchPullRequests(*user, from, to, *maxSearch)
	if err != nil {
		log.Fatalf("SearchPullRequests: %v", err)
	}

	log.Printf("Fetching Issue details via GraphQL search (opened/closed)...")
	issuesOpened, issuesClosed, err := client.SearchIssuesOpenedClosed(*user, from, to, *maxSearch)
	if err != nil {
		log.Fatalf("SearchIssuesOpenedClosed: %v", err)
	}

	log.Printf("Fetching repo language stats via REST (weighted bytes)...")
	langAgg, err := client.FetchLanguagesForContributedRepos(cc)
	if err != nil {
		log.Printf("WARN: FetchLanguagesForContributedRepos: %v", err)
	}

	var growth *model.GrowthMetrics
	if !*skipGrowth {
		log.Printf("Calculating stars/forks gained in %d for owned repos (may be slow)...", *year)
		growth, err = client.CalcStarsForksGainedOwnedRepos(*user, from, to)
		if err != nil {
			log.Printf("WARN: CalcStarsForksGainedOwnedRepos: %v", err)
		}
	}

	recap := analyze.BuildRecap(*user, *year, cc, prs, issuesOpened, issuesClosed, langAgg, growth)

	log.Printf("Fetching previous year, releases and discussions...")
	prev, err := client.FetchContributionsCollection(*user, from.AddDate(-1, 0, 0), to.AddDate(-1, 0, 0))
	if err != nil {
		log.Printf("WARN: previous year: %v", err)
		prev = nil
	}
	releases, err := client.CountReleases(*user, from, to)
	if err != nil {
		log.Printf("WARN: releases: %v", err)
	}
	discussions, err := client.CountDiscussions(*user, from, to)
	if err != nil {
		log.Printf("WARN: discussions: %v", err)
	}

	analyze.AddInsights(recap, analyze.InsightInput{
		Current: cc, Previous: prev, PRs: prs, Issues: issuesOpened,
		Releases: releases, Discussions: discussions, Location: loc,
		IncludePrivate: *includePrivate,
	})
	if !*includePrivate {
		analyze.Redact(recap, cc, prs)
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatalf("mkdir out dir: %v", err)
	}

	f, err := os.Create(*out)
	if err != nil {
		log.Fatalf("create out: %v", err)
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(recap); err != nil {
		log.Fatalf("write json: %v", err)
	}

	fmt.Printf("OK: wrote %s\n", *out)
}
