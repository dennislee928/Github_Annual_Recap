package githubapi

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dennislee928/github-recap-2025/internal/model"
)

// GitHub search returns at most 1000 results per query, so query month by month.
func monthRanges(from, to time.Time) []string {
	var out []string
	for start := from; !start.After(to); {
		next := time.Date(start.Year(), start.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		end := next.Add(-time.Second)
		if end.After(to) {
			end = to
		}
		out = append(out, start.Format(time.RFC3339)+".."+end.Format(time.RFC3339))
		start = next
	}
	return out
}

func (c *Client) SearchPullRequests(login string, from, to time.Time, maxResults int) ([]model.PRItem, error) {
	var all []model.PRItem
	for _, r := range monthRanges(from, to) {
		if len(all) >= maxResults {
			break
		}
		got, err := c.searchPR(login, fmt.Sprintf("author:%s is:pr created:%s", login, r), maxResults-len(all))
		if err != nil {
			return nil, err
		}
		all = append(all, got...)
	}
	return all, nil
}

func (c *Client) SearchIssuesOpenedClosed(login string, from, to time.Time, maxResults int) (opened []model.IssueItem, closed []model.IssueItem, err error) {
	for _, r := range monthRanges(from, to) {
		if len(opened) < maxResults {
			got, err := c.searchIssues(fmt.Sprintf("author:%s is:issue created:%s", login, r), maxResults-len(opened), true)
			if err != nil {
				return nil, nil, err
			}
			opened = append(opened, got...)
		}
		if len(closed) < maxResults {
			got, err := c.searchIssues(fmt.Sprintf("author:%s is:issue closed:%s", login, r), maxResults-len(closed), false)
			if err != nil {
				return nil, nil, err
			}
			closed = append(closed, got...)
		}
	}
	return opened, closed, nil
}

func (c *Client) searchPR(login, query string, maxResults int) ([]model.PRItem, error) {
	const q = `
query($q:String!, $after:String, $first:Int!) {
  search(query:$q, type:ISSUE, first:$first, after:$after) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on PullRequest {
        number
        title
        url
        createdAt
        merged
        mergedAt
        additions
        deletions
        repository { nameWithOwner isPrivate }
        reviews(first:10) { nodes { author { __typename login } } }
      }
    }
  }
}`

	var all []model.PRItem
	var after *string
	// Large pages can exceed GitHub's query time limit (502), so shrink on 5xx.
	size := 40
	for len(all) < maxResults {
		type resp struct {
			Search struct {
				IssueCount int `json:"issueCount"`
				PageInfo   struct {
					HasNextPage bool    `json:"hasNextPage"`
					EndCursor   *string `json:"endCursor"`
				} `json:"pageInfo"`
				Nodes []struct {
					Number     int        `json:"number"`
					Title      string     `json:"title"`
					URL        string     `json:"url"`
					CreatedAt  time.Time  `json:"createdAt"`
					Merged     bool       `json:"merged"`
					MergedAt   *time.Time `json:"mergedAt"`
					Additions  int        `json:"additions"`
					Deletions  int        `json:"deletions"`
					Repository struct {
						NameWithOwner string `json:"nameWithOwner"`
						IsPrivate     bool   `json:"isPrivate"`
					} `json:"repository"`
					Reviews struct {
						Nodes []struct {
							Author struct {
								Typename string `json:"__typename"`
								Login    string `json:"login"`
							} `json:"author"`
						} `json:"nodes"`
					} `json:"reviews"`
				} `json:"nodes"`
			} `json:"search"`
		}
		var out resp
		vars := map[string]any{"q": query, "first": size}
		if after != nil {
			vars["after"] = *after
		} else {
			vars["after"] = nil
		}
		if err := c.doGraphQL(context.Background(), q, vars, &out); err != nil {
			if size > 5 && isServerError(err) {
				size /= 2
				continue
			}
			return nil, err
		}
		for _, n := range out.Search.Nodes {
			var reviewers []string
			seen := map[string]bool{}
			for _, r := range n.Reviews.Nodes {
				a := r.Author
				if a.Typename == "User" && !strings.EqualFold(a.Login, login) && !seen[a.Login] {
					seen[a.Login] = true
					reviewers = append(reviewers, a.Login)
				}
			}
			all = append(all, model.PRItem{
				IsPrivate: n.Repository.IsPrivate,
				Reviewers: reviewers,
				Repo:      n.Repository.NameWithOwner,
				Number:    n.Number,
				Title:     n.Title,
				URL:       n.URL,
				CreatedAt: n.CreatedAt,
				Merged:    n.Merged,
				MergedAt:  n.MergedAt,
				Additions: n.Additions,
				Deletions: n.Deletions,
			})
			if len(all) >= maxResults {
				break
			}
		}
		if !out.Search.PageInfo.HasNextPage || out.Search.PageInfo.EndCursor == nil {
			break
		}
		after = out.Search.PageInfo.EndCursor
	}
	return all, nil
}

func (c *Client) searchIssues(query string, maxResults int, wantCreated bool) ([]model.IssueItem, error) {
	const q = `
query($q:String!, $after:String) {
  search(query:$q, type:ISSUE, first:100, after:$after) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes {
      ... on Issue {
        number
        title
        url
        createdAt
        closedAt
        repository { nameWithOwner isPrivate }
      }
    }
  }
}`

	var all []model.IssueItem
	var after *string
	for len(all) < maxResults {
		type resp struct {
			Search struct {
				IssueCount int `json:"issueCount"`
				PageInfo   struct {
					HasNextPage bool    `json:"hasNextPage"`
					EndCursor   *string `json:"endCursor"`
				} `json:"pageInfo"`
				Nodes []struct {
					Number     int        `json:"number"`
					Title      string     `json:"title"`
					URL        string     `json:"url"`
					CreatedAt  time.Time  `json:"createdAt"`
					ClosedAt   *time.Time `json:"closedAt"`
					Repository struct {
						NameWithOwner string `json:"nameWithOwner"`
						IsPrivate     bool   `json:"isPrivate"`
					} `json:"repository"`
				} `json:"nodes"`
			} `json:"search"`
		}
		var out resp
		vars := map[string]any{"q": query}
		if after != nil {
			vars["after"] = *after
		} else {
			vars["after"] = nil
		}
		if err := c.doGraphQL(context.Background(), q, vars, &out); err != nil {
			return nil, err
		}
		for _, n := range out.Search.Nodes {
			all = append(all, model.IssueItem{
				IsPrivate: n.Repository.IsPrivate,
				Repo:      n.Repository.NameWithOwner,
				Number:    n.Number,
				Title:     n.Title,
				URL:       n.URL,
				CreatedAt: n.CreatedAt,
				ClosedAt:  n.ClosedAt,
			})
			if len(all) >= maxResults {
				break
			}
		}
		if !out.Search.PageInfo.HasNextPage || out.Search.PageInfo.EndCursor == nil {
			break
		}
		after = out.Search.PageInfo.EndCursor
	}
	return all, nil
}
