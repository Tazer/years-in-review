<script lang="ts">
  import { onMount } from 'svelte';

  export let data: Array<{
    month: string;
    commits: number;
    prs: number;
    issues: number;
  }> = [];

  let visible = false;

  onMount(() => {
    setTimeout(() => visible = true, 200);
  });

  $: maxCommits = Math.max(...data.map(d => d.commits), 1);
</script>

<div class="chart-container">
  <div class="chart">
    {#each data as month, i}
      <div class="bar-group">
        <div class="bar-container">
          <div
            class="bar"
            style="height: {visible ? (month.commits / maxCommits) * 100 : 0}%;
                   transition-delay: {i * 50}ms"
          >
            <span class="tooltip">
              <strong>{month.month}</strong><br />
              {month.commits} commits
            </span>
          </div>
        </div>
        <span class="month-label">{month.month}</span>
      </div>
    {/each}
  </div>

  <div class="legend">
    <div class="legend-item">
      <span class="legend-color commits"></span>
      Commits
    </div>
  </div>
</div>

<style>
  .chart-container {
    width: 100%;
  }

  .chart {
    display: flex;
    align-items: flex-end;
    gap: 0.5rem;
    height: 200px;
    padding: 1rem 0;
  }

  .bar-group {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    height: 100%;
  }

  .bar-container {
    width: 100%;
    flex: 1;
    display: flex;
    align-items: flex-end;
    justify-content: center;
  }

  .bar {
    width: 80%;
    max-width: 40px;
    background: linear-gradient(180deg, #58a6ff, #1f6feb);
    border-radius: 4px 4px 0 0;
    position: relative;
    cursor: pointer;
    transition: height 0.8s cubic-bezier(0.4, 0, 0.2, 1);
    min-height: 4px;
  }

  .bar:hover {
    background: linear-gradient(180deg, #79b8ff, #388bfd);
    transform: scaleX(1.05);
  }

  .tooltip {
    position: absolute;
    bottom: 100%;
    left: 50%;
    transform: translateX(-50%);
    background: rgba(22, 27, 34, 0.95);
    border: 1px solid rgba(48, 54, 61, 0.8);
    padding: 0.5rem 0.75rem;
    border-radius: 8px;
    font-size: 0.8rem;
    white-space: nowrap;
    opacity: 0;
    visibility: hidden;
    transition: all 0.2s ease;
    z-index: 10;
    text-align: center;
    line-height: 1.4;
  }

  .bar:hover .tooltip {
    opacity: 1;
    visibility: visible;
    transform: translateX(-50%) translateY(-8px);
  }

  .month-label {
    font-size: 0.75rem;
    color: #8b949e;
    text-transform: uppercase;
  }

  .legend {
    display: flex;
    justify-content: center;
    gap: 1.5rem;
    margin-top: 1rem;
    padding-top: 1rem;
    border-top: 1px solid rgba(48, 54, 61, 0.3);
  }

  .legend-item {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.85rem;
    color: #8b949e;
  }

  .legend-color {
    width: 12px;
    height: 12px;
    border-radius: 3px;
  }

  .legend-color.commits {
    background: linear-gradient(180deg, #58a6ff, #1f6feb);
  }

  @media (max-width: 600px) {
    .month-label {
      font-size: 0.6rem;
    }

    .chart {
      gap: 0.25rem;
    }
  }
</style>
