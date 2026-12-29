package model

import "time"

type NamedCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type Badge struct {
	Name   string `json:"name"`
	Tier   string `json:"tier"` // common, rare, epic, legendary (fixed thresholds, not percentiles)
	Detail string `json:"detail"`
}

type Compare struct {
	Label    string `json:"label"`
	Current  int    `json:"current"`
	Previous int    `json:"previous"`
}

type Insights struct {
	Personality struct {
		Name         string  `json:"name"`
		Reason       string  `json:"reason"`
		NightShare   float64 `json:"night_share"`
		WeekendShare float64 `json:"weekend_share"`
		TimeZone     string  `json:"time_zone"`
	} `json:"personality"`
	Monthly    []NamedCount `json:"monthly"`
	Milestones struct {
		ActiveDays  int        `json:"active_days"`
		FirstDay    string     `json:"first_day"`
		LastDay     string     `json:"last_day"`
		FirstPR     *PRItem    `json:"first_pr,omitempty"`
		LatestMerge *time.Time `json:"latest_merge,omitempty"`
	} `json:"milestones"`
	YearOverYear  []Compare    `json:"year_over_year"`
	Organizations []NamedCount `json:"organizations"`
	Collaborators []NamedCount `json:"collaborators"`
	TotalRepos    int          `json:"total_repos"`
	NewRepos      int          `json:"new_repos"`
	Releases      int          `json:"releases"`
	Discussions   int          `json:"discussions"`
	Badges        []Badge      `json:"badges"`
}
