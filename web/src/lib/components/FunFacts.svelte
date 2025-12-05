<script lang="ts">
  import { fly } from 'svelte/transition';

  export let facts: Array<{
    icon: string;
    title: string;
    description: string;
    value: string;
  }> = [];
</script>

<div class="facts-grid">
  {#each facts as fact, i}
    <div
      class="fact-card"
      in:fly={{ y: 20, duration: 400, delay: i * 100 }}
    >
      <div class="fact-icon">{fact.icon}</div>
      <div class="fact-content">
        <div class="fact-value">{fact.value}</div>
        <div class="fact-title">{fact.title}</div>
        <div class="fact-desc">{fact.description}</div>
      </div>
    </div>
  {/each}

  {#if facts.length === 0}
    <div class="empty">
      <p>No fun facts yet!</p>
    </div>
  {/if}
</div>

<style>
  .facts-grid {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .fact-card {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 1rem 1.25rem;
    background: rgba(13, 17, 23, 0.5);
    border: 1px solid rgba(48, 54, 61, 0.4);
    border-radius: 12px;
    transition: all 0.2s ease;
  }

  .fact-card:hover {
    background: rgba(48, 54, 61, 0.3);
    border-color: rgba(163, 113, 247, 0.3);
    transform: translateX(4px);
  }

  .fact-icon {
    font-size: 2rem;
    flex-shrink: 0;
    width: 50px;
    height: 50px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: rgba(163, 113, 247, 0.1);
    border-radius: 12px;
  }

  .fact-content {
    flex: 1;
    min-width: 0;
  }

  .fact-value {
    font-size: 1.25rem;
    font-weight: 700;
    color: #e6edf3;
    margin-bottom: 0.25rem;
  }

  .fact-title {
    font-size: 0.9rem;
    font-weight: 600;
    color: #a371f7;
    margin-bottom: 0.25rem;
  }

  .fact-desc {
    font-size: 0.8rem;
    color: #8b949e;
  }

  .empty {
    text-align: center;
    padding: 2rem;
    color: #8b949e;
  }
</style>
