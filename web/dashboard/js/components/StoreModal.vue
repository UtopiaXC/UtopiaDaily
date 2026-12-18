<template>
    <transition name="modal">
        <div v-if="show" @click="activeIncompatibleTip = ''" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
            <div @click.stop="activeIncompatibleTip = ''" class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-4xl max-h-[88vh] flex flex-col overflow-hidden">
                <!-- Modal Header -->
                <div class="px-5 py-3.5 border-b border-slate-200 dark:border-white/[0.09] flex flex-wrap items-center justify-between gap-3">
                    <div class="flex items-center gap-2">
                        <span class="material-icons text-[#18a058] dark:text-[#63e2b7] text-[20px]">storefront</span>
                        <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('store.title') }}</h3>
                        <span
                            v-if="updateCount > 0"
                            class="inline-flex items-center justify-center min-w-[18px] h-[18px] px-1 rounded-full bg-rose-500 text-white text-[11px] font-bold leading-none"
                        >
                            {{ updateCount }}
                        </span>
                    </div>

                    <div class="flex items-center gap-2">
                        <button
                            v-if="canManage"
                            type="button"
                            @click="managingSources = !managingSources"
                            class="ui-btn-secondary text-xs py-1 px-2.5"
                            :class="managingSources ? 'border-emerald-400 text-[#18a058] dark:text-[#63e2b7]' : ''"
                        >
                            <span class="material-icons text-[15px]">{{ managingSources ? 'apps' : 'dns' }}</span>
                            <span>{{ managingSources ? t('store.back_catalog') : t('store.manage_sources') }}</span>
                        </button>
                        <button
                            type="button"
                            @click="refreshAll(true)"
                            :disabled="loading"
                            class="ui-btn-secondary text-xs py-1 px-2.5"
                        >
                            <span class="material-icons text-[15px]" :class="{ 'animate-spin': loading }">refresh</span>
                            <span>{{ t('common.refresh') }}</span>
                        </button>
                        <button @click="$emit('close')" class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded">
                            <span class="material-icons text-[18px]">close</span>
                        </button>
                    </div>
                </div>

                <!-- Sources Manager Subview -->
                <div v-if="managingSources" class="p-5 overflow-y-auto flex-1 space-y-5">
                    <form v-if="canManage" @submit.prevent="addRepository" class="p-4 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80 space-y-3">
                        <div class="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
                            {{ t('store.add_source') }}
                        </div>
                        <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5">
                            <div class="sm:col-span-4">
                                <input v-model="newRepo.name" type="text" :placeholder="t('store.source_name')" class="ui-input text-xs py-1.5">
                            </div>
                            <div class="sm:col-span-6">
                                <input v-model="newRepo.url" type="text" :placeholder="t('store.source_url')" class="ui-input font-mono text-xs py-1.5">
                            </div>
                            <div class="sm:col-span-2">
                                <button type="submit" :disabled="savingRepo" class="ui-btn-primary text-xs py-1.5 w-full justify-center">
                                    <span class="material-icons text-[15px]">add</span>
                                    <span>{{ t('common.add') }}</span>
                                </button>
                            </div>
                        </div>
                    </form>

                    <div class="space-y-2.5">
                        <div v-if="repositories.length === 0" class="py-8 text-center text-xs text-slate-400">
                            {{ t('store.no_sources') }}
                        </div>
                        <div
                            v-for="(repo, idx) in repositories"
                            :key="repo.id"
                            class="p-3.5 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-white dark:bg-[#18181c] flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                        >
                            <div class="min-w-0 space-y-1">
                                <div class="flex items-center gap-2 flex-wrap">
                                    <span class="text-sm font-semibold text-slate-900 dark:text-white">{{ repo.name }}</span>
                                    <span
                                        class="text-[10px] px-1.5 py-0.5 rounded border font-medium"
                                        :class="repo.enabled
                                            ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                            : 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]'"
                                    >
                                        {{ repo.enabled ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                                    </span>
                                </div>
                                <div class="text-xs font-mono text-slate-500 dark:text-slate-400 truncate">{{ repo.url }}</div>
                                <div v-if="repo.last_error" class="text-xs text-rose-600 dark:text-rose-400 break-all">{{ repo.last_error }}</div>
                            </div>
                            <div v-if="canManage" class="flex items-center gap-1.5 flex-shrink-0">
                                <button
                                    v-if="repositories.length > 1"
                                    @click="moveRepo(idx, -1)"
                                    :disabled="idx === 0"
                                    class="ui-btn-secondary text-xs py-1 px-1.5 disabled:opacity-40"
                                >
                                    <span class="material-icons text-[14px]">arrow_upward</span>
                                </button>
                                <button
                                    v-if="repositories.length > 1"
                                    @click="moveRepo(idx, 1)"
                                    :disabled="idx === repositories.length - 1"
                                    class="ui-btn-secondary text-xs py-1 px-1.5 disabled:opacity-40"
                                >
                                    <span class="material-icons text-[14px]">arrow_downward</span>
                                </button>
                                <button @click="toggleRepoEnabled(repo)" class="ui-btn-secondary text-xs py-1 px-2.5">
                                    {{ repo.enabled ? t('common.disable') : t('common.enable') }}
                                </button>
                                <button @click="refreshSingleRepo(repo.id)" class="ui-btn-secondary text-xs py-1 px-2.5">
                                    {{ t('store.sync_source') }}
                                </button>
                                <button @click="deleteRepo(repo.id)" class="ui-btn-secondary text-xs py-1 px-2.5 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/60">
                                    {{ t('common.delete') }}
                                </button>
                            </div>
                        </div>
                    </div>
                </div>

                <!-- Catalog View -->
                <div v-else class="flex-1 overflow-hidden flex flex-col">
                    <div class="px-5 py-3 border-b border-slate-200 dark:border-white/[0.09] flex flex-wrap items-center justify-between gap-3 bg-slate-50/50 dark:bg-[#18181c]/60">
                        <div class="relative flex-1 min-w-[200px] max-w-sm">
                            <span class="material-icons text-[16px] text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2">search</span>
                            <input
                                v-model="searchQuery"
                                type="text"
                                :placeholder="t('store.search_placeholder')"
                                class="ui-input pl-8 py-1.5 text-xs"
                            >
                        </div>

                        <div class="flex flex-wrap items-center gap-1.5">
                            <button
                                v-if="updateCount > 0"
                                type="button"
                                @click="updatesOnly = !updatesOnly"
                                class="inline-flex items-center gap-1 px-2.5 py-1 rounded text-xs font-medium border transition-colors"
                                :class="updatesOnly
                                    ? 'bg-rose-500 text-white border-rose-500'
                                    : 'bg-rose-50 dark:bg-rose-950/30 text-rose-600 dark:text-rose-300 border-rose-200 dark:border-rose-900/60'"
                            >
                                <span>{{ t('store.updates_filter') }}</span>
                                <span
                                    class="inline-flex items-center justify-center min-w-[16px] h-[16px] px-1 rounded-full text-[10px] font-bold leading-none"
                                    :class="updatesOnly ? 'bg-white text-rose-600' : 'bg-rose-500 text-white'"
                                >
                                    {{ updateCount }}
                                </span>
                            </button>
                            <template v-if="kinds.length > 1">
                                <button
                                    type="button"
                                    @click="kindFilter = 'all'"
                                    class="px-2.5 py-1 rounded text-xs font-medium border"
                                    :class="kindFilter === 'all'
                                        ? 'bg-slate-900 text-white border-slate-900 dark:bg-[#63e2b7] dark:text-[#09130d] dark:border-[#63e2b7]'
                                        : 'bg-white dark:bg-[#18181c] text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/[0.12]'"
                                >
                                    {{ t('common.all') }}
                                </button>
                                <button
                                    v-for="k in kinds"
                                    :key="k"
                                    type="button"
                                    @click="kindFilter = k"
                                    class="px-2.5 py-1 rounded text-xs font-medium border"
                                    :class="kindFilter === k
                                        ? 'bg-slate-900 text-white border-slate-900 dark:bg-[#63e2b7] dark:text-[#09130d] dark:border-[#63e2b7]'
                                        : 'bg-white dark:bg-[#18181c] text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/[0.12]'"
                                >
                                    {{ t('store.kind.' + k, k) }}
                                </button>
                            </template>
                        </div>
                    </div>

                    <div class="p-5 overflow-y-auto flex-1 space-y-4">
                        <div v-if="repoErrors.length > 0" class="space-y-1.5">
                            <div
                                v-for="re in repoErrors"
                                :key="re.repository_id"
                                class="p-2.5 rounded-md border border-amber-200 dark:border-amber-900 bg-amber-50 dark:bg-amber-950/30 text-xs text-amber-800 dark:text-amber-300"
                            >
                                {{ re.name }}: {{ re.error }}
                            </div>
                        </div>

                        <div v-if="loading" class="py-12 text-center text-slate-400 text-xs">
                            <span class="material-icons animate-spin text-2xl text-[#18a058] mb-2 block">sync</span>
                            <span>{{ t('common.loading') }}</span>
                        </div>

                        <div v-else-if="repositories.length === 0" class="py-12 text-center space-y-3">
                            <span class="material-icons text-4xl text-slate-300 dark:text-slate-600">cloud_off</span>
                            <p class="text-xs text-slate-500 dark:text-slate-400">{{ t('store.no_sources_hint') }}</p>
                            <button v-if="canManage" @click="managingSources = true" class="ui-btn-primary text-xs">
                                {{ t('store.manage_sources') }}
                            </button>
                        </div>

                        <div v-else-if="filteredItems.length === 0" class="py-12 text-center text-xs text-slate-400">
                            {{ t('store.empty_catalog') }}
                        </div>

                        <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-3.5">
                            <div
                                v-for="item in filteredItems"
                                :key="item.kind + ':' + item.id"
                                class="p-4 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-slate-50/40 dark:bg-[#18181c]/60 flex flex-col justify-between gap-3"
                            >
                                <div class="space-y-2">
                                    <div class="flex items-start justify-between gap-2">
                                        <div class="min-w-0">
                                            <h4 class="text-sm font-semibold text-slate-900 dark:text-white break-words">{{ localizedItemName(item) }}</h4>
                                            <div class="text-[11px] font-mono text-slate-400 break-all">{{ item.id }}</div>
                                        </div>
                                        <span class="text-[11px] font-mono text-slate-500 flex-shrink-0">
                                            <template v-if="item.update_available && item.installed_version">
                                                v{{ item.installed_version }} → <span class="text-rose-500 font-semibold">v{{ item.version }}</span>
                                            </template>
                                            <template v-else>v{{ item.version }}</template>
                                        </span>
                                    </div>

                                    <div class="flex flex-wrap items-center gap-1.5">
                                        <span class="text-[10px] px-1.5 py-0.5 rounded border font-medium bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30">
                                            {{ t('store.kind.' + item.kind, item.kind) }}
                                        </span>
                                        <span
                                            v-if="item.runtime"
                                            class="text-[10px] px-1.5 py-0.5 rounded border font-mono bg-slate-100 text-slate-700 border-slate-200 dark:bg-[#28282e] dark:text-slate-300 dark:border-white/[0.12]"
                                        >
                                            {{ item.runtime }}
                                        </span>
                                        <span
                                            v-if="item.installed && item.update_available"
                                            class="text-[10px] px-1.5 py-0.5 rounded border font-medium bg-rose-50 text-rose-600 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900"
                                        >
                                            {{ t('store.updates_filter') }}
                                        </span>
                                        <span
                                            v-if="item.installed"
                                            class="text-[10px] px-1.5 py-0.5 rounded border font-medium bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900"
                                        >
                                            {{ t('store.installed') }}
                                        </span>
                                        <n-tooltip
                                            v-if="!item.compatible"
                                            :show="activeIncompatibleTip === itemKey(item) ? true : undefined"
                                            trigger="hover"
                                            placement="top"
                                        >
                                            <template #trigger>
                                                <button
                                                    type="button"
                                                    @click.stop="toggleIncompatibleTip(item)"
                                                    class="inline-flex items-center gap-0.5 text-[10px] px-1.5 py-0.5 rounded border font-medium bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900 cursor-help"
                                                >
                                                    <span>{{ t('store.incompatible') }}</span>
                                                    <span class="material-icons text-[11px] opacity-80">info_outline</span>
                                                </button>
                                            </template>
                                            <div class="max-w-xs text-xs">{{ incompatibleMessage(item) }}</div>
                                        </n-tooltip>
                                    </div>

                                    <p class="text-xs text-slate-600 dark:text-slate-300 line-clamp-2">{{ localizedItemDesc(item) }}</p>
                                </div>

                                <div class="flex items-center justify-between gap-2 pt-2.5 border-t border-slate-200/80 dark:border-white/[0.09]">
                                    <span class="text-[11px] text-slate-400 break-words">{{ item.author }} · {{ item.repository_name }}</span>

                                    <div v-if="canManage" class="flex items-center gap-1.5 flex-shrink-0">
                                        <button
                                            v-if="item.installed"
                                            @click="uninstallItem(item)"
                                            :disabled="busyKey === itemKey(item)"
                                            class="ui-btn-secondary text-xs py-1 px-2.5 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/60"
                                        >
                                            {{ t('store.uninstall') }}
                                        </button>
                                        <n-tooltip
                                            v-if="!item.installed || item.update_available"
                                            :disabled="item.compatible"
                                            trigger="hover"
                                            placement="top"
                                        >
                                            <template #trigger>
                                                <span class="inline-flex">
                                                    <button
                                                        @click="installItem(item)"
                                                        :disabled="busyKey === itemKey(item) || !item.compatible"
                                                        class="ui-btn-primary text-xs py-1 px-3 disabled:opacity-50 disabled:cursor-not-allowed"
                                                    >
                                                        <span class="material-icons text-[14px]" :class="{ 'animate-spin': busyKey === itemKey(item) }">
                                                            {{ busyKey === itemKey(item) ? 'sync' : 'download' }}
                                                        </span>
                                                        <span>{{ item.update_available ? t('store.update') : t('store.install') }}</span>
                                                    </button>
                                                </span>
                                            </template>
                                            <div class="max-w-xs text-xs">{{ incompatibleMessage(item) }}</div>
                                        </n-tooltip>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </transition>
</template>

<script>
import http, { formatAPIError } from '../utils/http.js';
import { fetchStoreUpdates, syncStoreCatalogUpdates } from '../utils/storeUpdates.js';

export default {
    props: {
        show: Boolean,
        kinds: { type: Array, default: () => [] },
        currentUser: { type: Object, default: null },
        currentLocale: { type: String, default: '' },
        t: { type: Function, required: true }
    },
    emits: ['close', 'changed'],
    inject: {
        showToast: { from: 'showToast' },
        reloadI18n: { from: 'reloadI18n', default: null },
        getActiveLocale: { from: 'getActiveLocale', default: null }
    },
    data() {
        return {
            loading: false,
            managingSources: false,
            savingRepo: false,
            busyKey: '',
            activeIncompatibleTip: '',
            coreVersion: '',
            searchQuery: '',
            kindFilter: 'all',
            updatesOnly: false,
            repositories: [],
            items: [],
            repoErrors: [],
            newRepo: {
                name: '',
                url: ''
            }
        };
    },
    computed: {
        canManage() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('store.manage');
        },
        effectiveLocale() {
            let loc = String(this.currentLocale || '').trim();
            if (!loc || loc === 'auto') {
                if (typeof this.getActiveLocale === 'function') {
                    loc = String(this.getActiveLocale() || '').trim();
                }
            }
            if (!loc || loc === 'auto') {
                const docLang = (typeof document !== 'undefined' && document.documentElement.lang) || '';
                if (docLang) loc = docLang.replace('-', '_');
            }
            if (!loc) {
                const nav = ((typeof navigator !== 'undefined' && navigator.language) || '').toLowerCase().replace('_', '-');
                if (nav.startsWith('zh-tw') || nav.startsWith('zh-hk') || nav.startsWith('zh-mo') || nav.includes('hant')) loc = 'zh_TW';
                else if (nav.startsWith('zh')) loc = 'zh_CN';
                else if (nav.startsWith('ja')) loc = 'ja_JP';
                else if (nav.startsWith('ko')) loc = 'ko_KR';
                else if (nav.startsWith('fr')) loc = 'fr_FR';
                else if (nav.startsWith('de')) loc = 'de_DE';
                else if (nav.startsWith('ru')) loc = 'ru_RU';
                else if (nav.startsWith('it')) loc = 'it_IT';
                else if (nav.startsWith('es')) loc = 'es_ES';
                else if (nav.startsWith('pt-br')) loc = 'pt_BR';
                else if (nav.startsWith('pt')) loc = 'pt_PT';
                else loc = 'en_US';
            }
            return loc;
        },
        updateCount() {
            return (this.items || []).filter(item => item.update_available).length;
        },
        filteredItems() {
            const q = this.searchQuery.trim().toLowerCase();
            return (this.items || []).filter(item => {
                if (this.updatesOnly && !item.update_available) return false;
                if (this.kindFilter !== 'all' && item.kind !== this.kindFilter) return false;
                if (!q) return true;
                const haystack = [
                    item.id,
                    item.name,
                    item.description,
                    this.localizedItemName(item),
                    this.localizedItemDesc(item),
                    ...(Object.values(item.name_i18n || {})),
                    ...(Object.values(item.description_i18n || {})),
                    item.author,
                    ...(item.tags || [])
                ].join(' ').toLowerCase();
                return haystack.includes(q);
            });
        }
    },
    watch: {
        show(val) {
            if (val) {
                this.managingSources = false;
                this.kindFilter = 'all';
                this.updatesOnly = false;
                this.searchQuery = '';
                this.activeIncompatibleTip = '';
                this.refreshAll(false);
            } else {
                this.activeIncompatibleTip = '';
            }
        }
    },
    methods: {
        itemKey(item) {
            return `${item.kind}:${item.id}`;
        },
        toggleIncompatibleTip(item) {
            const k = this.itemKey(item);
            this.activeIncompatibleTip = this.activeIncompatibleTip === k ? '' : k;
        },
        incompatibleMessage(item) {
            const required = String(item?.min_core_version || '').trim() || '-';
            const current = String(this.coreVersion || (typeof __APP_VERSION__ !== 'undefined' ? __APP_VERSION__ : '') || '').trim() || '-';
            return this.t('store.incompatible_detail')
                .replace('{required}', required)
                .replace('{current}', current);
        },
        pickLocalized(mapObj, fallback) {
            if (!mapObj || typeof mapObj !== 'object') return fallback;
            const loc = this.effectiveLocale;
            if (mapObj[loc]) return mapObj[loc];
            const lowerLoc = loc.toLowerCase().replace('-', '_');
            for (const [k, v] of Object.entries(mapObj)) {
                if (v && k.toLowerCase().replace('-', '_') === lowerLoc) return v;
            }
            const baseLang = lowerLoc.split('_')[0];
            if (baseLang) {
                for (const [k, v] of Object.entries(mapObj)) {
                    if (v && k.toLowerCase().startsWith(baseLang)) return v;
                }
            }
            return fallback;
        },
        localizedItemName(item) {
            return this.pickLocalized(item.name_i18n, item.name || item.id);
        },
        localizedItemDesc(item) {
            return this.pickLocalized(item.description_i18n, item.description || '');
        },
        async refreshAll(force = false) {
            this.loading = true;
            try {
                const kindParam = (this.kinds || []).join(',');
                const params = {};
                if (kindParam) params.kind = kindParam;
                if (force) params.refresh = '1';
                const [repoRes, catRes] = await Promise.all([
                    http.get('/api/dashboard/store/repositories'),
                    http.get('/api/dashboard/store/catalog', { params })
                ]);
                this.repositories = repoRes.data || [];
                this.coreVersion = catRes.data?.core_version || '';
                this.items = catRes.data?.items || [];
                this.repoErrors = catRes.data?.repo_errors || [];
                syncStoreCatalogUpdates(this.kinds, this.items);
                if (force) {
                    fetchStoreUpdates(true);
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loading = false;
            }
        },
        async addRepository() {
            if (!this.newRepo.name.trim() || !this.newRepo.url.trim()) return;
            this.savingRepo = true;
            try {
                await http.post('/api/dashboard/store/repositories', {
                    name: this.newRepo.name.trim(),
                    url: this.newRepo.url.trim(),
                    priority: 0,
                    enabled: true
                });
                this.newRepo = { name: '', url: '' };
                this.showToast(this.t('common.saved_success'), 'success');
                await this.refreshAll();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingRepo = false;
            }
        },
        async moveRepo(idx, delta) {
            const targetIdx = idx + delta;
            if (targetIdx < 0 || targetIdx >= this.repositories.length) return;
            const cur = this.repositories[idx];
            const other = this.repositories[targetIdx];
            const curPrio = cur.priority || (idx + 1) * 10;
            let otherPrio = other.priority || (targetIdx + 1) * 10;
            if (curPrio === otherPrio) {
                otherPrio = delta < 0 ? curPrio - 1 : curPrio + 1;
            }
            try {
                await Promise.all([
                    http.put(`/api/dashboard/store/repositories/${cur.id}`, {
                        name: cur.name,
                        url: cur.url,
                        priority: otherPrio,
                        enabled: cur.enabled
                    }),
                    http.put(`/api/dashboard/store/repositories/${other.id}`, {
                        name: other.name,
                        url: other.url,
                        priority: curPrio,
                        enabled: other.enabled
                    })
                ]);
                await this.refreshAll();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async toggleRepoEnabled(repo) {
            try {
                await http.put(`/api/dashboard/store/repositories/${repo.id}`, {
                    name: repo.name,
                    url: repo.url,
                    priority: repo.priority,
                    enabled: !repo.enabled
                });
                await this.refreshAll();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async refreshSingleRepo(id) {
            try {
                await http.post(`/api/dashboard/store/repositories/${id}/refresh`);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.refreshAll();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async deleteRepo(id) {
            try {
                await http.delete(`/api/dashboard/store/repositories/${id}`);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.refreshAll();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async installItem(item) {
            this.busyKey = this.itemKey(item);
            try {
                const res = await http.post('/api/dashboard/store/install', {
                    repository_id: item.repository_id,
                    package_id: item.id,
                    kind: item.kind
                });
                const envWarn = res?.data?.env_warning;
                if (envWarn) {
                    this.showToast(this.t('store.installed_env_warning').replace('{msg}', envWarn), 'warning');
                } else {
                    this.showToast(this.t('store.install_success'), 'success');
                }
                if (typeof this.reloadI18n === 'function') {
                    await this.reloadI18n();
                }
                await this.refreshAll(true);
                fetchStoreUpdates(true);
                this.$emit('changed');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.busyKey = '';
            }
        },
        async uninstallItem(item) {
            this.busyKey = this.itemKey(item);
            try {
                await http.post('/api/dashboard/store/uninstall', {
                    package_id: item.id,
                    kind: item.kind
                });
                this.showToast(this.t('store.uninstall_success'), 'success');
                if (typeof this.reloadI18n === 'function') {
                    await this.reloadI18n();
                }
                await this.refreshAll(true);
                fetchStoreUpdates(true);
                this.$emit('changed');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.busyKey = '';
            }
        }
    }
};
</script>
