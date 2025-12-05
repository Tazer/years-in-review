<script lang="ts">
  import { fly } from 'svelte/transition';

  export let repos: Array<{
    name: string;
    description: string;
    stars: number;
    forks: number;
    commits: number;
    prs: number;
  }> = [];

  let expanded = false;
  $: displayedRepos = expanded ? repos : repos.slice(0, 10);

  function formatNumber(n: number): string {
    if (n >= 1000) return (n / 1000).toFixed(1) + 'K';
    return n.toString();
  }
</script>

<div class="repos-container">
  <div class="repos-list">
    {#each displayedRepos as repo, i (repo.name)}
      <div
        class="repo"
        in:fly={{ y: 20, duration: 400, delay: Math.min(i, 10) * 50 }}
      >
        <div class="repo-rank">#{i + 1}</div>
        <div class="repo-info">
          <div class="repo-name">{repo.name}</div>
          {#if repo.description}
            <div class="repo-desc">{repo.description}</div>
          {/if}
        </div>
        <div class="repo-stats">
          <div class="stat commits">
            <span class="stat-value">{formatNumber(repo.commits)}</span>
            <span class="stat-label">commits</span>
          </div>
          <div class="stat prs">
            <span class="stat-value">{formatNumber(repo.prs)}</span>
            <span class="stat-label">PRs</span>
          </div>
        </div>
        <div class="activity-bar">
          <div
            class="commits-fill"
            style="width: {(repo.commits / (repos[0]?.commits || 1)) * 100}%"
          ></div>
        </div>
      </div>
    {/each}

    {#if repos.length === 0}
      <div class="empty">
        <p>No repository activity data available</p>
      </div>
    {/if}
  </div>

  {#if repos.length > 10}
    <button class="expand-btn" on:click={() => expanded = !expanded}>
      {#if expanded}
        Show Top 10 Only
      {:else}
        Show All {repos.length} Repositories
      {/if}
    </button>
  {/if}
</div>

<style>
  .repos-container {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .repos-list {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    max-height: 600px;
    overflow-y: auto;
  }

  .repo {
    display: grid;
    grid-template-columns: 50px 1fr auto 120px;
    align-items: center;
    gap: 1rem;
    padding: 1rem;
    background: rgba(13, 17, 23, 0.5);
    border: 1px solid rgba(48, 54, 61, 0.4);
    border-radius: 12px;
    transition: all 0.2s ease;
  }

  .repo:hover {
    background: rgba(48, 54, 61, 0.3);
    border-color: rgba(88, 166, 255, 0.3);
  }

  .repo-rank {
    font-size: 1rem;
    font-weight: 600;
    color: #8b949e;
    text-align: center;
  }

  .repo-info {
    min-width: 0;
  }

  .repo-name {
    font-weight: 600;
    color: #58a6ff;
    margin-bottom: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .repo-desc {
    font-size: 0.8rem;
    color: #8b949e;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .repo-stats {
    display: flex;
    gap: 1.5rem;
  }

  .stat {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.2rem;
  }

  .stat-value {
    font-size: 1.1rem;
    font-weight: 700;
  }

  .stat.commits .stat-value {
    color: #58a6ff;
  }

  .stat.prs .stat-value {
    color: #a371f7;
  }

  .stat-label {
    font-size: 0.7rem;
    color: #8b949e;
    text-transform: uppercase;
  }

  .activity-bar {
    height: 6px;
    background: rgba(48, 54, 61, 0.5);
    border-radius: 3px;
    overflow: hidden;
  }

  .commits-fill {
    height: 100%;
    background: linear-gradient(90deg, #58a6ff, #a371f7);
    border-radius: 3px;
    transition: width 1s ease-out;
    min-width: 2px;
  }

  .empty {
    text-align: center;
    padding: 2rem;
    color: #8b949e;
  }

  .expand-btn {
    padding: 0.75rem 1.5rem;
    background: rgba(88, 166, 255, 0.1);
    border: 1px solid rgba(88, 166, 255, 0.3);
    border-radius: 8px;
    color: #58a6ff;
    font-size: 0.9rem;
    cursor: pointer;
    transition: all 0.2s ease;
    align-self: center;
  }

  .expand-btn:hover {
    background: rgba(88, 166, 255, 0.2);
    border-color: rgba(88, 166, 255, 0.5);
  }

  @media (max-width: 768px) {
    .repo {
      grid-template-columns: 40px 1fr auto;
    }

    .activity-bar {
      display: none;
    }

    .repo-stats {
      gap: 1rem;
    }
  }
</style>
