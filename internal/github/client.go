package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/tazer/years-in-review/internal/models"
)

type Client struct {
	httpClient *http.Client
	token      string
	orgName    string
	baseURL    string
	cache      map[string]interface{}
	cacheMu    sync.RWMutex
}

func NewClient(token, orgName string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		token:      token,
		orgName:    orgName,
		baseURL:    "https://api.github.com",
		cache:      make(map[string]interface{}),
	}
}

func (c *Client) doRequest(ctx context.Context, endpoint string) ([]byte, error) {
	url := c.baseURL + endpoint
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/vnd.github.v3+json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %s - %s", resp.Status, string(body))
	}

	return io.ReadAll(resp.Body)
}

func (c *Client) GetOrgOverview(ctx context.Context) (*models.OrgOverview, error) {
	data, err := c.doRequest(ctx, "/orgs/"+c.orgName)
	if err != nil {
		return nil, err
	}

	var orgData struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		AvatarURL   string `json:"avatar_url"`
		CreatedAt   string `json:"created_at"`
		PublicRepos int    `json:"public_repos"`
	}

	err = json.Unmarshal(data, &orgData)
	if err != nil {
		return nil, err
	}

	// Parse created year to determine years range
	createdTime, err := time.Parse(time.RFC3339, orgData.CreatedAt)
	if err != nil {
		createdTime = time.Now().AddDate(-5, 0, 0) // Default to 5 years ago
	}

	years := []models.YearSummary{}
	currentYear := time.Now().Year()
	for y := createdTime.Year(); y <= currentYear; y++ {
		years = append(years, models.YearSummary{Year: y})
	}

	// Get member count
	membersData, err := c.doRequest(ctx, "/orgs/"+c.orgName+"/members?per_page=1")
	memberCount := 0
	if err == nil {
		var members []interface{}
		json.Unmarshal(membersData, &members)
		memberCount = len(members)
	}

	return &models.OrgOverview{
		Name:         orgData.Name,
		Description:  orgData.Description,
		AvatarURL:    orgData.AvatarURL,
		CreatedAt:    orgData.CreatedAt,
		TotalRepos:   orgData.PublicRepos,
		TotalMembers: memberCount,
		Years:        years,
	}, nil
}

func (c *Client) GetYearStats(ctx context.Context, year int) (*models.YearStats, error) {
	stats := &models.YearStats{
		Year: year,
	}

	// Fetch repos
	repos, err := c.getOrgRepos(ctx)
	if err != nil {
		return nil, err
	}
	stats.TotalRepos = len(repos)

	// Aggregate stats from repos
	contributorMap := make(map[string]*models.ContributorStats)
	languageMap := make(map[string]int)
	monthlyMap := make(map[string]*models.MonthlyActivity)

	// Initialize monthly activity
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	for _, m := range months {
		monthlyMap[m] = &models.MonthlyActivity{Month: m}
	}

	var repoStats []models.RepoStats
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Limit concurrent requests
	sem := make(chan struct{}, 5)

	for _, repo := range repos {
		wg.Add(1)
		go func(repoName string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Get commit activity for this repo in the year
			commits, err := c.getRepoCommits(ctx, repoName, year)
			if err != nil {
				return
			}

			mu.Lock()
			defer mu.Unlock()

			stats.TotalCommits += len(commits)

			for _, commit := range commits {
				// Track contributors
				author := commit.Author
				if author != "" {
					if _, ok := contributorMap[author]; !ok {
						contributorMap[author] = &models.ContributorStats{
							Username:  author,
							AvatarURL: commit.AvatarURL,
						}
					}
					contributorMap[author].Commits++
				}

				// Track monthly activity
				if commit.Month != "" {
					monthlyMap[commit.Month].Commits++
				}
			}
		}(repo.Name)
	}

	wg.Wait()

	// Get PRs and issues for the year
	prs, issues := c.getPRsAndIssues(ctx, year)
	stats.TotalPRs = len(prs)
	stats.TotalIssues = len(issues)

	// Convert maps to slices
	for _, contrib := range contributorMap {
		stats.TopContributors = append(stats.TopContributors, *contrib)
	}
	stats.TotalContributors = len(stats.TopContributors)

	// Sort top contributors by commits
	sort.Slice(stats.TopContributors, func(i, j int) bool {
		return stats.TopContributors[i].Commits > stats.TopContributors[j].Commits
	})
	if len(stats.TopContributors) > 10 {
		stats.TopContributors = stats.TopContributors[:10]
	}

	// Sort repos by commits
	sort.Slice(repoStats, func(i, j int) bool {
		return repoStats[i].Commits > repoStats[j].Commits
	})
	if len(repoStats) > 10 {
		repoStats = repoStats[:10]
	}
	stats.TopRepos = repoStats

	// Convert monthly map to slice
	for _, m := range months {
		stats.MonthlyActivity = append(stats.MonthlyActivity, *monthlyMap[m])
	}

	// Get language stats
	for lang, lines := range languageMap {
		stats.LanguageBreakdown = append(stats.LanguageBreakdown, models.LanguageStats{
			Name:       lang,
			LinesCount: lines,
			Color:      getLanguageColor(lang),
		})
	}

	// Calculate language percentages
	totalLines := 0
	for _, l := range stats.LanguageBreakdown {
		totalLines += l.LinesCount
	}
	for i := range stats.LanguageBreakdown {
		if totalLines > 0 {
			stats.LanguageBreakdown[i].Percentage = float64(stats.LanguageBreakdown[i].LinesCount) / float64(totalLines) * 100
		}
	}

	// Generate fun facts
	stats.FunFacts = c.generateFunFacts(stats)

	return stats, nil
}

type repoInfo struct {
	Name        string
	Description string
	Stars       int
	Forks       int
}

func (c *Client) getOrgRepos(ctx context.Context) ([]repoInfo, error) {
	var allRepos []repoInfo
	page := 1

	for {
		data, err := c.doRequest(ctx, fmt.Sprintf("/orgs/%s/repos?per_page=100&page=%d", c.orgName, page))
		if err != nil {
			return allRepos, err
		}

		var repos []struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Stars       int    `json:"stargazers_count"`
			Forks       int    `json:"forks_count"`
		}

		err = json.Unmarshal(data, &repos)
		if err != nil {
			return allRepos, err
		}

		if len(repos) == 0 {
			break
		}

		for _, r := range repos {
			allRepos = append(allRepos, repoInfo{
				Name:        r.Name,
				Description: r.Description,
				Stars:       r.Stars,
				Forks:       r.Forks,
			})
		}

		page++
		if len(repos) < 100 {
			break
		}
	}

	return allRepos, nil
}

type commitInfo struct {
	Author    string
	AvatarURL string
	Month     string
	Date      time.Time
}

func (c *Client) getRepoCommits(ctx context.Context, repo string, year int) ([]commitInfo, error) {
	since := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	until := time.Date(year, 12, 31, 23, 59, 59, 0, time.UTC).Format(time.RFC3339)

	var allCommits []commitInfo
	page := 1

	for {
		endpoint := fmt.Sprintf("/repos/%s/%s/commits?since=%s&until=%s&per_page=100&page=%d",
			c.orgName, repo, since, until, page)

		data, err := c.doRequest(ctx, endpoint)
		if err != nil {
			return allCommits, nil // Return what we have, don't fail completely
		}

		var commits []struct {
			Author struct {
				Login     string `json:"login"`
				AvatarURL string `json:"avatar_url"`
			} `json:"author"`
			Commit struct {
				Author struct {
					Date string `json:"date"`
				} `json:"author"`
			} `json:"commit"`
		}

		err = json.Unmarshal(data, &commits)
		if err != nil {
			return allCommits, nil
		}

		if len(commits) == 0 {
			break
		}

		for _, c := range commits {
			date, _ := time.Parse(time.RFC3339, c.Commit.Author.Date)
			allCommits = append(allCommits, commitInfo{
				Author:    c.Author.Login,
				AvatarURL: c.Author.AvatarURL,
				Month:     date.Format("Jan"),
				Date:      date,
			})
		}

		page++
		if len(commits) < 100 || page > 10 { // Limit pages to avoid rate limiting
			break
		}
	}

	return allCommits, nil
}

func (c *Client) getPRsAndIssues(ctx context.Context, year int) (prs []interface{}, issues []interface{}) {
	since := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)

	// Search for PRs
	prEndpoint := fmt.Sprintf("/search/issues?q=org:%s+type:pr+created:%d-01-01..%d-12-31&per_page=100",
		c.orgName, year, year)
	prData, err := c.doRequest(ctx, prEndpoint)
	if err == nil {
		var result struct {
			TotalCount int           `json:"total_count"`
			Items      []interface{} `json:"items"`
		}
		json.Unmarshal(prData, &result)
		prs = result.Items
		// Use total count instead of items if available
		if result.TotalCount > 0 {
			prs = make([]interface{}, result.TotalCount)
		}
	}

	// Search for issues
	issueEndpoint := fmt.Sprintf("/search/issues?q=org:%s+type:issue+created:%d-01-01..%d-12-31&per_page=100",
		c.orgName, year, year)
	issueData, err := c.doRequest(ctx, issueEndpoint)
	if err == nil {
		var result struct {
			TotalCount int           `json:"total_count"`
			Items      []interface{} `json:"items"`
		}
		json.Unmarshal(issueData, &result)
		issues = result.Items
		if result.TotalCount > 0 {
			issues = make([]interface{}, result.TotalCount)
		}
	}

	_ = since // Used in query string
	return prs, issues
}

func (c *Client) generateFunFacts(stats *models.YearStats) []models.FunFact {
	facts := []models.FunFact{}

	if stats.TotalCommits > 0 {
		avgPerDay := float64(stats.TotalCommits) / 365
		facts = append(facts, models.FunFact{
			Icon:        "🔥",
			Title:       "Daily Commits",
			Description: "Average commits per day",
			Value:       fmt.Sprintf("%.1f", avgPerDay),
		})
	}

	if len(stats.TopContributors) > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "👑",
			Title:       "Top Contributor",
			Description: "Most commits this year",
			Value:       stats.TopContributors[0].Username,
		})
	}

	// Find busiest month
	busiestMonth := ""
	maxActivity := 0
	for _, m := range stats.MonthlyActivity {
		if m.Commits > maxActivity {
			maxActivity = m.Commits
			busiestMonth = m.Month
		}
	}
	if busiestMonth != "" {
		facts = append(facts, models.FunFact{
			Icon:        "📈",
			Title:       "Busiest Month",
			Description: "Most active month",
			Value:       busiestMonth,
		})
	}

	// Lines of code equivalent
	if stats.TotalCommits > 0 {
		estimatedLines := stats.TotalCommits * 50 // Rough estimate
		facts = append(facts, models.FunFact{
			Icon:        "📝",
			Title:       "Est. Lines Changed",
			Description: "Approximate lines modified",
			Value:       formatNumber(estimatedLines),
		})
	}

	// Coffee estimate (1 commit = 0.5 cups of coffee)
	coffees := stats.TotalCommits / 2
	if coffees > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "☕",
			Title:       "Coffee Consumed",
			Description: "Estimated cups of coffee",
			Value:       formatNumber(coffees),
		})
	}

	return facts
}

func getLanguageColor(lang string) string {
	colors := map[string]string{
		"Go":         "#00ADD8",
		"JavaScript": "#f1e05a",
		"TypeScript": "#3178c6",
		"Python":     "#3572A5",
		"Rust":       "#dea584",
		"Java":       "#b07219",
		"C++":        "#f34b7d",
		"C":          "#555555",
		"Ruby":       "#701516",
		"PHP":        "#4F5D95",
		"Swift":      "#F05138",
		"Kotlin":     "#A97BFF",
		"Scala":      "#c22d40",
		"Shell":      "#89e051",
		"HTML":       "#e34c26",
		"CSS":        "#563d7c",
		"Vue":        "#41b883",
		"Svelte":     "#ff3e00",
	}
	if color, ok := colors[lang]; ok {
		return color
	}
	return "#858585"
}

func formatNumber(n int) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000)
	}
	return strconv.Itoa(n)
}
