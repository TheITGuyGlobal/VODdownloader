import { api } from './api.js';

// The language check of a file. "found" keeps the results until the page
// reloads, so that a second look does not open the file again.
export const tracks = $state({ item: null, loading: false, busy: null, error: '', found: {} });

const keyOf = (item) => item.path || `${item.pid}/${item.sid || ''}/${item.id}`;

export const foundTracks = (item) => tracks.found[keyOf(item)];

// checkTracks opens the window and reads the tracks of a file.
// item: { pid, id, sid (episodes), path (a file in the library), title }
export async function checkTracks(item, preempt = false) {
  Object.assign(tracks, { item, loading: false, busy: null, error: '' });
  if (foundTracks(item)) return;
  tracks.loading = true;
  const mine = tracks.item;
  try {
    const r = await api.post('/api/tracks', { provider_id: Number(item.pid), id: item.id, series_id: item.sid || '', path: item.path || '', preempt });
    tracks.found[keyOf(item)] = r.tracks;
  } catch (e) {
    if (tracks.item !== mine) return;
    if (e.data?.busy) tracks.busy = e.data.busy;
    else tracks.error = e.message;
  } finally {
    if (tracks.item === mine) tracks.loading = false;
  }
}

export function closeTracks() {
  Object.assign(tracks, { item: null, loading: false, busy: null, error: '' });
}

const names = new Intl.DisplayNames(['en'], { type: 'language' });

// languageName returns "English" for "eng" or "en". A code with no name
// stays as it is. No code gives "".
export function languageName(code) {
  if (!code || code === 'und') return '';
  try {
    return names.of(code);
  } catch {
    return code;
  }
}

// summary returns "English, French" for a type of track.
export function summary(list, type) {
  return [...new Set(list.filter((t) => t.type === type).map((t) => languageName(t.lang) || 'Unknown'))].join(', ');
}
