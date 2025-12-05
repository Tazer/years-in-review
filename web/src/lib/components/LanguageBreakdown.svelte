<script lang="ts">
  import { onMount } from 'svelte';
  import { fly } from 'svelte/transition';

  export let languages: Array<{
    name: string;
    percentage: number;
    linesCount: number;
    color: string;
  }> = [];

  let visible = false;

  onMount(() => {
    setTimeout(() => visible = true, 200);
  });

  function formatLines(n: number): string {
    if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M';
    if (n >= 1000) return (n / 1000).toFixed(1) + 'K';
    return n.toString();
  }
</script>

<div class="languages-container">
  <!-- Progress bar showing all languages -->
  <div class="languages-bar">
    {#each languages.slice(0, 8) as lang}
      <div
        class="lang-segment"
        style="width: {visible ? lang.percentage : 0}%; background-color: {lang.color}"
        title="{lang.name}: {lang.percentage.toFixed(1)}%"
      ></div>
    {/each}
  </div>

  <!-- Legend -->
  <div class="languages-grid">
    {#each languages.slice(0, 8) as lang, i}
      <div
        class="lang-item"
        in:fly={{ y: 10, duration: 300, delay: i * 50 }}
      >
        <div class="lang-color" style="background-color: {lang.color}"></div>
        <div class="lang-info">
          <span class="lang-name">{lang.name}</span>
          <span class="lang-percent">{lang.percentage.toFixed(1)}%</span>
        </div>
      </div>
    {/each}
  </div>
</div>

<style>
  .languages-container {
    width: 100%;
  }

  .languages-bar {
    display: flex;
    height: 12px;
    border-radius: 6px;
    overflow: hidden;
    background: rgba(48, 54, 61, 0.5);
    margin-bottom: 1.5rem;
  }

  .lang-segment {
    height: 100%;
    transition: width 1s cubic-bezier(0.4, 0, 0.2, 1);
    position: relative;
  }

  .lang-segment:hover {
    filter: brightness(1.2);
  }

  .languages-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
    gap: 1rem;
  }

  .lang-item {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem;
    background: rgba(13, 17, 23, 0.5);
    border-radius: 8px;
    transition: all 0.2s ease;
  }

  .lang-item:hover {
    background: rgba(48, 54, 61, 0.4);
    transform: translateY(-2px);
  }

  .lang-color {
    width: 12px;
    height: 12px;
    border-radius: 50%;
    flex-shrink: 0;
  }

  .lang-info {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
    min-width: 0;
  }

  .lang-name {
    font-size: 0.85rem;
    font-weight: 500;
    color: #e6edf3;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .lang-percent {
    font-size: 0.75rem;
    color: #8b949e;
  }
</style>
