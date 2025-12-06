<script lang="ts">
  import { fly, slide } from 'svelte/transition';

  type RepoBreakdown = {
    repoName: string;
    count: number;
  };

  export let contributors: Array<{
    username: string;
    avatarUrl: string;
    commits: number;
    prs?: number;
    reviews?: number;
    afterHoursCommits?: number;
    repoBreakdown?: RepoBreakdown[];
  }> = [];

  export let metric: 'commits' | 'prs' | 'reviews' = 'commits';
  export let metricLabel: string = 'commits';

  let expanded = false;
  let activeTooltip: string | null = null;
  $: displayedContributors = expanded ? contributors : contributors.slice(0, 10);

  function showTooltip(username: string) {
    activeTooltip = username;
  }

  function hideTooltip() {
    activeTooltip = null;
  }

  function getValue(contributor: typeof contributors[0]): number {
    if (metric === 'prs') return contributor.prs || 0;
    if (metric === 'reviews') return contributor.reviews || 0;
    return contributor.commits || 0;
  }

  function getMaxValue(): number {
    if (contributors.length === 0) return 1;
    return getValue(contributors[0]) || 1;
  }

  function getIcon(): string {
    if (metric === 'prs') return '🔀';
    if (metric === 'reviews') return '✅';
    return '📝';
  }

  function getNightOwlPercent(contributor: typeof contributors[0]): number {
    if (!contributor.commits || contributor.commits === 0) return 0;
    return Math.round((contributor.afterHoursCommits || 0) / contributor.commits * 100);
  }

  function getMedal(index: number): string {
    if (index === 0) return '🥇';
    if (index === 1) return '🥈';
    if (index === 2) return '🥉';
    return `#${index + 1}`;
  }

  function formatNumber(n: number): string {
    if (n >= 1000) return (n / 1000).toFixed(1) + 'K';
    return n.toString();
  }
</script>

<div class="contributors-container">
  <div class="contributors-list" class:expanded>
    {#each displayedContributors as contributor, i (contributor.username)}
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div
        class="contributor"
        class:top-three={i < 3}
        class:tooltip-active={activeTooltip === contributor.username}
        in:fly={{ x: -20, duration: 400, delay: Math.min(i, 10) * 50 }}
        on:mouseenter={() => showTooltip(contributor.username)}
        on:mouseleave={hideTooltip}
        role="listitem"
      >
        <div class="rank">
          <span class="medal">{getMedal(i)}</span>
        </div>
        <div class="avatar-wrapper">
          {#if contributor.avatarUrl}
            <img src={contributor.avatarUrl} alt={contributor.username} class="avatar" />
          {:else}
            <div class="avatar-placeholder">
              {contributor.username.charAt(0).toUpperCase()}
            </div>
          {/if}
        </div>
        <div class="info">
          <div class="username">{contributor.username}</div>
          <div class="stats">
            <span class="stat">
              <span class="stat-icon">{getIcon()}</span>
              {formatNumber(getValue(contributor))} {metricLabel}
            </span>
            {#if metric === 'commits' && contributor.afterHoursCommits !== undefined}
              <span class="stat night-owl" title="Commits outside 8am-5pm">
                <span class="stat-icon">🌙</span>
                {getNightOwlPercent(contributor)}%
              </span>
            {/if}
          </div>
        </div>
        <div class="commits-bar">
          <div
            class="bar-fill"
            style="width: {(getValue(contributor) / getMaxValue()) * 100}%"
          ></div>
        </div>

        {#if activeTooltip === contributor.username && contributor.repoBreakdown && contributor.repoBreakdown.length > 0}
          <div class="tooltip" in:fly={{ y: -10, duration: 200 }}>
            <div class="tooltip-header">Repository Breakdown</div>
            <div class="tooltip-list">
              {#each contributor.repoBreakdown as repo}
                <div class="tooltip-item">
                  <span class="tooltip-repo">{repo.repoName}</span>
                  <span class="tooltip-count">{formatNumber(repo.count)}</span>
                </div>
              {/each}
            </div>
          </div>
        {/if}
      </div>
    {/each}

    {#if contributors.length === 0}
      <div class="empty">
        <p>No contributor data available</p>
      </div>
    {/if}
  </div>

  {#if contributors.length > 10}
    <button class="expand-btn" on:click={() => expanded = !expanded}>
      {#if expanded}
        Show Top 10 Only
      {:else}
        Show All {contributors.length} Contributors
      {/if}
    </button>
  {/if}
</div>

<style>
  .contributors-container {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .contributors-list {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    max-height: 600px;
    overflow-y: auto;
    scrollbar-width: thin;
    scrollbar-color: rgba(88, 166, 255, 0.3) transparent;
  }

  .contributors-list.expanded {
    max-height: none;
  }

  .contributor {
    display: grid;
    grid-template-columns: 50px 50px 1fr 100px;
    align-items: center;
    gap: 1rem;
    padding: 0.75rem 1rem;
    background: rgba(13, 17, 23, 0.5);
    border: 1px solid rgba(48, 54, 61, 0.4);
    border-radius: 12px;
    transition: all 0.2s ease;
    position: relative;
    cursor: pointer;
  }

  .contributor:hover {
    background: rgba(48, 54, 61, 0.3);
    border-color: rgba(88, 166, 255, 0.3);
    transform: translateX(4px);
  }

  .contributor.tooltip-active {
    z-index: 50;
  }

  .contributor.top-three {
    background: linear-gradient(145deg, rgba(22, 27, 34, 0.8), rgba(13, 17, 23, 0.9));
    border-color: rgba(88, 166, 255, 0.2);
  }

  .rank {
    text-align: center;
  }

  .medal {
    font-size: 1.5rem;
  }

  .avatar-wrapper {
    width: 44px;
    height: 44px;
  }

  .avatar {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    border: 2px solid rgba(88, 166, 255, 0.2);
  }

  .avatar-placeholder {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    background: linear-gradient(135deg, #58a6ff, #a371f7);
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 700;
    font-size: 1.2rem;
  }

  .info {
    min-width: 0;
  }

  .username {
    font-weight: 600;
    color: #e6edf3;
    margin-bottom: 0.25rem;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .stats {
    display: flex;
    gap: 0.75rem;
    font-size: 0.8rem;
    color: #8b949e;
  }

  .stat {
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }

  .stat-icon {
    font-size: 0.9rem;
  }

  .night-owl {
    color: #f0b429;
  }

  .commits-bar {
    height: 6px;
    background: rgba(48, 54, 61, 0.5);
    border-radius: 3px;
    overflow: hidden;
  }

  .bar-fill {
    height: 100%;
    background: linear-gradient(90deg, #58a6ff, #a371f7);
    border-radius: 3px;
    transition: width 1s ease-out;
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

  .tooltip {
    position: absolute;
    top: 100%;
    left: 50%;
    transform: translateX(-50%);
    margin-top: 8px;
    background: rgba(22, 27, 34, 0.98);
    border: 1px solid rgba(88, 166, 255, 0.3);
    border-radius: 10px;
    padding: 0.75rem;
    min-width: 200px;
    z-index: 100;
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
  }

  .tooltip-header {
    font-size: 0.75rem;
    font-weight: 600;
    color: #8b949e;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    margin-bottom: 0.5rem;
    padding-bottom: 0.5rem;
    border-bottom: 1px solid rgba(48, 54, 61, 0.5);
  }

  .tooltip-list {
    display: flex;
    flex-direction: column;
    gap: 0.4rem;
  }

  .tooltip-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 1rem;
  }

  .tooltip-repo {
    font-size: 0.85rem;
    color: #58a6ff;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 150px;
  }

  .tooltip-count {
    font-size: 0.85rem;
    font-weight: 600;
    color: #e6edf3;
  }

  @media (max-width: 600px) {
    .contributor {
      grid-template-columns: 40px 40px 1fr;
    }

    .commits-bar {
      display: none;
    }

    .tooltip {
      left: 0;
      transform: none;
      min-width: 180px;
    }
  }
</style>
