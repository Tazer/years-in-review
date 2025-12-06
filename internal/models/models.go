package models

type YearStats struct {
	Year              int                `json:"year"`
	TotalCommits      int                `json:"totalCommits"`
	TotalPRs          int                `json:"totalPRs"`
	TotalIssues       int                `json:"totalIssues"`
	TotalRepos        int                `json:"totalRepos"`
	TotalContributors int                `json:"totalContributors"`
	LinesAdded        int                `json:"linesAdded"`
	LinesDeleted      int                `json:"linesDeleted"`
	TopContributors   []ContributorStats `json:"topContributors"`
	TopPRAuthors      []ContributorStats `json:"topPRAuthors"`
	TopReviewers      []ContributorStats `json:"topReviewers"`
	TopRepos          []RepoStats        `json:"topRepos"`
	MonthlyActivity   []MonthlyActivity  `json:"monthlyActivity"`
	LanguageBreakdown []LanguageStats    `json:"languageBreakdown"`
	FunFacts          []FunFact          `json:"funFacts"`
}

type ContributorStats struct {
	Username          string          `json:"username"`
	AvatarURL         string          `json:"avatarUrl"`
	Commits           int             `json:"commits"`
	PRs               int             `json:"prs"`
	Reviews           int             `json:"reviews"`
	LinesAdded        int             `json:"linesAdded"`
	AfterHoursCommits int             `json:"afterHoursCommits"`
	RepoBreakdown     []RepoBreakdown `json:"repoBreakdown,omitempty"`
}

type RepoBreakdown struct {
	RepoName string `json:"repoName"`
	Count    int    `json:"count"`
}

type RepoStats struct {
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	Stars           int               `json:"stars"`
	Forks           int               `json:"forks"`
	Commits         int               `json:"commits"`
	PRs             int               `json:"prs"`
	Languages       []string          `json:"languages"`
	TopContributors []RepoContributor `json:"topContributors,omitempty"`
}

type RepoContributor struct {
	Username  string `json:"username"`
	AvatarURL string `json:"avatarUrl"`
	Commits   int    `json:"commits"`
}

type MonthlyActivity struct {
	Month   string `json:"month"`
	Commits int    `json:"commits"`
	PRs     int    `json:"prs"`
	Issues  int    `json:"issues"`
}

type LanguageStats struct {
	Name       string  `json:"name"`
	Percentage float64 `json:"percentage"`
	LinesCount int     `json:"linesCount"`
	Color      string  `json:"color"`
}

type FunFact struct {
	Icon        string `json:"icon"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Value       string `json:"value"`
}

type YearSummary struct {
	Year    int `json:"year"`
	Commits int `json:"commits"`
	PRs     int `json:"prs"`
}

type OrgOverview struct {
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	AvatarURL    string        `json:"avatarUrl"`
	CreatedAt    string        `json:"createdAt"`
	TotalRepos   int           `json:"totalRepos"`
	TotalMembers int           `json:"totalMembers"`
	Years        []YearSummary `json:"years"`
	AllTimeStats AllTimeStats  `json:"allTimeStats"`
}

type AllTimeStats struct {
	TotalCommits      int `json:"totalCommits"`
	TotalPRs          int `json:"totalPRs"`
	TotalIssues       int `json:"totalIssues"`
	TotalContributors int `json:"totalContributors"`
}
