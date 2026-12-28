<script>
  // The picture and sound labels of a file. Shows nothing when they are not known.
  import { languageName } from '../lib/tracks.svelte.js';
  let { labels, lang = '' } = $props();
  const all = $derived([...(labels || []), ...(languageName(lang) ? [`Audio: ${languageName(lang)}`] : [])]);
</script>

{#if all.length}
  <span class="labels">{#each all as l (l)}<span class="label">{l}</span>{/each}</span>
{/if}

<style>
  .labels {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .label {
    padding: 1px 7px;
    border-radius: 5px;
    font-size: 11.5px;
    font-weight: 800;
    background: var(--surface-3);
    color: var(--text);
    white-space: nowrap;
  }
</style>
