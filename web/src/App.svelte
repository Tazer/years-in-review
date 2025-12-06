<script lang="ts">
  import { onMount } from 'svelte';
  import Landing from './lib/Landing.svelte';
  import YearReview from './lib/YearReview.svelte';
  import AllTimeReview from './lib/AllTimeReview.svelte';

  let currentView: 'landing' | 'year' | 'total' = 'landing';
  let selectedYear: number | null = null;
  let orgData: any = null;
  let loading = true;
  let error: string | null = null;

  onMount(async () => {
    try {
      const res = await fetch('/api/org');
      if (!res.ok) throw new Error('Failed to load organization data');
      orgData = await res.json();
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  function selectYear(year: number) {
    selectedYear = year;
    currentView = 'year';
  }

  function selectTotal() {
    currentView = 'total';
  }

  function goBack() {
    currentView = 'landing';
    selectedYear = null;
  }
</script>

<main>
  {#if loading}
    <div class="loading-container">
      <div class="loader"></div>
      <p>Loading your GitHub journey...</p>
    </div>
  {:else if error}
    <div class="error-container">
      <div class="error-icon">⚠️</div>
      <h2>Oops! Something went wrong</h2>
      <p>{error}</p>
      <p class="hint">Make sure GITHUB_TOKEN and GITHUB_ORG are set correctly.</p>
    </div>
  {:else if currentView === 'landing'}
    <Landing {orgData} onSelectYear={selectYear} onSelectTotal={selectTotal} />
  {:else if currentView === 'year' && selectedYear}
    <YearReview year={selectedYear} orgName={orgData?.name} onBack={goBack} />
  {:else if currentView === 'total'}
    <AllTimeReview orgName={orgData?.name} onBack={goBack} />
  {/if}
</main>

<style>
  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
  }

  :global(body) {
    font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
    background: linear-gradient(135deg, #0d1117 0%, #161b22 50%, #0d1117 100%);
    color: #e6edf3;
    min-height: 100vh;
    overflow-x: hidden;
  }

  main {
    min-height: 100vh;
  }

  .loading-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    gap: 1.5rem;
  }

  .loader {
    width: 60px;
    height: 60px;
    border: 3px solid rgba(88, 166, 255, 0.1);
    border-top-color: #58a6ff;
    border-radius: 50%;
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .loading-container p {
    color: #8b949e;
    font-size: 1.1rem;
  }

  .error-container {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 100vh;
    gap: 1rem;
    text-align: center;
    padding: 2rem;
  }

  .error-icon {
    font-size: 4rem;
  }

  .error-container h2 {
    color: #f85149;
  }

  .error-container p {
    color: #8b949e;
  }

  .hint {
    background: rgba(88, 166, 255, 0.1);
    padding: 1rem 1.5rem;
    border-radius: 8px;
    border: 1px solid rgba(88, 166, 255, 0.2);
    margin-top: 1rem;
  }
</style>
