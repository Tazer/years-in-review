<script lang="ts">
  import { onMount } from 'svelte';
  import { fly, fade, scale } from 'svelte/transition';
  import StatCard from './components/StatCard.svelte';
  import TopContributors from './components/TopContributors.svelte';
  import MonthlyChart from './components/MonthlyChart.svelte';
  import FunFacts from './components/FunFacts.svelte';
  import LanguageBreakdown from './components/LanguageBreakdown.svelte';
  import RepoStats from './components/RepoStats.svelte';

  export let year: number;
  export let orgName: string;
  export let onBack: () => void;

  let stats: any = null;
  let loading = true;
  let error: string | null = null;
  let visible = false;

  onMount(async () => {
    try {
      const res = await fetch(`/api/year/${year}`);
      if (!res.ok) throw new Error('Failed to load year data');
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
      <span class="year-badge">{year}</span>
      <h1>{orgName} Year in Review</h1>
    </div>
  </header>

  {#if loading}
    <div class="loading">
      <div class="loader"></div>
      <p>Crunching the numbers for {year}...</p>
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
            label="Commits"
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

      <!-- Monthly Activity Chart -->
      <section class="chart-section" in:fly={{ y: 30, duration: 600, delay: 300 }}>
        <h2>Monthly Activity</h2>
        <MonthlyChart data={stats.monthlyActivity} />
      </section>

      <!-- Two Column Layout -->
      <div class="two-columns">
        <!-- Top Contributors -->
        <section class="contributors-section" in:fly={{ x: -30, duration: 600, delay: 400 }}>
          <h2>Top Contributors (Commits)</h2>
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
            <h2>🔀 Top PR Authors</h2>
            <TopContributors contributors={stats.topPRAuthors} metric="prs" metricLabel="PRs" />
          </section>
        {/if}

        {#if stats.topReviewers && stats.topReviewers.length > 0}
          <section class="contributors-section" in:fly={{ x: 30, duration: 600, delay: 450 }}>
            <h2>✅ Top Reviewers</h2>
            <TopContributors contributors={stats.topReviewers} metric="reviews" metricLabel="Reviews" />
          </section>
        {/if}
      </div>

      <!-- Repository Activity -->
      {#if stats.topRepos && stats.topRepos.length > 0}
        <section class="repos-section" in:fly={{ y: 30, duration: 600, delay: 500 }}>
          <h2>Repository Activity</h2>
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

      <!-- Year Summary -->
      <section class="summary" in:fly={{ y: 30, duration: 600, delay: 600 }}>
        <div class="summary-card">
          <div class="summary-emoji">🎉</div>
          <h3>What a Year!</h3>
          <p>
            In {year}, your team made <strong>{formatNumber(stats.totalCommits)}</strong> commits,
            merged <strong>{formatNumber(stats.totalPRs)}</strong> pull requests, and resolved
            <strong>{formatNumber(stats.totalIssues)}</strong> issues across
            <strong>{stats.totalRepos}</strong> repositories.
          </p>
          <p class="cheers">Here's to even more amazing work ahead! 🚀</p>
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

  .summary-emoji {
    font-size: 4rem;
    margin-bottom: 1rem;
  }

  .summary-card h3 {
    font-size: 2rem;
    margin-bottom: 1rem;
    background: linear-gradient(135deg, #58a6ff, #a371f7);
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
  }
</style>
