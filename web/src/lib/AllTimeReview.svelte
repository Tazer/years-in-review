<script lang="ts">
  import { onMount } from 'svelte';
  import { fly, fade, scale } from 'svelte/transition';
  import StatCard from './components/StatCard.svelte';
  import TopContributors from './components/TopContributors.svelte';
  import FunFacts from './components/FunFacts.svelte';
  import LanguageBreakdown from './components/LanguageBreakdown.svelte';
  import RepoStats from './components/RepoStats.svelte';

  export let orgName: string;
  export let onBack: () => void;

  let stats: any = null;
  let loading = true;
  let error: string | null = null;
  let visible = false;

  onMount(async () => {
    try {
      const res = await fetch('/api/total');
      if (!res.ok) throw new Error('Failed to load all-time data');
      stats = await res.json();
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
      setTimeout(() => visible = true, 100);
    }
  });

  function formatNumber(n: number): string {
    if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M';
    if (n >= 1000) return (n / 1000).toFixed(1) + 'K';
    return n.toString();
  }
</script>

<div class="year-review">
  <header in:fly={{ y: -20, duration: 500 }}>
    <button class="back-btn" on:click={onBack}>
      <span class="arrow">←</span>
      Back
    </button>
    <div class="header-content">
      <span class="year-badge all-time">ALL TIME</span>
      <h1>{orgName} Complete History</h1>
    </div>
  </header>

  {#if loading}
    <div class="loading">
      <div class="loader"></div>
      <p>Crunching all the numbers...</p>
    </div>
  {:else if error}
    <div class="error">
      <p>Failed to load data: {error}</p>
      <button on:click={onBack}>Go Back</button>
    </div>
  {:else if visible && stats}
    <main>
      <!-- Hero Stats -->
      <section class="hero-stats" in:fly={{ y: 30, duration: 600, delay: 100 }}>
        <div class="stats-grid">
          <StatCard
            icon="📝"
            value={formatNumber(stats.totalCommits)}
            label="Total Commits"
            color="#58a6ff"
            delay={200}
          />
          <StatCard
            icon="🔀"
            value={formatNumber(stats.totalPRs)}
            label="Pull Requests"
            color="#a371f7"
            delay={300}
          />
          <StatCard
            icon="👥"
            value={formatNumber(stats.totalContributors)}
            label="Contributors"
            color="#7ee787"
            delay={500}
          />
        </div>
      </section>

      <!-- Yearly Activity Chart -->
      {#if stats.monthlyActivity && stats.monthlyActivity.length > 0}
        <section class="chart-section" in:fly={{ y: 30, duration: 600, delay: 300 }}>
          <h2>Activity by Year</h2>
          <div class="yearly-chart">
            {#each stats.monthlyActivity as yearData}
              <div class="year-bar-container">
                <div class="year-label">{yearData.month}</div>
                <div class="bar-wrapper">
                  <div
                    class="year-bar commits"
                    style="width: {Math.max(5, (yearData.commits / Math.max(...stats.monthlyActivity.map((y: any) => y.commits))) * 100)}%"
                  >
                    <span class="bar-value">{formatNumber(yearData.commits)}</span>
                  </div>
                </div>
                <div class="year-stats-mini">
                  <span title="PRs">🔀 {formatNumber(yearData.prs)}</span>
                  <span title="Issues">🐛 {formatNumber(yearData.issues)}</span>
                </div>
              </div>
            {/each}
          </div>
        </section>
      {/if}

      <!-- Two Column Layout -->
      <div class="two-columns">
        <!-- Top Contributors -->
        <section class="contributors-section" in:fly={{ x: -30, duration: 600, delay: 400 }}>
          <h2>All-Time Top Contributors (Commits)</h2>
          <TopContributors contributors={stats.topContributors} />
        </section>

        <!-- Fun Facts -->
        <section class="facts-section" in:fly={{ x: 30, duration: 600, delay: 400 }}>
          <h2>Fun Facts</h2>
          <FunFacts facts={stats.funFacts} />
        </section>
      </div>

      <!-- PR Authors and Reviewers -->
      <div class="two-columns">
        {#if stats.topPRAuthors && stats.topPRAuthors.length > 0}
          <section class="contributors-section" in:fly={{ x: -30, duration: 600, delay: 450 }}>
            <h2>🔀 All-Time Top PR Authors</h2>
            <TopContributors contributors={stats.topPRAuthors} metric="prs" metricLabel="PRs" />
          </section>
        {/if}

        {#if stats.topReviewers && stats.topReviewers.length > 0}
          <section class="contributors-section" in:fly={{ x: 30, duration: 600, delay: 450 }}>
            <h2>✅ All-Time Top Reviewers</h2>
            <TopContributors contributors={stats.topReviewers} metric="reviews" metricLabel="Reviews" />
          </section>
        {/if}
      </div>

      <!-- Repository Activity -->
      {#if stats.topRepos && stats.topRepos.length > 0}
        <section class="repos-section" in:fly={{ y: 30, duration: 600, delay: 500 }}>
          <h2>All-Time Repository Activity</h2>
          <RepoStats repos={stats.topRepos} />
        </section>
      {/if}

      <!-- Language Breakdown -->
      {#if stats.languageBreakdown && stats.languageBreakdown.length > 0}
        <section class="languages-section" in:fly={{ y: 30, duration: 600, delay: 600 }}>
          <h2>Languages Used</h2>
          <LanguageBreakdown languages={stats.languageBreakdown} />
        </section>
      {/if}

      <!-- All-Time Summary -->
      <section class="summary" in:fly={{ y: 30, duration: 600, delay: 600 }}>
        <div class="summary-card all-time-summary">
          <div class="summary-emoji">🏆</div>
          <h3>The Complete Journey!</h3>
          <p>
            Over the years, your team has made <strong>{formatNumber(stats.totalCommits)}</strong> commits,
            merged <strong>{formatNumber(stats.totalPRs)}</strong> pull requests, and resolved
            <strong>{formatNumber(stats.totalIssues)}</strong> issues across
            <strong>{stats.totalRepos}</strong> repositories with <strong>{stats.totalContributors}</strong> contributors.
          </p>
          <p class="cheers">What an incredible journey! Keep building amazing things! 🚀</p>
        </div>
      </section>
    </main>
  {/if}
</div>

<style>
  .year-review {
    min-height: 100vh;
    padding-bottom: 4rem;
  }

  header {
    padding: 1.5rem 2rem;
    display: flex;
    align-items: center;
    gap: 2rem;
    position: sticky;
    top: 0;
    background: rgba(13, 17, 23, 0.9);
    backdrop-filter: blur(10px);
    border-bottom: 1px solid rgba(48, 54, 61, 0.5);
    z-index: 100;
  }

  .back-btn {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    background: rgba(48, 54, 61, 0.5);
    border: 1px solid rgba(48, 54, 61, 0.8);
    border-radius: 8px;
    color: #8b949e;
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 0.9rem;
  }

  .back-btn:hover {
    background: rgba(48, 54, 61, 0.8);
    color: #e6edf3;
    border-color: rgba(88, 166, 255, 0.3);
  }

  .arrow {
    font-size: 1.2rem;
  }

  .header-content {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .year-badge {
    background: linear-gradient(135deg, #58a6ff, #a371f7);
    padding: 0.4rem 1rem;
    border-radius: 20px;
    font-weight: 700;
    font-size: 1.1rem;
  }

  .year-badge.all-time {
    background: linear-gradient(135deg, #f778ba, #ff7b72, #ffa657);
    animation: gradient-shift 3s ease infinite;
    background-size: 200% 200%;
  }

  @keyframes gradient-shift {
    0% { background-position: 0% 50%; }
    50% { background-position: 100% 50%; }
    100% { background-position: 0% 50%; }
  }

  header h1 {
    font-size: 1.5rem;
    font-weight: 600;
  }

  .loading, .error {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 50vh;
    gap: 1rem;
  }

  .loader {
    width: 50px;
    height: 50px;
    border: 3px solid rgba(88, 166, 255, 0.1);
    border-top-color: #58a6ff;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  main {
    max-width: 1400px;
    margin: 0 auto;
    padding: 2rem;
  }

  .hero-stats {
    margin-bottom: 3rem;
  }

  .stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 1.5rem;
  }

  section h2 {
    font-size: 1.3rem;
    font-weight: 600;
    margin-bottom: 1.5rem;
    color: #8b949e;
  }

  .chart-section {
    background: rgba(22, 27, 34, 0.6);
    border: 1px solid rgba(48, 54, 61, 0.5);
    border-radius: 16px;
    padding: 2rem;
    margin-bottom: 3rem;
  }

  .yearly-chart {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .year-bar-container {
    display: grid;
    grid-template-columns: 60px 1fr 120px;
    align-items: center;
    gap: 1rem;
  }

  .year-label {
    font-weight: 600;
    color: #e6edf3;
    text-align: right;
  }

  .bar-wrapper {
    height: 32px;
    background: rgba(48, 54, 61, 0.3);
    border-radius: 8px;
    overflow: hidden;
  }

  .year-bar {
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    padding-right: 0.75rem;
    border-radius: 8px;
    transition: width 0.5s ease;
  }

  .year-bar.commits {
    background: linear-gradient(90deg, #58a6ff, #a371f7);
  }

  .bar-value {
    font-size: 0.85rem;
    font-weight: 600;
    color: #fff;
    text-shadow: 0 1px 2px rgba(0, 0, 0, 0.3);
  }

  .year-stats-mini {
    display: flex;
    gap: 0.75rem;
    font-size: 0.85rem;
    color: #8b949e;
  }

  .two-columns {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
    gap: 2rem;
    margin-bottom: 3rem;
  }

  .contributors-section, .facts-section {
    background: rgba(22, 27, 34, 0.6);
    border: 1px solid rgba(48, 54, 61, 0.5);
    border-radius: 16px;
    padding: 2rem;
  }

  .repos-section, .languages-section {
    background: rgba(22, 27, 34, 0.6);
    border: 1px solid rgba(48, 54, 61, 0.5);
    border-radius: 16px;
    padding: 2rem;
    margin-bottom: 3rem;
  }

  .summary {
    text-align: center;
  }

  .summary-card {
    background: linear-gradient(145deg, rgba(22, 27, 34, 0.8), rgba(13, 17, 23, 0.9));
    border: 1px solid rgba(88, 166, 255, 0.2);
    border-radius: 20px;
    padding: 3rem;
    max-width: 700px;
    margin: 0 auto;
  }

  .summary-card.all-time-summary {
    border: 1px solid rgba(247, 120, 186, 0.3);
    background: linear-gradient(145deg, rgba(30, 22, 34, 0.8), rgba(17, 13, 23, 0.9));
  }

  .summary-emoji {
    font-size: 4rem;
    margin-bottom: 1rem;
  }

  .summary-card h3 {
    font-size: 2rem;
    margin-bottom: 1rem;
    background: linear-gradient(135deg, #f778ba, #ff7b72, #ffa657);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .summary-card p {
    font-size: 1.1rem;
    line-height: 1.8;
    color: #8b949e;
  }

  .summary-card strong {
    color: #e6edf3;
  }

  .cheers {
    margin-top: 1.5rem;
    font-size: 1.2rem !important;
    color: #e6edf3 !important;
  }

  @media (max-width: 768px) {
    header {
      flex-direction: column;
      align-items: flex-start;
      gap: 1rem;
    }

    main {
      padding: 1rem;
    }

    .two-columns {
      grid-template-columns: 1fr;
    }

    .year-bar-container {
      grid-template-columns: 50px 1fr;
    }

    .year-stats-mini {
      display: none;
    }
  }
</style>
