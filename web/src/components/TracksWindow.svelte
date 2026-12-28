<script>
  import Modal from './Modal.svelte';
  import Icon from './Icon.svelte';
  import { tracks, foundTracks, checkTracks, closeTracks, languageName } from '../lib/tracks.svelte.js';

  const list = $derived(tracks.item && foundTracks(tracks.item));
  const audio = $derived((list || []).filter((t) => t.type === 'audio'));
  const subs = $derived((list || []).filter((t) => t.type === 'subtitle'));

  const formats = {
    ac3: 'Dolby Digital', eac3: 'Dolby Digital+', truehd: 'TrueHD', dts: 'DTS',
    subrip: 'SRT', mov_text: 'Text', webvtt: 'WebVTT', ass: 'ASS',
    hdmv_pgs_subtitle: 'PGS (pictures)', dvd_subtitle: 'VobSub (pictures)', dvb_subtitle: 'DVB (pictures)',
  };
  const format = (t) =>
    (formats[t.codec] || (t.codec || '').toUpperCase()) + (t.channels > 2 ? ` ${t.channels - 1}.1` : '');
</script>

{#snippet rows(items)}
  {#each items as t}
    <div class="track">
      <b>{languageName(t.lang) || 'Unknown language'}</b>
      <span class="faint">{[format(t), t.title].filter(Boolean).join(' · ')}</span>
      <span class="marks">
        {#if t.default}<span class="chip">Default</span>{/if}
        {#if t.forced}<span class="chip info">Forced</span>{/if}
        {#if t.hearing_impaired}<span class="chip">SDH</span>{/if}
      </span>
    </div>
  {/each}
{/snippet}

{#if tracks.item}
  <Modal title={tracks.item.title} onclose={closeTracks}>
    {#if list}
      <h4>Audio</h4>
      {@render rows(audio)}
      {#if !audio.length}<p class="faint">This file has no audio tracks.</p>{/if}
      <h4>Subtitles</h4>
      {@render rows(subs)}
      {#if subs.length}
        <p class="faint">Chrome and Firefox do not show these tracks. If you see subtitles there, they are burned in to the picture. Use VLC to select a track.</p>
      {:else}
        <p class="faint">This file has no subtitle tracks. If you see subtitles, they are burned in to the picture and you cannot turn them off.</p>
      {/if}
    {:else if tracks.busy}
      <p>All connections of this provider are in use by:</p>
      <ul>{#each tracks.busy as b}<li>{b.title}</li>{/each}</ul>
      <p class="faint">The app can pause a download for the check. The download continues from the same point about one minute later.</p>
      <button class="btn primary" onclick={() => checkTracks(tracks.item, true)}><Icon name="pause" size={15} /> Pause download and check</button>
    {:else if tracks.error}
      <p>The check failed: {tracks.error}</p>
      <button class="btn" onclick={() => checkTracks(tracks.item)}><Icon name="retry" size={15} /> Try again</button>
    {:else}
      <p class="wait"><span class="spinner"></span> Reading the start of the file…</p>
    {/if}
  </Modal>
{/if}

<style>
  h4 {
    margin: 14px 0 6px;
  }
  h4:first-child {
    margin-top: 0;
  }
  .track {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 10px;
    padding: 7px 0;
    border-bottom: 1px solid var(--border);
    font-size: 14px;
  }
  .marks {
    margin-left: auto;
    display: flex;
    gap: 6px;
  }
  .wait {
    display: flex;
    align-items: center;
    gap: 10px;
  }
</style>
