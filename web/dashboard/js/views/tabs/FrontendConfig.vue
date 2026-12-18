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

        <div v-else class="p-0 sm:p-2 md:p-4 space-y-5 overflow-y-auto flex-1">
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
                        <StoreButton
                            v-if="canViewStore"
                            :kinds="['newspaper_theme']"
                            :t="t"
                            @click="storeOpen = true"
                        />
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
                                <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-60 max-w-[calc(100vw-3rem)] p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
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
                                        <span class="text-sm font-medium text-slate-900 dark:text-white break-words">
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
                            <div class="flex flex-wrap items-center justify-between gap-2 pb-2 border-b border-slate-100 dark:border-white/[0.06]">
                                <label class="inline-flex items-start sm:items-center gap-2 cursor-pointer">
                                    <input
                                        type="checkbox"
                                        v-model="mod.override_global"
                                        @change="onToggleOverride(mod)"
                                        :disabled="!canEdit"
                                        class="mt-0.5 sm:mt-0 rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0"
                                    >
                                    <div>
                                        <div class="text-xs font-semibold text-slate-800 dark:text-slate-200">
                                            {{ t('frontend_cfg.override_global') }}
                                        </div>
                                        <div class="text-[11px] text-slate-500 dark:text-slate-400">
                                            {{ t('frontend_cfg.override_global_hint') }}
                                        </div>
                                    </div>
                                </label>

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

                            <div v-if="mod.override_global" class="space-y-3 rounded-lg border border-emerald-200/70 dark:border-[#63e2b7]/20 bg-emerald-50/30 dark:bg-emerald-950/10 p-3">
                                <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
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
                                </div>

                                <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5 pt-1">
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.show_tags" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('config.frontend.show_tags.desc') }}</span>
                                    </label>
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.show_summary" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('config.frontend.show_summary.desc') }}</span>
                                    </label>
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.show_author" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('config.frontend.show_author.desc') }}</span>
                                    </label>
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.use_ai_title" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('config.frontend.use_ai_title.desc') }}</span>
                                    </label>
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.use_translated_title" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('config.frontend.use_translated_title.desc') }}</span>
                                    </label>
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.use_ai_summary" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('config.frontend.use_ai_summary.desc') }}</span>
                                    </label>
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.use_translated_summary" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('config.frontend.use_translated_summary.desc') }}</span>
                                    </label>
                                    <label class="flex items-center gap-2 cursor-pointer text-xs text-slate-700 dark:text-slate-300">
                                        <input type="checkbox" v-model="mod.collapse_long_content" :disabled="!canEdit" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] h-4 w-4 shrink-0">
                                        <span>{{ t('frontend_cfg.collapse_long_content') }}</span>
                                    </label>
                                </div>

                                <div v-if="mod.collapse_long_content" class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
                                    <div>
                                        <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                            {{ t('frontend_cfg.max_content_length') }}
                                        </label>
                                        <input
                                            v-model.number="mod.max_content_length"
                                            type="number"
                                            min="0"
                                            max="20000"
                                            :disabled="!canEdit"
                                            class="ui-input py-1.5 text-xs font-mono"
                                        >
                                    </div>
                                    <div>
                                        <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                            {{ t('frontend_cfg.max_image_count') }}
                                        </label>
                                        <input
                                            v-model.number="mod.max_image_count"
                                            type="number"
                                            min="0"
                                            max="100"
                                            :disabled="!canEdit"
                                            class="ui-input py-1.5 text-xs font-mono"
                                        >
                                    </div>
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
import StoreButton from '../../components/StoreButton.vue';
import SourceClassificationTagFilter from '../../components/SourceClassificationTagFilter.vue';
import AutoSaveStatus from '../../components/AutoSaveStatus.vue';

export default {
    components: { CustomSelect, NewspaperThemeModal, StoreModal, StoreButton, SourceClassificationTagFilter, AutoSaveStatus },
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
                    override_global: Boolean(m.override_global),
                    lookback_days_override: m.lookback_days_override > 0 ? m.lookback_days_override : '',
                    max_items_override: m.max_items_override > 0 ? m.max_items_override : '',
                    show_tags: m.show_tags !== false,
                    show_summary: Boolean(m.show_summary),
                    show_author: m.show_author !== false,
                    use_ai_title: Boolean(m.use_ai_title),
                    use_translated_title: Boolean(m.use_translated_title),
                    use_ai_summary: Boolean(m.use_ai_summary),
                    use_translated_summary: Boolean(m.use_translated_summary),
                    collapse_long_content: Boolean(m.collapse_long_content),
                    max_content_length: typeof m.max_content_length === 'number' ? m.max_content_length : 200,
                    max_image_count: typeof m.max_image_count === 'number' ? m.max_image_count : 3,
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
        globalConfigBool(key, defVal) {
            const c = (this.configs || []).find(item => item.key === key);
            if (!c || c.value === undefined || c.value === '') return defVal;
            return String(c.value).toLowerCase() === 'true';
        },
        globalConfigInt(key, defVal) {
            const c = (this.configs || []).find(item => item.key === key);
            const n = parseInt(c?.value, 10);
            return Number.isFinite(n) && n > 0 ? n : defVal;
        },
        onToggleOverride(mod) {
            if (!mod.override_global) return;
            if (!mod.lookback_days_override) {
                mod.lookback_days_override = this.globalConfigInt('newspaper_lookback_days', 3);
            }
            if (!mod.max_items_override) {
                mod.max_items_override = this.globalConfigInt('newspaper_max_items', 100);
            }
            mod.show_tags = this.globalConfigBool('newspaper_show_tags', true);
            mod.show_summary = this.globalConfigBool('newspaper_show_summary', false);
            mod.show_author = this.globalConfigBool('newspaper_show_author', true);
            mod.use_ai_title = this.globalConfigBool('newspaper_use_ai_title', false);
            mod.use_translated_title = this.globalConfigBool('newspaper_use_translated_title', false);
            mod.use_ai_summary = this.globalConfigBool('newspaper_use_ai_summary', false);
            mod.use_translated_summary = this.globalConfigBool('newspaper_use_translated_summary', false);
            mod.collapse_long_content = this.globalConfigBool('newspaper_collapse_long_content', false);
            mod.max_content_length = this.globalConfigInt('newspaper_max_content_length', 200);
            mod.max_image_count = this.globalConfigInt('newspaper_max_image_count', 3);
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
                override_global: Boolean(m.override_global),
                lookback_days_override: Math.max(0, parseInt(m.lookback_days_override, 10) || 0),
                max_items_override: Math.max(0, parseInt(m.max_items_override, 10) || 0),
                show_tags: m.show_tags !== false,
                show_summary: Boolean(m.show_summary),
                show_author: m.show_author !== false,
                use_ai_title: Boolean(m.use_ai_title),
                use_translated_title: Boolean(m.use_translated_title),
                use_ai_summary: Boolean(m.use_ai_summary),
                use_translated_summary: Boolean(m.use_translated_summary),
                collapse_long_content: Boolean(m.collapse_long_content),
                max_content_length: Math.max(0, parseInt(m.max_content_length, 10) || 0),
                max_image_count: Math.max(0, parseInt(m.max_image_count, 10) || 0),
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
