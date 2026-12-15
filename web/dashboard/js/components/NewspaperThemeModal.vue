<template>
    <transition name="modal">
        <div v-if="show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-xs p-3 sm:p-5">
            <div class="bg-white dark:bg-[#18181c] rounded-xl border border-slate-200 dark:border-white/[0.09] w-full max-w-6xl h-[88vh] flex flex-col overflow-hidden shadow-2xl">
                <!-- Modal Header -->
                <div class="px-5 py-3.5 border-b border-slate-200 dark:border-white/[0.09] flex flex-wrap items-center justify-between gap-3 bg-slate-50/70 dark:bg-[#18181c]/80">
                    <div class="flex items-center gap-2.5">
                        <span class="material-icons text-[#18a058] dark:text-[#63e2b7] text-[20px]">palette</span>
                        <h3 class="text-sm font-semibold text-slate-900 dark:text-white">
                            {{ t('theme.studio_title') }}
                        </h3>
                        <div class="relative group flex items-center">
                            <span class="material-icons text-slate-400 text-[16px] cursor-help hover:text-emerald-500">help_outline</span>
                            <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-64 p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 font-normal">
                                {{ t('theme.studio_hint') }}
                            </div>
                        </div>
                    </div>

                    <div class="flex items-center gap-2">
                        <button
                            v-if="canViewStore"
                            type="button"
                            @click="$emit('open-store')"
                            class="ui-btn-secondary text-xs py-1.5 px-3 text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25"
                        >
                            <span class="material-icons text-[15px]">storefront</span>
                            <span>{{ t('store.button') }}</span>
                        </button>
                        <button
                            v-if="canEdit"
                            type="button"
                            @click="reloadThemes"
                            :disabled="reloading"
                            class="ui-btn-secondary text-xs py-1.5 px-3"
                        >
                            <span class="material-icons text-[15px]" :class="{ 'animate-spin': reloading }">refresh</span>
                            <span>{{ t('theme.reload') }}</span>
                        </button>
                        <button
                            type="button"
                            @click="$emit('close')"
                            class="p-1.5 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded-md hover:bg-slate-200/60 dark:hover:bg-[#28282e]"
                            :title="t('common.close')"
                        >
                            <span class="material-icons text-[18px]">close</span>
                        </button>
                    </div>
                </div>

                <!-- Modal Body -->
                <div class="flex-1 min-h-0 grid grid-cols-1 lg:grid-cols-12">
                    <!-- Left Column: Theme Selector List -->
                    <div class="lg:col-span-3 border-b lg:border-b-0 lg:border-r border-slate-200 dark:border-white/[0.09] overflow-y-auto p-3 space-y-2 max-h-52 lg:max-h-none bg-slate-50/40 dark:bg-[#18181c]/50">
                        <div
                            v-for="th in themes"
                            :key="th.theme_id"
                            @click="selectTheme(th.theme_id)"
                            class="p-3 rounded-lg border cursor-pointer transition-all space-y-1.5"
                            :class="selectedId === th.theme_id
                                ? 'bg-white dark:bg-[#18181c] border-[#18a058] dark:border-[#63e2b7] ring-1 ring-emerald-500/30 shadow-xs'
                                : 'bg-white/70 dark:bg-[#222227] border-slate-200 dark:border-white/[0.09] hover:border-slate-300 dark:hover:border-slate-700'"
                        >
                            <div class="flex items-start justify-between gap-2">
                                <span class="text-xs font-semibold text-slate-900 dark:text-white leading-snug">
                                    {{ t(th.name, th.theme_id) }}
                                </span>
                                <span
                                    v-if="th.is_default"
                                    class="shrink-0 text-[10px] px-1.5 py-0.5 rounded bg-blue-100 text-emerald-700 dark:bg-blue-950/60 dark:text-emerald-300 font-medium"
                                >
                                    {{ t('theme.default_badge') }}
                                </span>
                            </div>

                            <p v-if="hasTranslation(th.description)" class="text-[11px] text-slate-500 dark:text-slate-400 line-clamp-2">
                                {{ t(th.description) }}
                            </p>

                            <div class="flex flex-wrap items-center gap-1.5 pt-0.5">
                                <span
                                    class="text-[10px] px-1.5 py-0.5 rounded border"
                                    :class="th.enabled
                                        ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                        : 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]'"
                                >
                                    {{ th.enabled ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                                </span>
                                <span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-600 dark:text-slate-300">
                                    {{ th.source === 'builtin' ? t('theme.source.builtin') : t('theme.source.external') }}
                                </span>
                            </div>
                        </div>
                    </div>

                    <!-- Right Column: Live Preview & Parameters -->
                    <div class="lg:col-span-9 flex flex-col min-h-0">
                        <!-- Top Toolbar -->
                        <div v-if="selectedTheme" class="px-4 py-2.5 border-b border-slate-200 dark:border-white/[0.09] flex flex-wrap items-center justify-between gap-2 bg-white dark:bg-[#18181c]">
                            <div class="flex items-center gap-2 min-w-0">
                                <span class="text-sm font-semibold text-slate-900 dark:text-white truncate">
                                    {{ t(selectedTheme.name, selectedTheme.theme_id) }}
                                </span>
                                <span class="text-[11px] font-mono text-slate-400">v{{ selectedTheme.version }}</span>
                                <span v-if="selectedTheme.owns_controls" class="text-[10px] px-1.5 py-0.5 rounded bg-indigo-50 text-indigo-700 dark:bg-indigo-950/50 dark:text-indigo-300 border border-indigo-200 dark:border-indigo-900">
                                    {{ t('theme.owns_controls_badge') }}
                                </span>
                            </div>

                            <div class="flex flex-wrap items-center gap-2">
                                <div class="inline-flex rounded-md border border-slate-200 dark:border-white/[0.12] overflow-hidden bg-slate-50 dark:bg-[#101014]/65">
                                    <button
                                        type="button"
                                        @click="viewport = 'desktop'"
                                        class="px-2 py-1 text-xs flex items-center gap-1 transition-colors"
                                        :class="viewport === 'desktop' ? 'bg-slate-900 text-white dark:bg-[#63e2b7] dark:text-[#09130d]' : 'text-slate-600 dark:text-slate-300'"
                                        :title="t('theme.viewport_desktop')"
                                    >
                                        <span class="material-icons text-[14px]">desktop_windows</span>
                                        <span class="hidden sm:inline">{{ t('theme.viewport_desktop') }}</span>
                                    </button>
                                    <button
                                        type="button"
                                        @click="viewport = 'mobile'"
                                        class="px-2 py-1 text-xs flex items-center gap-1 transition-colors"
                                        :class="viewport === 'mobile' ? 'bg-slate-900 text-white dark:bg-[#63e2b7] dark:text-[#09130d]' : 'text-slate-600 dark:text-slate-300'"
                                        :title="t('theme.viewport_mobile')"
                                    >
                                        <span class="material-icons text-[14px]">smartphone</span>
                                        <span class="hidden sm:inline">{{ t('theme.viewport_mobile') }}</span>
                                    </button>
                                </div>

                                <button
                                    type="button"
                                    @click="previewNonce++"
                                    class="ui-btn-secondary text-xs py-1 px-2.5"
                                    :title="t('theme.refresh_preview')"
                                >
                                    <span class="material-icons text-[15px]">refresh</span>
                                </button>

                                <button
                                    v-if="canEdit"
                                    type="button"
                                    @click="toggleEnabled"
                                    :disabled="toggling || selectedTheme.is_default"
                                    class="ui-btn-secondary text-xs py-1 px-2.5"
                                >
                                    {{ selectedTheme.enabled ? t('common.disable') : t('common.enable') }}
                                </button>

                                <button
                                    v-if="canEdit"
                                    type="button"
                                    @click="setDefault"
                                    :disabled="selectedTheme.is_default || settingDefault"
                                    class="ui-btn-primary text-xs py-1 px-3"
                                >
                                    <span class="material-icons text-[14px]">check_circle</span>
                                    <span>{{ selectedTheme.is_default ? t('theme.default_badge') : t('theme.set_default') }}</span>
                                </button>
                            </div>
                        </div>

                        <!-- Live Iframe + Config Fields -->
                        <div class="flex-1 min-h-0 grid grid-cols-1 xl:grid-cols-12">
                            <!-- Live Preview Canvas -->
                            <div class="xl:col-span-8 p-4 bg-slate-100 dark:bg-[#101014]/80 flex flex-col items-center justify-center min-h-[280px] overflow-hidden">
                                <div
                                    class="h-full bg-white rounded-lg border border-slate-200 dark:border-white/[0.09] overflow-hidden shadow-md transition-all duration-200"
                                    :class="viewport === 'mobile' ? 'w-[390px] max-w-full' : 'w-full'"
                                >
                                    <iframe
                                        v-if="previewUrl"
                                        ref="previewFrame"
                                        :src="previewUrl"
                                        @load="pushLiveConfig"
                                        class="w-full h-full border-0 bg-white"
                                    ></iframe>
                                </div>
                            </div>

                            <!-- Config Sidebar -->
                            <div class="xl:col-span-4 border-t xl:border-t-0 xl:border-l border-slate-200 dark:border-white/[0.09] flex flex-col min-h-0 bg-white dark:bg-[#18181c]">
                                <div class="px-4 py-2.5 border-b border-slate-200 dark:border-white/[0.09] flex items-center justify-between">
                                    <span class="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
                                        {{ t('theme.configure') }}
                                    </span>
                                    <span class="text-[11px] text-[#18a058] dark:text-[#63e2b7] font-medium">
                                        {{ t('theme.live_sync') }}
                                    </span>
                                </div>

                                <div class="flex-1 overflow-y-auto p-4 space-y-4">
                                    <div v-if="loadingDetail" class="py-8 text-center text-xs text-slate-400">
                                        {{ t('common.loading') }}
                                    </div>
                                    <div v-else-if="sortedFields.length === 0" class="py-8 text-center text-xs text-slate-400">
                                        {{ t('theme.no_config') }}
                                    </div>
                                    <div v-else v-for="field in sortedFields" :key="field.key" class="flex flex-col gap-1.5">
                                        <div class="flex items-center gap-1.5">
                                            <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">
                                                {{ t(field.description, field.key) }}
                                            </label>
                                            <div v-if="hasTranslation(field.hint)" class="relative group flex items-center">
                                                <span class="material-icons text-slate-400 text-[14px] cursor-help hover:text-emerald-500">help_outline</span>
                                                <div class="absolute right-0 bottom-full mb-1.5 w-52 p-2 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                                    {{ t(field.hint) }}
                                                </div>
                                            </div>
                                        </div>

                                        <CustomSelect
                                            v-if="field.type === 'select'"
                                            :model-value="configForm[field.key]"
                                            :options="field.options || []"
                                            @update:model-value="val => updateField(field.key, val)"
                                        />
                                        <CustomSelect
                                            v-else-if="field.type === 'bool' || field.type === 'boolean'"
                                            :model-value="configForm[field.key]"
                                            :options="[
                                                { label: t('common.true'), value: true },
                                                { label: t('common.false'), value: false }
                                            ]"
                                            @update:model-value="val => updateField(field.key, val)"
                                        />
                                        <div v-else-if="isColorField(field)" class="flex items-center gap-2">
                                            <input
                                                type="color"
                                                :value="normalizeHexColor(configForm[field.key])"
                                                @input="updateField(field.key, $event.target.value)"
                                                class="h-8 w-10 rounded border border-slate-300 dark:border-white/[0.12] bg-transparent cursor-pointer shrink-0 p-0.5"
                                            >
                                            <input
                                                type="text"
                                                :value="configForm[field.key]"
                                                @input="updateField(field.key, $event.target.value)"
                                                class="ui-input text-xs font-mono py-1.5"
                                            >
                                        </div>
                                        <input
                                            v-else-if="field.type === 'int' || field.type === 'number'"
                                            type="number"
                                            :value="configForm[field.key]"
                                            @input="updateField(field.key, $event.target.value)"
                                            class="ui-input text-xs font-mono py-1.5"
                                        >
                                        <input
                                            v-else
                                            type="text"
                                            :value="configForm[field.key]"
                                            @input="updateField(field.key, $event.target.value)"
                                            class="ui-input text-xs py-1.5"
                                        >
                                    </div>
                                </div>

                                <div v-if="canEdit && sortedFields.length > 0" class="p-4 border-t border-slate-200 dark:border-white/[0.09] bg-slate-50/60 dark:bg-[#18181c]/60">
                                    <button
                                        type="button"
                                        @click="saveConfig"
                                        :disabled="savingConfig"
                                        class="ui-btn-primary w-full justify-center text-xs py-2"
                                    >
                                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': savingConfig }">{{ savingConfig ? 'sync' : 'save' }}</span>
                                        <span>{{ savingConfig ? t('common.saving') : t('common.save') }}</span>
                                    </button>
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
import CustomSelect from './CustomSelect.vue';

export default {
    components: { CustomSelect },
    props: {
        show: Boolean,
        themes: { type: Array, default: () => [] },
        canEdit: Boolean,
        canViewStore: Boolean,
        t: { type: Function, required: true }
    },
    inject: {
        showToast: { from: 'showToast' },
        reloadI18n: { from: 'reloadI18n', default: null }
    },
    emits: ['close', 'changed', 'open-store'],
    data() {
        return {
            selectedId: '',
            loadingDetail: false,
            savingConfig: false,
            reloading: false,
            toggling: false,
            settingDefault: false,
            viewport: 'desktop',
            previewNonce: 1,
            fields: [],
            configForm: {}
        };
    },
    computed: {
        selectedTheme() {
            return (this.themes || []).find(th => th.theme_id === this.selectedId) || null;
        },
        sortedFields() {
            return (this.fields || []).slice().sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0));
        },
        previewUrl() {
            if (!this.selectedId) return '';
            return `/?preview_theme=${encodeURIComponent(this.selectedId)}&_r=${this.previewNonce}`;
        }
    },
    watch: {
        show(val) {
            if (val) {
                const def = (this.themes || []).find(th => th.is_default) || (this.themes || [])[0];
                if (def) {
                    this.selectTheme(def.theme_id);
                }
            }
        },
        themes(list) {
            if (this.show && list && list.length > 0 && !list.some(th => th.theme_id === this.selectedId)) {
                const def = list.find(th => th.is_default) || list[0];
                if (def) this.selectTheme(def.theme_id);
            }
        }
    },
    methods: {
        hasTranslation(key) {
            if (!key) return false;
            const v = this.t(key, '');
            return Boolean(v && v !== key);
        },
        isColorField(field) {
            const k = String(field?.key || '').toLowerCase();
            if (field?.type === 'color' || k.endsWith('_color') || k.endsWith('_bg') || k.endsWith('_text')) {
                return true;
            }
            const raw = String(this.configForm[field?.key] || field?.value || '');
            return /^#[0-9a-fA-F]{6}$/.test(raw);
        },
        normalizeHexColor(val) {
            const s = String(val || '').trim();
            return /^#[0-9a-fA-F]{6}$/.test(s) ? s : '#0f172a';
        },
        async selectTheme(themeId) {
            this.selectedId = themeId;
            this.loadingDetail = true;
            try {
                const res = await http.get(`/api/dashboard/frontend-config/themes/${encodeURIComponent(themeId)}`);
                const list = res.data?.config || [];
                this.fields = list;
                const next = {};
                list.forEach(f => {
                    if (f.type === 'bool' || f.type === 'boolean') {
                        next[f.key] = String(f.value ?? f.default_value).toLowerCase() === 'true';
                    } else {
                        next[f.key] = f.value ?? f.default_value ?? '';
                    }
                });
                this.configForm = next;
                this.pushLiveConfig();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loadingDetail = false;
            }
        },
        updateField(key, val) {
            this.configForm = {
                ...this.configForm,
                [key]: val
            };
            this.pushLiveConfig();
        },
        pushLiveConfig() {
            const frame = this.$refs.previewFrame;
            if (!frame || !frame.contentWindow || !this.selectedId) return;
            frame.contentWindow.postMessage({
                type: 'utopia:preview-config',
                theme_id: this.selectedId,
                config: { ...this.configForm }
            }, '*');
        },
        async saveConfig() {
            if (!this.selectedId) return;
            this.savingConfig = true;
            try {
                await http.put(`/api/dashboard/frontend-config/themes/${encodeURIComponent(this.selectedId)}/config`, this.configForm);
                this.showToast(this.t('common.saved_success'), 'success');
                this.$emit('changed');
                this.previewNonce++;
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingConfig = false;
            }
        },
        async reloadThemes() {
            this.reloading = true;
            try {
                await http.post('/api/dashboard/frontend-config/themes/reload');
                if (typeof this.reloadI18n === 'function') {
                    await this.reloadI18n();
                }
                this.showToast(this.t('common.saved_success'), 'success');
                this.$emit('changed');
                if (this.selectedId) {
                    await this.selectTheme(this.selectedId);
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.reloading = false;
            }
        },
        async toggleEnabled() {
            if (!this.selectedTheme) return;
            const action = this.selectedTheme.enabled ? 'disable' : 'enable';
            this.toggling = true;
            try {
                await http.post(`/api/dashboard/frontend-config/themes/${encodeURIComponent(this.selectedTheme.theme_id)}/${action}`);
                this.showToast(this.t('common.saved_success'), 'success');
                this.$emit('changed');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.toggling = false;
            }
        },
        async setDefault() {
            if (!this.selectedTheme) return;
            this.settingDefault = true;
            try {
                await http.post(`/api/dashboard/frontend-config/themes/${encodeURIComponent(this.selectedTheme.theme_id)}/default`);
                this.showToast(this.t('common.saved_success'), 'success');
                this.$emit('changed');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.settingDefault = false;
            }
        }
    }
};
</script>
