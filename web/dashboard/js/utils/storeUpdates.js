import { reactive } from 'vue';
import http from './http.js';

export const storeUpdatesState = reactive({
    countsByKind: {},
    totalUpdates: 0,
    loaded: false,
    loadedAt: 0,
    loading: false
});

const CLIENT_CACHE_TTL_MS = 60 * 1000;
let pendingPromise = null;

export async function fetchStoreUpdates(force = false) {
    if (pendingPromise) {
        if (!force) return pendingPromise;
    }
    if (storeUpdatesState.loaded && !force && Date.now() - storeUpdatesState.loadedAt < CLIENT_CACHE_TTL_MS) {
        return storeUpdatesState;
    }
    storeUpdatesState.loading = true;
    const req = http
        .get('/api/dashboard/store/updates', {
            params: force ? { refresh: '1' } : {}
        })
        .then((res) => {
            const data = res.data || {};
            storeUpdatesState.countsByKind = data.counts_by_kind || {};
            storeUpdatesState.totalUpdates = Number(data.update_count || 0);
            storeUpdatesState.loaded = true;
            storeUpdatesState.loadedAt = Date.now();
            return storeUpdatesState;
        })
        .catch(() => storeUpdatesState)
        .finally(() => {
            storeUpdatesState.loading = false;
            if (pendingPromise === req) {
                pendingPromise = null;
            }
        });
    pendingPromise = req;
    return req;
}

export function syncStoreCatalogUpdates(kinds, items) {
    if (!Array.isArray(items)) return;
    const next = { ...storeUpdatesState.countsByKind };
    const targetKinds = Array.isArray(kinds) && kinds.length > 0
        ? kinds
        : Array.from(new Set(items.map(i => i.kind).filter(Boolean)));
    for (const k of targetKinds) {
        next[k] = 0;
    }
    for (const it of items) {
        if (it?.update_available && it.kind) {
            next[it.kind] = (next[it.kind] || 0) + 1;
        }
    }
    storeUpdatesState.countsByKind = next;
    storeUpdatesState.totalUpdates = Object.values(next).reduce((acc, n) => acc + Number(n || 0), 0);
    storeUpdatesState.loaded = true;
    storeUpdatesState.loadedAt = Date.now();
}

export function countStoreUpdatesForKinds(kinds) {
    if (!Array.isArray(kinds) || kinds.length === 0) {
        return storeUpdatesState.totalUpdates || 0;
    }
    let total = 0;
    for (const k of kinds) {
        total += Number(storeUpdatesState.countsByKind[k] || 0);
    }
    return total;
}
