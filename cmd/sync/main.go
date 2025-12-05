package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tazer/years-in-review/internal/db"
)

type GitHubClient struct {
	httpClient *http.Client
	token      string
	orgName    string
	baseURL    string
}

func NewGitHubClient(token, orgName string) *GitHubClient {
	return &GitHubClient{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		token:      token,
		orgName:    orgName,
		baseURL:    "https://api.github.com",
	}
}

func (c *GitHubClient) doRequest(ctx context.Context, endpoint string) ([]byte, http.Header, error) {
	url := c.baseURL + endpoint

	for retries := 0; retries < 3; retries++ {
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return nil, nil, err
		}

		req.Header.Set("Accept", "application/vnd.github.v3+json")
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, nil, err
		}

		// Check rate limit and wait if needed
		if remaining := resp.Header.Get("X-RateLimit-Remaining"); remaining == "0" || resp.StatusCode == 403 {
			resp.Body.Close()
			resetStr := resp.Header.Get("X-RateLimit-Reset")
			if resetStr != "" {
				var resetUnix int64
				fmt.Sscanf(resetStr, "%d", &resetUnix)
				if resetUnix > 0 {
					resetTime := time.Unix(resetUnix, 0)
					waitDuration := time.Until(resetTime) + time.Second
					if waitDuration > 0 {
						// Wait up to 1 hour automatically
						if waitDuration <= 60*time.Minute {
							log.Printf("⏳ Rate limited. Waiting %v until reset at %s...", waitDuration.Round(time.Second), resetTime.Format("15:04:05"))
							time.Sleep(waitDuration)
							continue
						}
						// More than 1 hour - show when to retry
						return nil, resp.Header, fmt.Errorf("rate limit exceeded. Resets at %s (%v from now)", resetTime.Format("15:04:05"), waitDuration.Round(time.Minute))
					}
				}
			}
			return nil, resp.Header, fmt.Errorf("rate limit exceeded (no reset time available)")
		}

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return nil, resp.Header, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		return body, resp.Header, err
	}

	return nil, nil, fmt.Errorf("max retries exceeded")
}

type Repo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Stars       int    `json:"stargazers_count"`
	Forks       int    `json:"forks_count"`
	Language    string `json:"language"`
	CreatedAt   string `json:"created_at"`
	PushedAt    string `json:"pushed_at"`
	Fork        bool   `json:"fork"`
	Private     bool   `json:"private"`
	Archived    bool   `json:"archived"`
}

type Commit struct {
	SHA    string `json:"sha"`
	Author struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
	} `json:"author"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Date string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

type PullRequest struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	State     string `json:"state"`
	CreatedAt string `json:"created_at"`
	MergedAt  string `json:"merged_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
}

type Issue struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	State     string `json:"state"`
	CreatedAt string `json:"created_at"`
	ClosedAt  string `json:"closed_at"`
	User      struct {
		Login string `json:"login"`
	} `json:"user"`
	PullRequest *struct{} `json:"pull_request"`
}

type Review struct {
	State       string `json:"state"`
	SubmittedAt string `json:"submitted_at"`
	User        struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
	} `json:"user"`
}

func main() {
	org := flag.String("org", "", "GitHub organization name")
	dbPath := flag.String("db", "./data/github.db", "Path to SQLite database")
	workers := flag.Int("workers", 5, "Number of concurrent workers")
	privateOnly := flag.Bool("private-only", true, "Only sync private repos (skip public/forked repos)")
	flag.Parse()

	token := os.Getenv("GITHUB_TOKEN")
	if token == "" {
		log.Fatal("GITHUB_TOKEN environment variable is required")
	}

	orgName := *org
	if orgName == "" {
		orgName = os.Getenv("GITHUB_ORG")
	}
	if orgName == "" {
		log.Fatal("Please provide organization name via -org flag or GITHUB_ORG environment variable")
	}

	log.Printf("🚀 Starting sync for organization: %s", orgName)
	log.Printf("📂 Database path: %s", *dbPath)

	// Initialize database
	database, err := db.New(*dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Initialize GitHub client
	client := NewGitHubClient(token, orgName)
	ctx := context.Background()

	// Fetch and save org info
	log.Println("📋 Fetching organization info...")
	err = syncOrgInfo(ctx, client, database)
	if err != nil {
		log.Printf("Warning: Failed to fetch org info: %v", err)
	}

	// Fetch all repos
	log.Println("📦 Fetching repositories...")
	allRepos, err := fetchAllRepos(ctx, client)
	if err != nil {
		log.Fatalf("Failed to fetch repos: %v", err)
	}
	log.Printf("Found %d total repositories", len(allRepos))

	// Filter repos based on flags
	var repos []Repo
	for _, repo := range allRepos {
		// Skip forks
		if repo.Fork {
			continue
		}
		// Skip public repos if private-only is set
		if *privateOnly && !repo.Private {
			continue
		}
		// Skip archived repos
		if repo.Archived {
			continue
		}
		repos = append(repos, repo)
	}
	log.Printf("After filtering: %d repositories (excluded %d forks/public/archived)", len(repos), len(allRepos)-len(repos))

	// Save repos to database
	for _, repo := range repos {
		err = database.SaveRepo(repo.Name, repo.Description, repo.Stars, repo.Forks, repo.Language, repo.CreatedAt)
		if err != nil {
			log.Printf("Warning: Failed to save repo %s: %v", repo.Name, err)
		}
	}

	// Sync commits, PRs, and issues for each repo
	var wg sync.WaitGroup
	repoChan := make(chan Repo, len(repos))
	var processedRepos int32

	// Start workers
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for repo := range repoChan {
				count := atomic.AddInt32(&processedRepos, 1)
				log.Printf("[%d/%d] Syncing %s...", count, len(repos), repo.Name)

				// Sync commits
				commits, err := fetchRepoCommits(ctx, client, repo.Name)
				if err != nil {
					log.Printf("  Warning: Failed to fetch commits for %s: %v", repo.Name, err)
				} else {
					for _, commit := range commits {
						database.SaveCommit(
							repo.Name,
							commit.SHA,
							commit.Author.Login,
							commit.Author.AvatarURL,
							truncate(commit.Commit.Message, 500),
							commit.Commit.Author.Date,
							0, 0,
						)
					}
					log.Printf("  ✓ %d commits", len(commits))
				}

				// Sync PRs and their reviews
				prs, err := fetchRepoPRs(ctx, client, repo.Name)
				if err != nil {
					log.Printf("  Warning: Failed to fetch PRs for %s: %v", repo.Name, err)
				} else {
					reviewCount := 0
					for _, pr := range prs {
						database.SavePullRequest(
							repo.Name,
							pr.Number,
							pr.Title,
							pr.User.Login,
							pr.State,
							pr.CreatedAt,
							pr.MergedAt,
						)

						// Fetch reviews for this PR
						reviews, err := fetchPRReviews(ctx, client, repo.Name, pr.Number)
						if err != nil {
							log.Printf("    Warning: Failed to fetch reviews for PR #%d: %v", pr.Number, err)
						} else {
							for _, review := range reviews {
								database.SaveReview(
									repo.Name,
									pr.Number,
									review.User.Login,
									review.User.AvatarURL,
									review.State,
									review.SubmittedAt,
								)
								reviewCount++
							}
						}
					}
					log.Printf("  ✓ %d pull requests, %d reviews", len(prs), reviewCount)
				}

				// Sync issues
				issues, err := fetchRepoIssues(ctx, client, repo.Name)
				if err != nil {
					log.Printf("  Warning: Failed to fetch issues for %s: %v", repo.Name, err)
				} else {
					for _, issue := range issues {
						// Skip PRs (they appear as issues too)
						if issue.PullRequest != nil {
							continue
						}
						database.SaveIssue(
							repo.Name,
							issue.Number,
							issue.Title,
							issue.User.Login,
							issue.State,
							issue.CreatedAt,
							issue.ClosedAt,
						)
					}
					log.Printf("  ✓ %d issues", len(issues))
				}

				// Small delay to avoid rate limiting
				time.Sleep(100 * time.Millisecond)
			}
		}(i)
	}

	// Send repos to workers
	for _, repo := range repos {
		repoChan <- repo
	}
	close(repoChan)

	// Wait for all workers to finish
	wg.Wait()

	// Mark sync as complete
	database.SetSyncStatus("last_sync", time.Now().Format(time.RFC3339))

	log.Println("✅ Sync complete!")
}

func syncOrgInfo(ctx context.Context, client *GitHubClient, database *db.DB) error {
	data, _, err := client.doRequest(ctx, "/orgs/"+client.orgName)
	if err != nil {
		return err
	}

	var org struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		AvatarURL   string `json:"avatar_url"`
		CreatedAt   string `json:"created_at"`
	}

	err = json.Unmarshal(data, &org)
	if err != nil {
		return err
	}

	return database.SaveOrgInfo(org.Name, org.Description, org.AvatarURL, org.CreatedAt, org)
}

func fetchAllRepos(ctx context.Context, client *GitHubClient) ([]Repo, error) {
	var allRepos []Repo
	page := 1

	for {
		endpoint := fmt.Sprintf("/orgs/%s/repos?per_page=100&page=%d&type=all", client.orgName, page)
		data, _, err := client.doRequest(ctx, endpoint)
		if err != nil {
			return allRepos, err
		}

		var repos []Repo
		err = json.Unmarshal(data, &repos)
		if err != nil {
			return allRepos, err
		}

		if len(repos) == 0 {
			break
		}

		allRepos = append(allRepos, repos...)
		log.Printf("  Fetched page %d (%d repos so far)", page, len(allRepos))

		page++
		if len(repos) < 100 {
			break
		}
	}

	return allRepos, nil
}

func fetchRepoCommits(ctx context.Context, client *GitHubClient, repoName string) ([]Commit, error) {
	var allCommits []Commit
	page := 1

	// Fetch commits from the last 5 years
	since := time.Now().AddDate(-5, 0, 0).Format(time.RFC3339)

	for {
		endpoint := fmt.Sprintf("/repos/%s/%s/commits?per_page=100&page=%d&since=%s",
			client.orgName, repoName, page, since)
		data, _, err := client.doRequest(ctx, endpoint)
		if err != nil {
			// Empty repos or no commits is not an error
			return allCommits, nil
		}

		var commits []Commit
		err = json.Unmarshal(data, &commits)
		if err != nil {
			return allCommits, nil
		}

		if len(commits) == 0 {
			break
		}

		allCommits = append(allCommits, commits...)

		page++
		// Continue until we get all commits
		if len(commits) < 100 {
			break
		}
	}

	return allCommits, nil
}

func fetchRepoPRs(ctx context.Context, client *GitHubClient, repoName string) ([]PullRequest, error) {
	var allPRs []PullRequest
	page := 1

	for {
		endpoint := fmt.Sprintf("/repos/%s/%s/pulls?state=all&per_page=100&page=%d",
			client.orgName, repoName, page)
		data, _, err := client.doRequest(ctx, endpoint)
		if err != nil {
			return allPRs, nil
		}

		var prs []PullRequest
		err = json.Unmarshal(data, &prs)
		if err != nil {
			return allPRs, nil
		}

		if len(prs) == 0 {
			break
		}

		allPRs = append(allPRs, prs...)

		page++
		if len(prs) < 100 {
			break
		}
	}

	return allPRs, nil
}

func fetchRepoIssues(ctx context.Context, client *GitHubClient, repoName string) ([]Issue, error) {
	var allIssues []Issue
	page := 1

	for {
		endpoint := fmt.Sprintf("/repos/%s/%s/issues?state=all&per_page=100&page=%d",
			client.orgName, repoName, page)
		data, _, err := client.doRequest(ctx, endpoint)
		if err != nil {
			return allIssues, nil
		}

		var issues []Issue
		err = json.Unmarshal(data, &issues)
		if err != nil {
			return allIssues, nil
		}

		if len(issues) == 0 {
			break
		}

		allIssues = append(allIssues, issues...)

		page++
		if len(issues) < 100 {
			break
		}
	}

	return allIssues, nil
}

func fetchPRReviews(ctx context.Context, client *GitHubClient, repoName string, prNumber int) ([]Review, error) {
	endpoint := fmt.Sprintf("/repos/%s/%s/pulls/%d/reviews", client.orgName, repoName, prNumber)
	data, _, err := client.doRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}

	var reviews []Review
	err = json.Unmarshal(data, &reviews)
	if err != nil {
		return nil, err
	}

	return reviews, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}
