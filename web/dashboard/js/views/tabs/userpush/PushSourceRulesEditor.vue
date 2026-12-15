<template>
    <div class="ui-card">
        <div class="ui-card-header flex-wrap gap-2">
            <div class="flex items-center gap-2">
                <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">tune</span>
                <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                    {{ t('user_push.sources') }}
                </span>
                <div class="relative group flex items-center">
                    <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                    <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-64 p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 font-normal normal-case tracking-normal">
                        {{ t('user_push.sources_hint') }}
                    </div>
                </div>
            </div>
            <span class="text-[11px] font-mono text-slate-400">
                {{ modelValue.length }} / {{ scraperModules.length }}
            </span>
        </div>

        <div class="p-4 space-y-2.5">
            <div v-if="scraperModules.length === 0" class="text-xs text-slate-400 py-4 text-center">
                {{ t('common.no_data') }}
            </div>

            <div
                v-for="mod in scraperModules"
                :key="mod.module_id"
                class="rounded-lg border transition-colors"
                :class="isSelected(mod.module_id)
                    ? 'border-blue-300 dark:border-[#63e2b7]/30 bg-emerald-50/30 dark:bg-blue-950/15'
                    : 'border-slate-200 dark:border-white/[0.09] bg-slate-50/40 dark:bg-[#18181c]/60'"
            >
                <div class="px-3.5 py-2.5 flex flex-wrap items-center justify-between gap-2">
                    <label class="inline-flex items-center gap-2.5 cursor-pointer min-w-0">
                        <input
                            type="checkbox"
                            :checked="isSelected(mod.module_id)"
                            @change="toggleSource(mod.module_id, $event.target.checked)"
                            class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                        >
                        <span class="text-sm font-medium text-slate-900 dark:text-white truncate">
                            {{ t(mod.name, mod.module_id) }}
                        </span>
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
                            v-if="isSelected(mod.module_id)"
                            type="button"
                            @click="toggleExpand(mod.module_id)"
                            class="p-1 rounded text-slate-500 hover:bg-slate-200/60 dark:hover:bg-[#28282e] flex items-center gap-0.5 text-xs"
                        >
                            <span>{{ t('user_push.source_detail') }}</span>
                            <span class="material-icons text-[16px]">
                                {{ expanded[mod.module_id] ? 'expand_less' : 'expand_more' }}
                            </span>
                        </button>
                    </div>
                </div>

                <!-- Per-Source Detail Rules -->
                <div
                    v-if="isSelected(mod.module_id) && expanded[mod.module_id]"
                    class="px-3.5 pb-3.5 pt-2.5 border-t border-slate-200/80 dark:border-white/[0.09] space-y-3 bg-white/70 dark:bg-[#222227]"
                >
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 items-end">
                        <div>
                            <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                {{ t('user_push.source_max_items') }}
                            </label>
                            <input
                                type="number"
                                min="0"
                                max="200"
                                :value="ruleFor(mod.module_id).max_items_override || ''"
                                :placeholder="t('frontend_cfg.use_global')"
                                @input="updateRule(mod.module_id, 'max_items_override', Math.max(0, parseInt($event.target.value, 10) || 0))"
                                class="ui-input py-1 text-xs font-mono"
                            >
                        </div>

                        <div>
                            <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                {{ t('user_push.source_lookback') }}
                            </label>
                            <input
                                type="number"
                                min="0"
                                max="720"
                                :value="ruleFor(mod.module_id).lookback_hours_override || ''"
                                :placeholder="t('frontend_cfg.use_global')"
                                @input="updateRule(mod.module_id, 'lookback_hours_override', Math.max(0, parseInt($event.target.value, 10) || 0))"
                                class="ui-input py-1 text-xs font-mono"
                            >
                        </div>

                        <div class="pb-1">
                            <label class="inline-flex items-center gap-2 cursor-pointer">
                                <input
                                    type="checkbox"
                                    :checked="Boolean(ruleFor(mod.module_id).summary_only)"
                                    @change="updateRule(mod.module_id, 'summary_only', $event.target.checked)"
                                    class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                                >
                                <span class="text-xs font-medium text-slate-700 dark:text-slate-300">
                                    {{ t('user_push.summary_only') }}
                                </span>
                            </label>
                        </div>
                    </div>

                    <!-- Classification Tag Filter Linkage -->
                    <SourceClassificationTagFilter
                        :cls-meta="clsMeta(mod.module_id)"
                        :tag-match-mode="ruleFor(mod.module_id).tag_match_mode"
                        :tag-ids="ruleFor(mod.module_id).tag_ids"
                        :t="t"
                        @update:tag-match-mode="val => updateRule(mod.module_id, 'tag_match_mode', val)"
                        @update:tag-ids="val => updateRule(mod.module_id, 'tag_ids', val)"
                    />
                </div>
            </div>
        </div>
    </div>
</template>

<script>
import SourceClassificationTagFilter from '../../../components/SourceClassificationTagFilter.vue';

export default {
    components: { SourceClassificationTagFilter },
    props: {
        modelValue: { type: Array, default: () => [] },
        scraperModules: { type: Array, default: () => [] },
        sourceClassification: { type: Array, default: () => [] },
        t: { type: Function, required: true }
    },
    emits: ['update:modelValue'],
    data() {
        return {
            expanded: {}
        };
    },
    methods: {
        clsMeta(moduleId) {
            return (this.sourceClassification || []).find(m => m.module_id === moduleId) || null;
        },
        ruleFor(moduleId) {
            return (this.modelValue || []).find(r => r.scraper_module_id === moduleId) || {
                scraper_module_id: moduleId,
                max_items_override: 0,
                lookback_hours_override: 0,
                summary_only: false,
                tag_match_mode: 'any',
                tag_ids: []
            };
        },
        isSelected(moduleId) {
            return (this.modelValue || []).some(r => r.scraper_module_id === moduleId);
        },
        toggleExpand(moduleId) {
            this.expanded = {
                ...this.expanded,
                [moduleId]: !this.expanded[moduleId]
            };
        },
        toggleSource(moduleId, checked) {
            if (checked) {
                if (this.isSelected(moduleId)) return;
                this.$emit('update:modelValue', [
                    ...this.modelValue,
                    {
                        scraper_module_id: moduleId,
                        max_items_override: 0,
                        lookback_hours_override: 0,
                        summary_only: false,
                        tag_match_mode: 'any',
                        tag_ids: []
                    }
                ]);
                this.expanded = { ...this.expanded, [moduleId]: true };
            } else {
                this.$emit(
                    'update:modelValue',
                    (this.modelValue || []).filter(r => r.scraper_module_id !== moduleId)
                );
            }
        },
        updateRule(moduleId, field, value) {
            const next = (this.modelValue || []).map(r => (
                r.scraper_module_id === moduleId ? { ...r, [field]: value } : r
            ));
            this.$emit('update:modelValue', next);
        }
    }
};
</script>
