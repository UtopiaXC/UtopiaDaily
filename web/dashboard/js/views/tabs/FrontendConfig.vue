<template>
    <div class="ui-surface flex flex-col h-full">
        <div class="ui-surface-header flex flex-wrap justify-between items-center gap-3">
            <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">{{ t('frontend_cfg.title') }}</h1>
            <div class="flex items-center gap-2">
                <a
                    href="/"
                    target="_blank"
                    class="ui-btn-secondary text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25"
                >
                    <span class="material-icons text-[16px]">open_in_new</span>
                    <span>{{ t('frontend_cfg.open_newspaper') }}</span>
                </a>
                <button @click="fetchAll" class="ui-btn-secondary">
                    <span class="material-icons text-[16px]" :class="{ 'animate-spin': loading }">refresh</span>
                    <span>{{ t('common.refresh') }}</span>
                </button>
            </div>
        </div>

        <div v-if="loading" class="p-12 text-center text-slate-500 dark:text-slate-400 flex-1">
            <span class="material-icons animate-spin text-2xl mb-2 text-[#18a058]">sync</span>
            <p class="text-xs">{{ t('common.loading') }}</p>
        </div>

        <div v-else class="p-5 space-y-5 overflow-y-auto flex-1">
            <!-- Newspaper Theme Summary Card -->
            <div class="ui-card">
                <div class="ui-card-header flex-wrap gap-2">
                    <div class="flex items-center gap-2">
                        <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">palette</span>
                        <span class="font-semibold text-slate-700 dark:text-slate-200 text-xs uppercase tracking-wider">
                            {{ t('frontend_cfg.themes_title') }}
                        </span>
                    </div>
                    <div class="flex items-center gap-2">
                        <button
                            v-if="canViewStore"
                            @click="storeOpen = true"
                            class="ui-btn-secondary text-xs py-1.5 px-3 text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25"
                        >
                            <span class="material-icons text-[15px]">storefront</span>
                            <span>{{ t('store.button') }}</span>
                        </button>
                        <button
                            @click="studioOpen = true"
                            class="ui-btn-primary text-xs py-1.5 px-3"
                        >
                            <span class="material-icons text-[15px]">auto_fix_high</span>
                            <span>{{ t('frontend_cfg.open_studio') }}</span>
                        </button>
                    </div>
                </div>

                <div class="p-4 flex flex-wrap items-center justify-between gap-4">
                    <div v-if="activeThemeSummary" class="space-y-1 min-w-0 flex-1">
                        <div class="flex flex-wrap items-center gap-2">
                            <span class="text-xs font-medium text-slate-500 dark:text-slate-400">
                                {{ t('frontend_cfg.active_theme_label') }}
                            </span>
                            <span class="text-sm font-semibold text-slate-900 dark:text-white">
                                {{ t(activeThemeSummary.name, activeThemeSummary.theme_id) }}
                            </span>
                            <span class="text-[11px] font-mono text-slate-400">v{{ activeThemeSummary.version }}</span>
                            <span class="text-[10px] px-1.5 py-0.5 rounded bg-blue-100 text-emerald-700 dark:bg-blue-950/60 dark:text-emerald-300 font-medium">
                                {{ t('theme.default_badge') }}
                            </span>
                        </div>
                        <p v-if="hasTranslation(activeThemeSummary.description)" class="text-xs text-slate-500 dark:text-slate-400">
                            {{ t(activeThemeSummary.description) }}
                        </p>
                    </div>

                    <div class="text-xs text-slate-500 dark:text-slate-400 font-mono">
                        {{ t('frontend_cfg.enabled_count') }}: {{ enabledThemeCount }} / {{ themes.length }}
                    </div>
                </div>
            </div>

            <!-- General Display Settings -->
            <div class="ui-card">
                <div class="ui-card-header">
                    <span class="font-semibold text-slate-700 dark:text-slate-200 text-xs uppercase tracking-wider">
                        {{ t('frontend_cfg.general_title') }}
                    </span>
                    <AutoSaveStatus v-if="canEdit" :status="generalSaveStatus" :t="t" />
                </div>

                <div v-if="configs.length === 0" class="p-8 text-center text-slate-400 text-sm">
                    {{ t('common.no_data') }}
                </div>

                <div v-else class="p-4 grid grid-cols-1 md:grid-cols-2 gap-5">
                    <div v-for="conf in configs" :key="conf.key" class="flex flex-col gap-1.5">
                        <div class="flex items-center gap-1.5">
                            <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">
                                {{ t(conf.description, conf.key) }}
                            </label>
                            <div v-if="conf.hint" class="relative group flex items-center">
                                <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                                <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-64 p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                    {{ t(conf.hint) }}
                                </div>
                            </div>
                        </div>

                        <CustomSelect
                            v-if="conf.type === 'select' && conf.is_editable && canEdit"
                            v-model="conf.value"
                            :options="formatOptions(conf.options)"
                        />
                        <CustomSelect
                            v-else-if="conf.type === 'boolean' && conf.is_editable && canEdit"
                            v-model="conf.value"
                            :options="[
                                { label: t('common.true'), value: 'true' },
                                { label: t('common.false'), value: 'false' }
                            ]"
                        />
                        <input
                            v-else-if="conf.type === 'int'"
                            v-model="conf.value"
                            type="number"
                            :disabled="!conf.is_editable || !canEdit"
                            class="ui-input"
                        >
                        <input
                            v-else
                            v-model="conf.value"
                            type="text"
                            :disabled="!conf.is_editable || !canEdit"
                            class="ui-input"
                        >
                    </div>
                </div>
            </div>

            <!-- Visible Sources & Overrides -->
            <div class="ui-card">
                <div class="ui-card-header">
                    <span class="font-semibold text-slate-700 dark:text-slate-200 text-xs uppercase tracking-wider block">
                        {{ t('frontend_cfg.modules_title') }}
                    </span>
                    <AutoSaveStatus v-if="canEdit" :status="modulesSaveStatus" :t="t" />
                </div>

                <div class="px-4 py-2.5 border-b border-slate-200 dark:border-white/[0.09] bg-slate-50/40 dark:bg-[#18181c]/60 text-xs text-slate-500 dark:text-slate-400">
                    {{ t('frontend_cfg.modules_desc') }}
                </div>

                <div class="p-4 space-y-2.5">
                    <div v-if="moduleConfigs.length === 0" class="py-8 text-center text-xs text-slate-400">
                        {{ t('common.no_data') }}
                    </div>

                    <div
                        v-for="mod in moduleConfigs"
                        :key="mod.module_id"
                        class="rounded-lg border transition-colors"
                        :class="mod.visible
                            ? 'border-blue-300 dark:border-[#63e2b7]/30 bg-emerald-50/30 dark:bg-blue-950/15'
                            : 'border-slate-200 dark:border-white/[0.09] bg-slate-50/40 dark:bg-[#18181c]/60'"
                    >
                        <div class="px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-2">
                            <label class="inline-flex items-center gap-2.5 cursor-pointer min-w-0">
                                <input
                                    type="checkbox"
                                    v-model="mod.visible"
                                    :disabled="!canEdit"
                                    class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                                >
                                <div class="min-w-0">
                                    <div class="flex items-center gap-2 flex-wrap">
                                        <span class="text-sm font-medium text-slate-900 dark:text-white truncate">
                                            {{ t(mod.module_name, mod.module_id) }}
                                        </span>
                                        <span
                                            v-if="!mod.module_enabled"
                                            class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-500 dark:text-slate-400 border border-slate-200 dark:border-white/[0.12]"
                                        >
                                            {{ t('frontend_cfg.disabled_badge') }}
                                        </span>
                                        <span
                                            v-if="mod.tag_ids && mod.tag_ids.length > 0"
                                            class="text-[10px] px-1.5 py-0.5 rounded bg-blue-100 text-emerald-700 dark:bg-blue-950/50 dark:text-emerald-300 font-mono"
                                        >
                                            {{ mod.tag_ids.length }}
                                        </span>
                                    </div>
                                    <div class="text-[11px] font-mono text-slate-400">{{ mod.module_id }}</div>
                                </div>
                            </label>

                            <div class="flex items-center gap-2">
                                <span
                                    v-if="clsMeta(mod.module_id)?.classification_enabled"
                                    class="text-[10px] px-1.5 py-0.5 rounded border font-medium bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900"
                                >
                                    {{ clsMeta(mod.module_id).profile_name || t('user_push.cls_linked') }}
                                </span>
                                <div v-else class="relative group flex items-center gap-1">
                                    <span class="text-[10px] px-1.5 py-0.5 rounded border font-medium bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]">
                                        {{ t('user_push.cls_disabled') }}
                                    </span>
                                    <span class="material-icons text-slate-400 text-[14px] cursor-help hover:text-emerald-500">help_outline</span>
                                    <div class="absolute right-0 bottom-full mb-1.5 w-56 p-2 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                        {{ t('user_push.cls_disabled_hint') }}
                                    </div>
                                </div>

                                <button
                                    type="button"
                                    @click="toggleExpandSource(mod.module_id)"
                                    class="p-1 rounded text-slate-500 hover:bg-slate-200/60 dark:hover:bg-[#28282e] flex items-center gap-0.5 text-xs"
                                >
                                    <span>{{ t('frontend_cfg.source_detail') }}</span>
                                    <span class="material-icons text-[16px]">
                                        {{ expandedSources[mod.module_id] ? 'expand_less' : 'expand_more' }}
                                    </span>
                                </button>
                            </div>
                        </div>

                        <div
                            v-if="expandedSources[mod.module_id]"
                            class="px-3.5 pb-3.5 pt-2.5 border-t border-slate-200/80 dark:border-white/[0.09] space-y-3 bg-white/70 dark:bg-[#222227]"
                        >
                            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 items-end">
                                <div>
                                    <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                        {{ t('frontend_cfg.col_lookback') }}
                                    </label>
                                    <input
                                        v-model="mod.lookback_days_override"
                                        type="number"
                                        min="0"
                                        :disabled="!canEdit"
                                        :placeholder="t('frontend_cfg.use_global')"
                                        class="ui-input py-1.5 text-xs font-mono"
                                    >
                                </div>

                                <div>
                                    <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                        {{ t('frontend_cfg.col_max_items') }}
                                    </label>
                                    <input
                                        v-model="mod.max_items_override"
                                        type="number"
                                        min="0"
                                        :disabled="!canEdit"
                                        :placeholder="t('frontend_cfg.use_global')"
                                        class="ui-input py-1.5 text-xs font-mono"
                                    >
                                </div>

                                <div class="pb-1">
                                    <label class="inline-flex items-center gap-2 cursor-pointer">
                                        <input
                                            type="checkbox"
                                            v-model="mod.summary_only"
                                            :disabled="!canEdit"
                                            class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                                        >
                                        <span class="text-xs font-medium text-slate-700 dark:text-slate-300">
                                            {{ t('frontend_cfg.source_summary_only') }}
                                        </span>
                                    </label>
                                </div>
                            </div>

                            <SourceClassificationTagFilter
                                :cls-meta="clsMeta(mod.module_id)"
                                :tag-match-mode="mod.tag_match_mode"
                                :tag-ids="mod.tag_ids"
                                :disabled="!canEdit"
                                :t="t"
                                @update:tag-match-mode="val => mod.tag_match_mode = val"
                                @update:tag-ids="val => mod.tag_ids = val"
                            />
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <NewspaperThemeModal
            :show="studioOpen"
            :themes="themes"
            :can-edit="canEdit"
            :can-view-store="canViewStore"
            :t="t"
            @close="studioOpen = false"
            @changed="fetchAll"
            @open-store="storeOpen = true"
        />

        <StoreModal
            :show="storeOpen"
            :kinds="['newspaper_theme']"
            :current-user="currentUser"
            :current-locale="currentLocale"
            :t="t"
            @close="storeOpen = false"
            @changed="fetchAll"
        />
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import CustomSelect from '../../components/CustomSelect.vue';
import NewspaperThemeModal from '../../components/NewspaperThemeModal.vue';
import StoreModal from '../../components/StoreModal.vue';
import SourceClassificationTagFilter from '../../components/SourceClassificationTagFilter.vue';
import AutoSaveStatus from '../../components/AutoSaveStatus.vue';

export default {
    components: { CustomSelect, NewspaperThemeModal, StoreModal, SourceClassificationTagFilter, AutoSaveStatus },
    props: ['t', 'currentUser', 'currentLocale'],
    inject: {
        showToast: { from: 'showToast' },
        reloadI18n: { from: 'reloadI18n', default: null }
    },
    data() {
        return {
            configs: [],
            moduleConfigs: [],
            sourceClassification: [],
            expandedSources: {},
            themes: [],
            loading: false,
            hydrating: false,
            savingGeneral: false,
            savingModules: false,
            generalSaveStatus: 'idle',
            modulesSaveStatus: 'idle',
            generalTimer: null,
            modulesTimer: null,
            studioOpen: false,
            storeOpen: false
        };
    },
    watch: {
        configs: {
            deep: true,
            handler() {
                if (this.hydrating || !this.canEdit) return;
                clearTimeout(this.generalTimer);
                this.generalSaveStatus = 'saving';
                this.generalTimer = setTimeout(() => this.saveGeneral(), 450);
            }
        },
        moduleConfigs: {
            deep: true,
            handler() {
                if (this.hydrating || !this.canEdit) return;
                clearTimeout(this.modulesTimer);
                this.modulesSaveStatus = 'saving';
                this.modulesTimer = setTimeout(() => this.saveModules(), 450);
            }
        }
    },
    computed: {
        activeThemeSummary() {
            return (this.themes || []).find(th => th.is_default) || (this.themes || [])[0] || null;
        },
        enabledThemeCount() {
            return (this.themes || []).filter(th => th.enabled).length;
        },
        canEdit() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('frontend.config.edit');
        },
        canViewStore() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('store.view');
        }
    },
    mounted() {
        this.fetchAll();
    },
    beforeUnmount() {
        clearTimeout(this.generalTimer);
        clearTimeout(this.modulesTimer);
    },
    methods: {
        hasTranslation(key) {
            if (!key) return false;
            const v = this.t(key, '');
            return Boolean(v && v !== key);
        },
        formatOptions(options) {
            return (options || []).map(opt => {
                if (typeof opt === 'object' && opt !== null) {
                    return {
                        value: opt.value,
                        label: opt.label_key ? this.t(opt.label_key, opt.label || opt.value) : (opt.label || opt.value)
                    };
                }
                return { value: opt, label: String(opt) };
            });
        },
        async fetchAll() {
            this.loading = true;
            this.hydrating = true;
            try {
                const [cfgRes, modRes, themeRes] = await Promise.all([
                    http.get('/api/dashboard/frontend-config'),
                    http.get('/api/dashboard/frontend-config/modules'),
                    http.get('/api/dashboard/frontend-config/themes').catch(() => ({ data: [] }))
                ]);
                this.configs = (cfgRes.data || [])
                    .map(c => ({ ...c, value: c.value ?? '' }))
                    .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0));
                const modPayload = modRes.data || {};
                const modList = Array.isArray(modPayload) ? modPayload : (modPayload.modules || []);
                this.sourceClassification = Array.isArray(modPayload.source_classification) ? modPayload.source_classification : [];
                this.moduleConfigs = modList.map(m => ({
                    ...m,
                    lookback_days_override: m.lookback_days_override > 0 ? m.lookback_days_override : '',
                    max_items_override: m.max_items_override > 0 ? m.max_items_override : '',
                    summary_only: Boolean(m.summary_only),
                    tag_match_mode: m.tag_match_mode || 'any',
                    tag_ids: Array.isArray(m.tag_ids) ? m.tag_ids : []
                }));
                this.themes = themeRes.data || [];
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loading = false;
                this.$nextTick(() => { this.hydrating = false; });
            }
        },
        async saveGeneral() {
            const payload = {};
            this.configs.forEach(conf => {
                if (!conf.is_editable) return;
                payload[conf.key] = String(conf.value ?? '');
            });
            this.savingGeneral = true;
            this.generalSaveStatus = 'saving';
            try {
                await http.put('/api/dashboard/frontend-config', { configs: payload });
                this.generalSaveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.generalSaveStatus = 'error';
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingGeneral = false;
            }
        },
        clsMeta(moduleId) {
            return (this.sourceClassification || []).find(m => m.module_id === moduleId) || null;
        },
        toggleExpandSource(moduleId) {
            this.expandedSources = {
                ...this.expandedSources,
                [moduleId]: !this.expandedSources[moduleId]
            };
        },
        async saveModules() {
            const items = this.moduleConfigs.map((m, idx) => ({
                module_id: m.module_id,
                visible: Boolean(m.visible),
                lookback_days_override: Math.max(0, parseInt(m.lookback_days_override, 10) || 0),
                max_items_override: Math.max(0, parseInt(m.max_items_override, 10) || 0),
                summary_only: Boolean(m.summary_only),
                tag_match_mode: m.tag_match_mode === 'all' ? 'all' : 'any',
                tag_ids: Array.isArray(m.tag_ids) ? m.tag_ids : [],
                sort_order: typeof m.sort_order === 'number' ? m.sort_order : idx
            }));
            this.savingModules = true;
            this.modulesSaveStatus = 'saving';
            try {
                await http.put('/api/dashboard/frontend-config/modules', { modules: items });
                this.modulesSaveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.modulesSaveStatus = 'error';
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingModules = false;
            }
        }
    }
};
</script>
