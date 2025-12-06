<script lang="ts">
  import { onMount } from 'svelte';
  import { fly, fade, scale } from 'svelte/transition';

  export let orgData: any;
  export let onSelectYear: (year: number) => void;
  export let onSelectTotal: () => void;

  let visible = false;
  let hoveredYear: number | null = null;

  onMount(() => {
    setTimeout(() => visible = true, 100);
  });

  function getYearEmoji(year: number): string {
    const currentYear = new Date().getFullYear();
    if (year === currentYear) return '🔥';
    if (year === currentYear - 1) return '⭐';
    const emojis = ['🚀', '💫', '✨', '🎯', '💻', '🎉', '🌟', '⚡'];
    return emojis[year % emojis.length];
  }

  function formatNumber(n: number): string {
    if (n >= 1000000) return (n / 1000000).toFixed(1) + 'M';
    if (n >= 1000) return (n / 1000).toFixed(1) + 'K';
    return n.toString();
  }
</script>

{#if visible}
  <div class="landing" in:fade={{ duration: 500 }}>
    <div class="hero">
      <div class="particles">
        {#each Array(20) as _, i}
          <div class="particle" style="--delay: {i * 0.2}s; --x: {Math.random() * 100}%; --y: {Math.random() * 100}%"></div>
        {/each}
      </div>

      <div class="content" in:fly={{ y: 30, duration: 800, delay: 200 }}>
        {#if orgData?.avatarUrl}
          <img src={orgData.avatarUrl} alt={orgData.name} class="org-avatar" in:scale={{ duration: 500, delay: 300 }} />
        {/if}

        <h1 class="title" in:fly={{ y: 20, duration: 600, delay: 400 }}>
          <span class="gradient-text">{orgData?.name || 'Organization'}</span>
          <br />
          <span class="subtitle">Years in Review</span>
        </h1>

        <p class="description" in:fly={{ y: 20, duration: 600, delay: 500 }}>
          {orgData?.description || 'Explore your GitHub journey through the years'}
        </p>
      </div>
    </div>

    <section class="years-section" in:fly={{ y: 40, duration: 800, delay: 600 }}>
      <h2>Choose a Year</h2>
      <div class="years-grid">
        {#each (orgData?.years || []).slice().reverse() as yearData, i}
          <button
            class="year-card"
            class:hovered={hoveredYear === yearData.year}
            on:click={() => onSelectYear(yearData.year)}
            on:mouseenter={() => hoveredYear = yearData.year}
            on:mouseleave={() => hoveredYear = null}
            in:fly={{ y: 30, duration: 500, delay: 700 + i * 100 }}
          >
            <span class="year-emoji">{getYearEmoji(yearData.year)}</span>
            <span class="year-number">{yearData.year}</span>
            <div class="year-stats">
              <span class="stat">
                <span class="stat-icon">📝</span>
                {formatNumber(yearData.commits)}
              </span>
              <span class="stat">
                <span class="stat-icon">🔀</span>
                {formatNumber(yearData.prs)}
              </span>
            </div>
            <span class="year-label">
              {#if yearData.year === new Date().getFullYear()}
                Current Year
              {:else}
                View Review
              {/if}
            </span>
            <div class="card-glow"></div>
          </button>
        {/each}
      </div>

      <!-- All Time Button -->
      <div class="all-time-section" in:fly={{ y: 30, duration: 500, delay: 900 }}>
        <button class="all-time-card" on:click={onSelectTotal}>
          <span class="all-time-emoji">🏆</span>
          <span class="all-time-title">All Time Stats</span>
          <span class="all-time-subtitle">View the complete history</span>
          <div class="card-glow"></div>
        </button>
      </div>
    </section>

    <footer in:fade={{ duration: 500, delay: 1000 }}>
      <p>Built with 💜 using Go + Svelte</p>
    </footer>
  </div>
{/if}

<style>
  .landing {
    min-height: 100vh;
    position: relative;
    overflow: hidden;
  }

  .hero {
    min-height: 60vh;
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    padding: 4rem 2rem;
  }

  .particles {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
  }

  .particle {
    position: absolute;
    width: 4px;
    height: 4px;
    background: rgba(88, 166, 255, 0.4);
    border-radius: 50%;
    left: var(--x);
    top: var(--y);
    animation: float 8s ease-in-out infinite;
    animation-delay: var(--delay);
  }

  @keyframes float {
    0%, 100% {
      transform: translateY(0) translateX(0);
      opacity: 0.4;
    }
    50% {
      transform: translateY(-30px) translateX(10px);
      opacity: 0.8;
    }
  }

  .content {
    text-align: center;
    z-index: 1;
  }

  .org-avatar {
    width: 120px;
    height: 120px;
    border-radius: 50%;
    border: 4px solid rgba(88, 166, 255, 0.3);
    box-shadow: 0 0 40px rgba(88, 166, 255, 0.2);
    margin-bottom: 2rem;
    transition: transform 0.3s ease;
  }

  .org-avatar:hover {
    transform: scale(1.05);
  }

  .title {
    font-size: 3.5rem;
    font-weight: 800;
    line-height: 1.2;
    margin-bottom: 1.5rem;
  }

  .gradient-text {
    background: linear-gradient(135deg, #58a6ff 0%, #a371f7 50%, #f778ba 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .subtitle {
    font-size: 2rem;
    color: #8b949e;
    font-weight: 400;
  }

  .description {
    font-size: 1.2rem;
    color: #8b949e;
    max-width: 500px;
    margin: 0 auto;
    line-height: 1.6;
  }

  .years-section {
    padding: 2rem 2rem 4rem;
    max-width: 1200px;
    margin: 0 auto;
  }

  .years-section h2 {
    text-align: center;
    font-size: 1.5rem;
    color: #8b949e;
    margin-bottom: 2rem;
    font-weight: 500;
  }

  .years-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 1.5rem;
    max-width: 900px;
    margin: 0 auto;
  }

  .year-card {
    position: relative;
    background: linear-gradient(145deg, rgba(22, 27, 34, 0.8), rgba(13, 17, 23, 0.9));
    border: 1px solid rgba(48, 54, 61, 0.8);
    border-radius: 16px;
    padding: 2rem 1.5rem;
    cursor: pointer;
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.75rem;
    overflow: hidden;
  }

  .year-card:hover {
    transform: translateY(-8px) scale(1.02);
    border-color: rgba(88, 166, 255, 0.5);
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.4),
                0 0 30px rgba(88, 166, 255, 0.1);
  }

  .card-glow {
    position: absolute;
    inset: 0;
    background: radial-gradient(circle at 50% 0%, rgba(88, 166, 255, 0.15), transparent 70%);
    opacity: 0;
    transition: opacity 0.3s ease;
  }

  .year-card:hover .card-glow {
    opacity: 1;
  }

  .year-emoji {
    font-size: 2.5rem;
    filter: grayscale(0.2);
    transition: filter 0.3s ease, transform 0.3s ease;
  }

  .year-card:hover .year-emoji {
    filter: grayscale(0);
    transform: scale(1.2);
  }

  .year-number {
    font-size: 2rem;
    font-weight: 700;
    background: linear-gradient(135deg, #e6edf3 0%, #8b949e 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .year-stats {
    display: flex;
    gap: 1rem;
    margin: 0.25rem 0;
  }

  .year-stats .stat {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    font-size: 0.85rem;
    color: #8b949e;
  }

  .year-stats .stat-icon {
    font-size: 0.8rem;
  }

  .year-card:hover .year-stats .stat {
    color: #e6edf3;
  }

  .year-label {
    font-size: 0.85rem;
    color: #8b949e;
    text-transform: uppercase;
    letter-spacing: 1px;
  }

  footer {
    text-align: center;
    padding: 2rem;
    color: #484f58;
    font-size: 0.9rem;
  }

  .all-time-section {
    margin-top: 2.5rem;
    display: flex;
    justify-content: center;
  }

  .all-time-card {
    position: relative;
    background: linear-gradient(145deg, rgba(40, 22, 34, 0.9), rgba(25, 13, 23, 0.95));
    border: 2px solid rgba(247, 120, 186, 0.4);
    border-radius: 20px;
    padding: 2rem 4rem;
    cursor: pointer;
    transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.5rem;
    overflow: hidden;
  }

  .all-time-card:hover {
    transform: translateY(-8px) scale(1.02);
    border-color: rgba(247, 120, 186, 0.8);
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.4),
                0 0 40px rgba(247, 120, 186, 0.2);
  }

  .all-time-card .card-glow {
    background: radial-gradient(circle at 50% 0%, rgba(247, 120, 186, 0.2), transparent 70%);
  }

  .all-time-emoji {
    font-size: 3rem;
    filter: drop-shadow(0 0 10px rgba(247, 120, 186, 0.5));
    transition: transform 0.3s ease;
  }

  .all-time-card:hover .all-time-emoji {
    transform: scale(1.2) rotate(-5deg);
  }

  .all-time-title {
    font-size: 1.5rem;
    font-weight: 700;
    background: linear-gradient(135deg, #f778ba, #ff7b72, #ffa657);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .all-time-subtitle {
    font-size: 0.9rem;
    color: #8b949e;
  }

  @media (max-width: 768px) {
    .title {
      font-size: 2.5rem;
    }

    .subtitle {
      font-size: 1.5rem;
    }

    .org-avatar {
      width: 100px;
      height: 100px;
    }

    .years-grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }
</style>
