<script lang="ts">
  import { onMount } from 'svelte';
  import { fly, scale } from 'svelte/transition';

  export let icon: string;
  export let value: string;
  export let label: string;
  export let color: string = '#58a6ff';
  export let delay: number = 0;

  let visible = false;
  let displayValue = '0';

  onMount(() => {
    setTimeout(() => {
      visible = true;
      animateValue();
    }, delay);
  });

  function animateValue() {
    const target = parseInt(value.replace(/[KM]/g, '')) || 0;
    const suffix = value.includes('M') ? 'M' : value.includes('K') ? 'K' : '';
    const duration = 1500;
    const steps = 30;
    const stepDuration = duration / steps;
    let current = 0;

    const interval = setInterval(() => {
      current += target / steps;
      if (current >= target) {
        current = target;
        clearInterval(interval);
      }
      displayValue = Math.floor(current).toString() + suffix;
    }, stepDuration);
  }
</script>

{#if visible}
  <div
    class="stat-card"
    style="--accent-color: {color}"
    in:scale={{ duration: 400, start: 0.8 }}
  >
    <div class="icon-wrapper">
      <span class="icon">{icon}</span>
    </div>
    <div class="value">{displayValue}</div>
    <div class="label">{label}</div>
    <div class="glow"></div>
  </div>
{/if}

<style>
  .stat-card {
    position: relative;
    background: linear-gradient(145deg, rgba(22, 27, 34, 0.9), rgba(13, 17, 23, 0.95));
    border: 1px solid rgba(48, 54, 61, 0.6);
    border-radius: 16px;
    padding: 2rem 1.5rem;
    text-align: center;
    overflow: hidden;
    transition: all 0.3s ease;
  }

  .stat-card:hover {
    transform: translateY(-4px);
    border-color: var(--accent-color);
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.3),
                0 0 20px color-mix(in srgb, var(--accent-color) 20%, transparent);
  }

  .glow {
    position: absolute;
    top: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 80%;
    height: 2px;
    background: linear-gradient(90deg, transparent, var(--accent-color), transparent);
    opacity: 0;
    transition: opacity 0.3s ease;
  }

  .stat-card:hover .glow {
    opacity: 1;
  }

  .icon-wrapper {
    width: 60px;
    height: 60px;
    margin: 0 auto 1rem;
    background: color-mix(in srgb, var(--accent-color) 15%, transparent);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .icon {
    font-size: 2rem;
  }

  .value {
    font-size: 2.5rem;
    font-weight: 800;
    background: linear-gradient(135deg, #e6edf3 0%, var(--accent-color) 100%);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
    margin-bottom: 0.5rem;
  }

  .label {
    font-size: 0.9rem;
    color: #8b949e;
    text-transform: uppercase;
    letter-spacing: 1px;
  }
</style>
