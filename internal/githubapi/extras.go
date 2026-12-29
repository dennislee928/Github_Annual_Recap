package githubapi

import (
	"context"
	"strings"
	"time"
)

func inRange(t, from, to time.Time) bool { return !t.Before(from) && !t.After(to) }

// CountReleases counts releases the user authored in their own public repos
// (the 100 most recently pushed repos, 30 newest releases each).
func (c *Client) CountReleases(login string, from, to time.Time) (int, error) {
	const q = `
query($login:String!) {
  user(login:$login) {
    repositories(first:100, ownerAffiliations:OWNER, privacy:PUBLIC, orderBy:{field:PUSHED_AT, direction:DESC}) {
      nodes { releases(first:30, orderBy:{field:CREATED_AT, direction:DESC}) { nodes { createdAt author { login } } } }
    }
  }
}`
	var out struct {
		User struct {
			Repositories struct {
				Nodes []struct {
					Releases struct {
						Nodes []struct {
							CreatedAt time.Time `json:"createdAt"`
							Author    struct {
								Login string `json:"login"`
							} `json:"author"`
						} `json:"nodes"`
					} `json:"releases"`
				} `json:"nodes"`
			} `json:"repositories"`
		} `json:"user"`
	}
	if err := c.doGraphQL(context.Background(), q, map[string]any{"login": login}, &out); err != nil {
		return 0, err
	}
	n := 0
	for _, r := range out.User.Repositories.Nodes {
		for _, rel := range r.Releases.Nodes {
			if strings.EqualFold(rel.Author.Login, login) && inRange(rel.CreatedAt, from, to) {
				n++
			}
		}
	}
	return n, nil
}

// CountDiscussions counts discussions the user started in the range.
func (c *Client) CountDiscussions(login string, from, to time.Time) (int, error) {
	const q = `
query($login:String!, $after:String) {
  user(login:$login) {
    repositoryDiscussions(first:100, after:$after, orderBy:{field:CREATED_AT, direction:DESC}) {
      pageInfo { hasNextPage endCursor }
      nodes { createdAt }
    }
  }
}`
	n := 0
	var after *string
	for {
		var out struct {
			User struct {
				RepositoryDiscussions struct {
					PageInfo struct {
						HasNextPage bool    `json:"hasNextPage"`
						EndCursor   *string `json:"endCursor"`
					} `json:"pageInfo"`
					Nodes []struct {
						CreatedAt time.Time `json:"createdAt"`
					} `json:"nodes"`
				} `json:"repositoryDiscussions"`
			} `json:"user"`
		}
		if err := c.doGraphQL(context.Background(), q, map[string]any{"login": login, "after": after}, &out); err != nil {
			return n, err
		}
		d := out.User.RepositoryDiscussions
		for _, x := range d.Nodes {
			if x.CreatedAt.Before(from) {
				return n, nil
			}
			if inRange(x.CreatedAt, from, to) {
				n++
			}
		}
		if !d.PageInfo.HasNextPage || d.PageInfo.EndCursor == nil {
			return n, nil
		}
		after = d.PageInfo.EndCursor
	}
}
