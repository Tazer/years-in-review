package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/tazer/years-in-review/internal/models"
)

type DB struct {
	conn *sql.DB
}

func New(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	err = db.migrate()
	if err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS org_info (
		id INTEGER PRIMARY KEY,
		name TEXT,
		description TEXT,
		avatar_url TEXT,
		created_at TEXT,
		data TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS repos (
		id INTEGER PRIMARY KEY,
		name TEXT UNIQUE,
		description TEXT,
		stars INTEGER DEFAULT 0,
		forks INTEGER DEFAULT 0,
		language TEXT,
		created_at TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS commits (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		repo_name TEXT,
		sha TEXT,
		author_login TEXT,
		author_avatar TEXT,
		message TEXT,
		date TEXT,
		additions INTEGER DEFAULT 0,
		deletions INTEGER DEFAULT 0,
		UNIQUE(repo_name, sha)
	);

	CREATE TABLE IF NOT EXISTS pull_requests (
		id INTEGER PRIMARY KEY,
		repo_name TEXT,
		number INTEGER,
		title TEXT,
		author_login TEXT,
		state TEXT,
		created_at TEXT,
		merged_at TEXT,
		UNIQUE(repo_name, number)
	);

	CREATE TABLE IF NOT EXISTS issues (
		id INTEGER PRIMARY KEY,
		repo_name TEXT,
		number INTEGER,
		title TEXT,
		author_login TEXT,
		state TEXT,
		created_at TEXT,
		closed_at TEXT,
		UNIQUE(repo_name, number)
	);

	CREATE TABLE IF NOT EXISTS reviews (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		repo_name TEXT,
		pr_number INTEGER,
		reviewer_login TEXT,
		reviewer_avatar TEXT,
		state TEXT,
		submitted_at TEXT,
		UNIQUE(repo_name, pr_number, reviewer_login, submitted_at)
	);

	CREATE TABLE IF NOT EXISTS year_stats_cache (
		year INTEGER PRIMARY KEY,
		data TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS sync_status (
		key TEXT PRIMARY KEY,
		value TEXT,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_commits_date ON commits(date);
	CREATE INDEX IF NOT EXISTS idx_commits_author ON commits(author_login);
	CREATE INDEX IF NOT EXISTS idx_prs_created ON pull_requests(created_at);
	CREATE INDEX IF NOT EXISTS idx_prs_author ON pull_requests(author_login);
	CREATE INDEX IF NOT EXISTS idx_issues_created ON issues(created_at);
	CREATE INDEX IF NOT EXISTS idx_reviews_submitted ON reviews(submitted_at);
	CREATE INDEX IF NOT EXISTS idx_reviews_reviewer ON reviews(reviewer_login);
	`

	_, err := db.conn.Exec(schema)
	return err
}

func (db *DB) Close() error {
	return db.conn.Close()
}

// SaveOrgInfo saves organization info
func (db *DB) SaveOrgInfo(name, description, avatarURL, createdAt string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	_, err = db.conn.Exec(`
		INSERT OR REPLACE INTO org_info (id, name, description, avatar_url, created_at, data, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, name, description, avatarURL, createdAt, string(jsonData))
	return err
}

// GetOrgInfo retrieves organization info
func (db *DB) GetOrgInfo() (*models.OrgOverview, error) {
	var name, description, avatarURL, createdAt, data sql.NullString
	err := db.conn.QueryRow(`SELECT name, description, avatar_url, created_at, data FROM org_info WHERE id = 1`).
		Scan(&name, &description, &avatarURL, &createdAt, &data)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	overview := &models.OrgOverview{
		Name:        name.String,
		Description: description.String,
		AvatarURL:   avatarURL.String,
		CreatedAt:   createdAt.String,
	}

	// Get years with data including commit and PR counts
	rows, err := db.conn.Query(`
		SELECT
			strftime('%Y', date) as year,
			COUNT(*) as commits,
			(SELECT COUNT(*) FROM pull_requests WHERE strftime('%Y', created_at) = strftime('%Y', c.date)) as prs
		FROM commits c
		GROUP BY strftime('%Y', date)
		ORDER BY year
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ys models.YearSummary
			if err := rows.Scan(&ys.Year, &ys.Commits, &ys.PRs); err == nil {
				overview.Years = append(overview.Years, ys)
			}
		}
	}

	// Get repo count
	db.conn.QueryRow(`SELECT COUNT(*) FROM repos`).Scan(&overview.TotalRepos)

	return overview, nil
}

// SaveRepo saves a repository
func (db *DB) SaveRepo(name, description string, stars, forks int, language, createdAt string) error {
	_, err := db.conn.Exec(`
		INSERT OR REPLACE INTO repos (name, description, stars, forks, language, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, name, description, stars, forks, language, createdAt)
	return err
}

// SaveCommit saves a commit
func (db *DB) SaveCommit(repoName, sha, authorLogin, authorAvatar, message, date string, additions, deletions int) error {
	_, err := db.conn.Exec(`
		INSERT OR IGNORE INTO commits (repo_name, sha, author_login, author_avatar, message, date, additions, deletions)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, repoName, sha, authorLogin, authorAvatar, message, date, additions, deletions)
	return err
}

// SavePullRequest saves a pull request
func (db *DB) SavePullRequest(repoName string, number int, title, authorLogin, state, createdAt, mergedAt string) error {
	_, err := db.conn.Exec(`
		INSERT OR REPLACE INTO pull_requests (repo_name, number, title, author_login, state, created_at, merged_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, repoName, number, title, authorLogin, state, createdAt, mergedAt)
	return err
}

// SaveIssue saves an issue
func (db *DB) SaveIssue(repoName string, number int, title, authorLogin, state, createdAt, closedAt string) error {
	_, err := db.conn.Exec(`
		INSERT OR REPLACE INTO issues (repo_name, number, title, author_login, state, created_at, closed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, repoName, number, title, authorLogin, state, createdAt, closedAt)
	return err
}

// SaveReview saves a PR review
func (db *DB) SaveReview(repoName string, prNumber int, reviewerLogin, reviewerAvatar, state, submittedAt string) error {
	_, err := db.conn.Exec(`
		INSERT OR IGNORE INTO reviews (repo_name, pr_number, reviewer_login, reviewer_avatar, state, submitted_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, repoName, prNumber, reviewerLogin, reviewerAvatar, state, submittedAt)
	return err
}

// GetYearStats computes stats for a specific year from cached data
func (db *DB) GetYearStats(year int) (*models.YearStats, error) {
	stats := &models.YearStats{Year: year}
	yearStr := fmt.Sprintf("%d", year)

	// Total commits
	err := db.conn.QueryRow(`
		SELECT COUNT(*) FROM commits WHERE strftime('%Y', date) = ?
	`, yearStr).Scan(&stats.TotalCommits)
	if err != nil {
		return nil, err
	}

	// Total PRs
	db.conn.QueryRow(`
		SELECT COUNT(*) FROM pull_requests WHERE strftime('%Y', created_at) = ?
	`, yearStr).Scan(&stats.TotalPRs)

	// Total Issues
	db.conn.QueryRow(`
		SELECT COUNT(*) FROM issues WHERE strftime('%Y', created_at) = ?
	`, yearStr).Scan(&stats.TotalIssues)

	// Total Repos with activity
	db.conn.QueryRow(`
		SELECT COUNT(DISTINCT repo_name) FROM commits WHERE strftime('%Y', date) = ?
	`, yearStr).Scan(&stats.TotalRepos)

	// Top contributors - get all contributors with after-hours stats
	// After hours = before 6am UTC or after 3pm UTC (8am-5pm UTC+2)
	rows, err := db.conn.Query(`
		SELECT author_login, author_avatar, COUNT(*) as commit_count,
		       COALESCE(SUM(additions), 0) as total_adds,
		       SUM(CASE WHEN CAST(strftime('%H', date) AS INTEGER) < 6
		                OR CAST(strftime('%H', date) AS INTEGER) >= 15
		           THEN 1 ELSE 0 END) as after_hours_count
		FROM commits
		WHERE strftime('%Y', date) = ? AND author_login != ''
		GROUP BY author_login
		ORDER BY commit_count DESC
	`, yearStr)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var c models.ContributorStats
			rows.Scan(&c.Username, &c.AvatarURL, &c.Commits, &c.LinesAdded, &c.AfterHoursCommits)
			stats.TopContributors = append(stats.TopContributors, c)
		}
	}
	stats.TotalContributors = len(stats.TopContributors)

	// Add repo breakdown for top contributors (top 20)
	for i := range stats.TopContributors {
		if i >= 20 {
			break
		}
		stats.TopContributors[i].RepoBreakdown = db.getCommitRepoBreakdown(stats.TopContributors[i].Username, yearStr)
	}

	// Top PR authors - join with commits to get avatar URLs
	prAuthorRows, err := db.conn.Query(`
		SELECT p.author_login,
		       COALESCE((SELECT c.author_avatar FROM commits c WHERE c.author_login = p.author_login LIMIT 1), '') as avatar,
		       COUNT(*) as pr_count
		FROM pull_requests p
		WHERE strftime('%Y', p.created_at) = ? AND p.author_login != ''
		GROUP BY p.author_login
		ORDER BY pr_count DESC
	`, yearStr)
	if err == nil {
		defer prAuthorRows.Close()
		for prAuthorRows.Next() {
			var c models.ContributorStats
			prAuthorRows.Scan(&c.Username, &c.AvatarURL, &c.PRs)
			stats.TopPRAuthors = append(stats.TopPRAuthors, c)
		}
	}

	// Add repo breakdown for top PR authors (top 20)
	for i := range stats.TopPRAuthors {
		if i >= 20 {
			break
		}
		stats.TopPRAuthors[i].RepoBreakdown = db.getPRRepoBreakdown(stats.TopPRAuthors[i].Username, yearStr)
	}

	// Top reviewers (people who reviewed PRs - APPROVED, CHANGES_REQUESTED, or COMMENTED)
	reviewerRows, err := db.conn.Query(`
		SELECT reviewer_login, reviewer_avatar, COUNT(*) as review_count
		FROM reviews
		WHERE strftime('%Y', submitted_at) = ? AND reviewer_login != ''
		  AND state IN ('APPROVED', 'CHANGES_REQUESTED', 'COMMENTED')
		GROUP BY reviewer_login
		ORDER BY review_count DESC
	`, yearStr)
	if err == nil {
		defer reviewerRows.Close()
		for reviewerRows.Next() {
			var c models.ContributorStats
			reviewerRows.Scan(&c.Username, &c.AvatarURL, &c.Reviews)
			stats.TopReviewers = append(stats.TopReviewers, c)
		}
	}

	// Add repo breakdown for top reviewers (top 20)
	for i := range stats.TopReviewers {
		if i >= 20 {
			break
		}
		stats.TopReviewers[i].RepoBreakdown = db.getReviewRepoBreakdown(stats.TopReviewers[i].Username, yearStr)
	}

	// Monthly activity - use strftime for proper date extraction
	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	for i, monthName := range months {
		monthNum := fmt.Sprintf("%02d", i+1)

		ma := models.MonthlyActivity{Month: monthName}
		db.conn.QueryRow(`
			SELECT COUNT(*) FROM commits
			WHERE strftime('%Y', date) = ? AND strftime('%m', date) = ?
		`, fmt.Sprintf("%d", year), monthNum).Scan(&ma.Commits)

		db.conn.QueryRow(`
			SELECT COUNT(*) FROM pull_requests
			WHERE strftime('%Y', created_at) = ? AND strftime('%m', created_at) = ?
		`, fmt.Sprintf("%d", year), monthNum).Scan(&ma.PRs)

		db.conn.QueryRow(`
			SELECT COUNT(*) FROM issues
			WHERE strftime('%Y', created_at) = ? AND strftime('%m', created_at) = ?
		`, fmt.Sprintf("%d", year), monthNum).Scan(&ma.Issues)

		stats.MonthlyActivity = append(stats.MonthlyActivity, ma)
	}

	// Top repos by commits - include PR counts
	repoRows, err := db.conn.Query(`
		SELECT r.name, r.description, r.stars, r.forks,
		       (SELECT COUNT(*) FROM commits c WHERE c.repo_name = r.name AND strftime('%Y', c.date) = ?) as commit_count,
		       (SELECT COUNT(*) FROM pull_requests p WHERE p.repo_name = r.name AND strftime('%Y', p.created_at) = ?) as pr_count
		FROM repos r
		ORDER BY commit_count DESC
	`, yearStr, yearStr)
	if err == nil {
		defer repoRows.Close()
		for repoRows.Next() {
			var r models.RepoStats
			var desc sql.NullString
			repoRows.Scan(&r.Name, &desc, &r.Stars, &r.Forks, &r.Commits, &r.PRs)
			r.Description = desc.String
			// Only include repos with activity
			if r.Commits > 0 || r.PRs > 0 {
				stats.TopRepos = append(stats.TopRepos, r)
			}
		}
	}

	// Add top contributors for each repo (top 5 per repo)
	for i := range stats.TopRepos {
		stats.TopRepos[i].TopContributors = db.getRepoTopContributors(stats.TopRepos[i].Name, yearStr, 5)
	}

	// Language breakdown
	langRows, err := db.conn.Query(`
		SELECT language, COUNT(*) as count FROM repos WHERE language != '' GROUP BY language ORDER BY count DESC LIMIT 10
	`)
	if err == nil {
		defer langRows.Close()
		totalLangs := 0
		var langs []struct {
			name  string
			count int
		}
		for langRows.Next() {
			var l struct {
				name  string
				count int
			}
			langRows.Scan(&l.name, &l.count)
			langs = append(langs, l)
			totalLangs += l.count
		}
		for _, l := range langs {
			pct := float64(l.count) / float64(totalLangs) * 100
			stats.LanguageBreakdown = append(stats.LanguageBreakdown, models.LanguageStats{
				Name:       l.name,
				Percentage: pct,
				LinesCount: l.count,
				Color:      getLanguageColor(l.name),
			})
		}
	}

	// Calculate after-hours commit percentage
	// Working hours are 8am-5pm UTC+2 = 6am-3pm UTC (hours 06-15 UTC)
	var afterHoursCount int
	db.conn.QueryRow(`
		SELECT COUNT(*) FROM commits
		WHERE strftime('%Y', date) = ?
		AND (CAST(strftime('%H', date) AS INTEGER) < 6 OR CAST(strftime('%H', date) AS INTEGER) >= 15)
	`, yearStr).Scan(&afterHoursCount)

	afterHoursPercent := 0.0
	if stats.TotalCommits > 0 {
		afterHoursPercent = float64(afterHoursCount) / float64(stats.TotalCommits) * 100
	}

	// Fun facts
	stats.FunFacts = generateFunFacts(stats, afterHoursPercent)

	return stats, nil
}

// SetSyncStatus sets a sync status value
func (db *DB) SetSyncStatus(key, value string) error {
	_, err := db.conn.Exec(`
		INSERT OR REPLACE INTO sync_status (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
	`, key, value)
	return err
}

// GetSyncStatus gets a sync status value
func (db *DB) GetSyncStatus(key string) (string, error) {
	var value string
	err := db.conn.QueryRow(`SELECT value FROM sync_status WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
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

func generateFunFacts(stats *models.YearStats, afterHoursPercent float64) []models.FunFact {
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

	if stats.TotalPRs > 0 {
		prsPerDay := float64(stats.TotalPRs) / 365
		facts = append(facts, models.FunFact{
			Icon:        "🔀",
			Title:       "Daily PRs",
			Description: "Average PRs per day",
			Value:       fmt.Sprintf("%.1f", prsPerDay),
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

	if stats.TotalPRs > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "🔀",
			Title:       "PRs Merged",
			Description: "Pull requests this year",
			Value:       fmt.Sprintf("%d", stats.TotalPRs),
		})
	}

	coffees := stats.TotalCommits / 2
	if coffees > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "☕",
			Title:       "Coffee Consumed",
			Description: "Estimated cups of coffee",
			Value:       formatNumber(coffees),
		})
	}

	// After-hours commits (outside 8am-5pm UTC+2)
	if afterHoursPercent > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "🌙",
			Title:       "Night Owls",
			Description: "Commits outside 8am-5pm",
			Value:       fmt.Sprintf("%.0f%%", afterHoursPercent),
		})
	}

	return facts
}

func formatNumber(n int) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}

// GetAllTimeStats computes stats across all years
func (db *DB) GetAllTimeStats() (*models.YearStats, error) {
	stats := &models.YearStats{Year: 0} // Year 0 indicates all-time

	// Total commits
	err := db.conn.QueryRow(`SELECT COUNT(*) FROM commits`).Scan(&stats.TotalCommits)
	if err != nil {
		return nil, err
	}

	// Total PRs
	db.conn.QueryRow(`SELECT COUNT(*) FROM pull_requests`).Scan(&stats.TotalPRs)

	// Total Issues
	db.conn.QueryRow(`SELECT COUNT(*) FROM issues`).Scan(&stats.TotalIssues)

	// Total Repos with activity
	db.conn.QueryRow(`SELECT COUNT(DISTINCT repo_name) FROM commits`).Scan(&stats.TotalRepos)

	// Top contributors - get all contributors with after-hours stats
	rows, err := db.conn.Query(`
		SELECT author_login, author_avatar, COUNT(*) as commit_count,
		       COALESCE(SUM(additions), 0) as total_adds,
		       SUM(CASE WHEN CAST(strftime('%H', date) AS INTEGER) < 6
		                OR CAST(strftime('%H', date) AS INTEGER) >= 15
		           THEN 1 ELSE 0 END) as after_hours_count
		FROM commits
		WHERE author_login != ''
		GROUP BY author_login
		ORDER BY commit_count DESC
	`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var c models.ContributorStats
			rows.Scan(&c.Username, &c.AvatarURL, &c.Commits, &c.LinesAdded, &c.AfterHoursCommits)
			stats.TopContributors = append(stats.TopContributors, c)
		}
	}
	stats.TotalContributors = len(stats.TopContributors)

	// Add repo breakdown for top contributors (top 20)
	for i := range stats.TopContributors {
		if i >= 20 {
			break
		}
		stats.TopContributors[i].RepoBreakdown = db.getCommitRepoBreakdown(stats.TopContributors[i].Username, "")
	}

	// Top PR authors
	prAuthorRows, err := db.conn.Query(`
		SELECT p.author_login,
		       COALESCE((SELECT c.author_avatar FROM commits c WHERE c.author_login = p.author_login LIMIT 1), '') as avatar,
		       COUNT(*) as pr_count
		FROM pull_requests p
		WHERE p.author_login != ''
		GROUP BY p.author_login
		ORDER BY pr_count DESC
	`)
	if err == nil {
		defer prAuthorRows.Close()
		for prAuthorRows.Next() {
			var c models.ContributorStats
			prAuthorRows.Scan(&c.Username, &c.AvatarURL, &c.PRs)
			stats.TopPRAuthors = append(stats.TopPRAuthors, c)
		}
	}

	// Add repo breakdown for top PR authors (top 20)
	for i := range stats.TopPRAuthors {
		if i >= 20 {
			break
		}
		stats.TopPRAuthors[i].RepoBreakdown = db.getPRRepoBreakdown(stats.TopPRAuthors[i].Username, "")
	}

	// Top reviewers
	reviewerRows, err := db.conn.Query(`
		SELECT reviewer_login, reviewer_avatar, COUNT(*) as review_count
		FROM reviews
		WHERE reviewer_login != ''
		  AND state IN ('APPROVED', 'CHANGES_REQUESTED', 'COMMENTED')
		GROUP BY reviewer_login
		ORDER BY review_count DESC
	`)
	if err == nil {
		defer reviewerRows.Close()
		for reviewerRows.Next() {
			var c models.ContributorStats
			reviewerRows.Scan(&c.Username, &c.AvatarURL, &c.Reviews)
			stats.TopReviewers = append(stats.TopReviewers, c)
		}
	}

	// Add repo breakdown for top reviewers (top 20)
	for i := range stats.TopReviewers {
		if i >= 20 {
			break
		}
		stats.TopReviewers[i].RepoBreakdown = db.getReviewRepoBreakdown(stats.TopReviewers[i].Username, "")
	}

	// Yearly activity instead of monthly
	yearRows, err := db.conn.Query(`
		SELECT strftime('%Y', date) as year, COUNT(*) as commits
		FROM commits
		GROUP BY strftime('%Y', date)
		ORDER BY year
	`)
	if err == nil {
		defer yearRows.Close()
		for yearRows.Next() {
			var year string
			var commits int
			yearRows.Scan(&year, &commits)
			ma := models.MonthlyActivity{Month: year, Commits: commits}

			// Get PRs for this year
			db.conn.QueryRow(`
				SELECT COUNT(*) FROM pull_requests WHERE strftime('%Y', created_at) = ?
			`, year).Scan(&ma.PRs)

			// Get issues for this year
			db.conn.QueryRow(`
				SELECT COUNT(*) FROM issues WHERE strftime('%Y', created_at) = ?
			`, year).Scan(&ma.Issues)

			stats.MonthlyActivity = append(stats.MonthlyActivity, ma)
		}
	}

	// Top repos by all-time commits
	repoRows, err := db.conn.Query(`
		SELECT r.name, r.description, r.stars, r.forks,
		       (SELECT COUNT(*) FROM commits c WHERE c.repo_name = r.name) as commit_count,
		       (SELECT COUNT(*) FROM pull_requests p WHERE p.repo_name = r.name) as pr_count
		FROM repos r
		ORDER BY commit_count DESC
	`)
	if err == nil {
		defer repoRows.Close()
		for repoRows.Next() {
			var r models.RepoStats
			var desc sql.NullString
			repoRows.Scan(&r.Name, &desc, &r.Stars, &r.Forks, &r.Commits, &r.PRs)
			r.Description = desc.String
			if r.Commits > 0 || r.PRs > 0 {
				stats.TopRepos = append(stats.TopRepos, r)
			}
		}
	}

	// Add top contributors for each repo (top 5 per repo)
	for i := range stats.TopRepos {
		stats.TopRepos[i].TopContributors = db.getRepoTopContributors(stats.TopRepos[i].Name, "", 5)
	}

	// Language breakdown
	langRows, err := db.conn.Query(`
		SELECT language, COUNT(*) as count FROM repos WHERE language != '' GROUP BY language ORDER BY count DESC LIMIT 10
	`)
	if err == nil {
		defer langRows.Close()
		totalLangs := 0
		var langs []struct {
			name  string
			count int
		}
		for langRows.Next() {
			var l struct {
				name  string
				count int
			}
			langRows.Scan(&l.name, &l.count)
			langs = append(langs, l)
			totalLangs += l.count
		}
		for _, l := range langs {
			pct := float64(l.count) / float64(totalLangs) * 100
			stats.LanguageBreakdown = append(stats.LanguageBreakdown, models.LanguageStats{
				Name:       l.name,
				Percentage: pct,
				LinesCount: l.count,
				Color:      getLanguageColor(l.name),
			})
		}
	}

	// Calculate after-hours commit percentage
	var afterHoursCount int
	db.conn.QueryRow(`
		SELECT COUNT(*) FROM commits
		WHERE (CAST(strftime('%H', date) AS INTEGER) < 6 OR CAST(strftime('%H', date) AS INTEGER) >= 15)
	`).Scan(&afterHoursCount)

	afterHoursPercent := 0.0
	if stats.TotalCommits > 0 {
		afterHoursPercent = float64(afterHoursCount) / float64(stats.TotalCommits) * 100
	}

	// Get first and last commit dates for calculating days
	var firstCommit, lastCommit string
	db.conn.QueryRow(`SELECT MIN(date), MAX(date) FROM commits`).Scan(&firstCommit, &lastCommit)

	// Fun facts
	stats.FunFacts = generateAllTimeFunFacts(stats, afterHoursPercent, firstCommit, lastCommit)

	return stats, nil
}

// getCommitRepoBreakdown returns the repo breakdown for a contributor's commits
func (db *DB) getCommitRepoBreakdown(username string, yearStr string) []models.RepoBreakdown {
	var breakdown []models.RepoBreakdown
	var query string
	var rows *sql.Rows
	var err error

	if yearStr == "" {
		query = `
			SELECT repo_name, COUNT(*) as count
			FROM commits
			WHERE author_login = ?
			GROUP BY repo_name
			ORDER BY count DESC
			LIMIT 5
		`
		rows, err = db.conn.Query(query, username)
	} else {
		query = `
			SELECT repo_name, COUNT(*) as count
			FROM commits
			WHERE author_login = ? AND strftime('%Y', date) = ?
			GROUP BY repo_name
			ORDER BY count DESC
			LIMIT 5
		`
		rows, err = db.conn.Query(query, username, yearStr)
	}

	if err != nil {
		return breakdown
	}
	defer rows.Close()

	for rows.Next() {
		var rb models.RepoBreakdown
		if err := rows.Scan(&rb.RepoName, &rb.Count); err == nil {
			breakdown = append(breakdown, rb)
		}
	}
	return breakdown
}

// getPRRepoBreakdown returns the repo breakdown for a contributor's PRs
func (db *DB) getPRRepoBreakdown(username string, yearStr string) []models.RepoBreakdown {
	var breakdown []models.RepoBreakdown
	var query string
	var rows *sql.Rows
	var err error

	if yearStr == "" {
		query = `
			SELECT repo_name, COUNT(*) as count
			FROM pull_requests
			WHERE author_login = ?
			GROUP BY repo_name
			ORDER BY count DESC
			LIMIT 5
		`
		rows, err = db.conn.Query(query, username)
	} else {
		query = `
			SELECT repo_name, COUNT(*) as count
			FROM pull_requests
			WHERE author_login = ? AND strftime('%Y', created_at) = ?
			GROUP BY repo_name
			ORDER BY count DESC
			LIMIT 5
		`
		rows, err = db.conn.Query(query, username, yearStr)
	}

	if err != nil {
		return breakdown
	}
	defer rows.Close()

	for rows.Next() {
		var rb models.RepoBreakdown
		if err := rows.Scan(&rb.RepoName, &rb.Count); err == nil {
			breakdown = append(breakdown, rb)
		}
	}
	return breakdown
}

// getReviewRepoBreakdown returns the repo breakdown for a contributor's reviews
func (db *DB) getReviewRepoBreakdown(username string, yearStr string) []models.RepoBreakdown {
	var breakdown []models.RepoBreakdown
	var query string
	var rows *sql.Rows
	var err error

	if yearStr == "" {
		query = `
			SELECT repo_name, COUNT(*) as count
			FROM reviews
			WHERE reviewer_login = ? AND state IN ('APPROVED', 'CHANGES_REQUESTED', 'COMMENTED')
			GROUP BY repo_name
			ORDER BY count DESC
			LIMIT 5
		`
		rows, err = db.conn.Query(query, username)
	} else {
		query = `
			SELECT repo_name, COUNT(*) as count
			FROM reviews
			WHERE reviewer_login = ? AND strftime('%Y', submitted_at) = ?
			  AND state IN ('APPROVED', 'CHANGES_REQUESTED', 'COMMENTED')
			GROUP BY repo_name
			ORDER BY count DESC
			LIMIT 5
		`
		rows, err = db.conn.Query(query, username, yearStr)
	}

	if err != nil {
		return breakdown
	}
	defer rows.Close()

	for rows.Next() {
		var rb models.RepoBreakdown
		if err := rows.Scan(&rb.RepoName, &rb.Count); err == nil {
			breakdown = append(breakdown, rb)
		}
	}
	return breakdown
}

// getRepoTopContributors returns the top contributors for a repository
func (db *DB) getRepoTopContributors(repoName string, yearStr string, limit int) []models.RepoContributor {
	var contributors []models.RepoContributor
	var query string
	var rows *sql.Rows
	var err error

	if yearStr == "" {
		query = `
			SELECT author_login, author_avatar, COUNT(*) as commit_count
			FROM commits
			WHERE repo_name = ? AND author_login != ''
			GROUP BY author_login
			ORDER BY commit_count DESC
			LIMIT ?
		`
		rows, err = db.conn.Query(query, repoName, limit)
	} else {
		query = `
			SELECT author_login, author_avatar, COUNT(*) as commit_count
			FROM commits
			WHERE repo_name = ? AND strftime('%Y', date) = ? AND author_login != ''
			GROUP BY author_login
			ORDER BY commit_count DESC
			LIMIT ?
		`
		rows, err = db.conn.Query(query, repoName, yearStr, limit)
	}

	if err != nil {
		return contributors
	}
	defer rows.Close()

	for rows.Next() {
		var c models.RepoContributor
		if err := rows.Scan(&c.Username, &c.AvatarURL, &c.Commits); err == nil {
			contributors = append(contributors, c)
		}
	}
	return contributors
}

func generateAllTimeFunFacts(stats *models.YearStats, afterHoursPercent float64, firstCommit, lastCommit string) []models.FunFact {
	facts := []models.FunFact{}

	// Calculate total days
	totalDays := 1
	if firstCommit != "" && lastCommit != "" {
		first, err1 := time.Parse(time.RFC3339, firstCommit)
		last, err2 := time.Parse(time.RFC3339, lastCommit)
		if err1 == nil && err2 == nil {
			totalDays = int(last.Sub(first).Hours()/24) + 1
		}
	}

	if stats.TotalCommits > 0 && totalDays > 0 {
		avgPerDay := float64(stats.TotalCommits) / float64(totalDays)
		facts = append(facts, models.FunFact{
			Icon:        "🔥",
			Title:       "Daily Commits",
			Description: "Average commits per day",
			Value:       fmt.Sprintf("%.1f", avgPerDay),
		})
	}

	if stats.TotalPRs > 0 && totalDays > 0 {
		prsPerDay := float64(stats.TotalPRs) / float64(totalDays)
		facts = append(facts, models.FunFact{
			Icon:        "🔀",
			Title:       "Daily PRs",
			Description: "Average PRs per day",
			Value:       fmt.Sprintf("%.1f", prsPerDay),
		})
	}

	if len(stats.TopContributors) > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "👑",
			Title:       "Top Contributor",
			Description: "Most commits all-time",
			Value:       stats.TopContributors[0].Username,
		})
	}

	// Busiest year
	busiestYear := ""
	maxActivity := 0
	for _, m := range stats.MonthlyActivity {
		if m.Commits > maxActivity {
			maxActivity = m.Commits
			busiestYear = m.Month
		}
	}
	if busiestYear != "" {
		facts = append(facts, models.FunFact{
			Icon:        "📈",
			Title:       "Busiest Year",
			Description: "Most active year",
			Value:       busiestYear,
		})
	}

	// Total years of activity
	if len(stats.MonthlyActivity) > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "📅",
			Title:       "Years Active",
			Description: "Total years of contributions",
			Value:       fmt.Sprintf("%d", len(stats.MonthlyActivity)),
		})
	}

	coffees := stats.TotalCommits / 2
	if coffees > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "☕",
			Title:       "Coffee Consumed",
			Description: "Estimated cups of coffee",
			Value:       formatNumber(coffees),
		})
	}

	if afterHoursPercent > 0 {
		facts = append(facts, models.FunFact{
			Icon:        "🌙",
			Title:       "Night Owls",
			Description: "Commits outside 8am-5pm",
			Value:       fmt.Sprintf("%.0f%%", afterHoursPercent),
		})
	}

	return facts
}
