<template>
    <div v-if="clsMeta?.groups?.length > 0" class="pt-2.5 border-t border-slate-200/70 dark:border-white/[0.09] space-y-2">
        <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-1.5">
                <span class="text-[11px] font-semibold text-slate-600 dark:text-slate-300">
                    {{ t('user_push.tag_filter') }}
                </span>
                <div class="relative group flex items-center">
                    <span class="material-icons text-slate-400 text-[14px] cursor-help hover:text-emerald-500">help_outline</span>
                    <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-56 max-w-[calc(100vw-3rem)] p-2 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                        {{ t('user_push.tag_filter_hint') }}
                    </div>
                </div>
            </div>
            <div class="flex items-center gap-1.5">
                <button
                    type="button"
                    :disabled="disabled"
                    @click="$emit('update:tagMatchMode', 'any')"
                    class="px-2 py-0.5 rounded text-[11px] border font-medium disabled:opacity-50"
                    :class="tagMatchMode !== 'all'
                        ? 'bg-emerald-500 dark:bg-[#63e2b7] text-white border-[#18a058] dark:border-[#63e2b7]'
                        : 'bg-white dark:bg-[#18181c] text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/[0.12]'"
                >
                    {{ t('user_push.tag_match_any') }}
                </button>
                <button
                    type="button"
                    :disabled="disabled"
                    @click="$emit('update:tagMatchMode', 'all')"
                    class="px-2 py-0.5 rounded text-[11px] border font-medium disabled:opacity-50"
                    :class="tagMatchMode === 'all'
                        ? 'bg-emerald-500 dark:bg-[#63e2b7] text-white border-[#18a058] dark:border-[#63e2b7]'
                        : 'bg-white dark:bg-[#18181c] text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/[0.12]'"
                >
                    {{ t('user_push.tag_match_all') }}
                </button>
            </div>
        </div>

        <div v-for="grp in clsMeta.groups" :key="grp.id" class="flex flex-wrap items-center gap-1.5">
            <span class="text-[11px] text-slate-400 mr-1">{{ grp.name }}:</span>
            <button
                v-for="tag in (grp.tags || [])"
                :key="tag.id"
                type="button"
                :disabled="disabled"
                :title="(tag.keywords && tag.keywords.length > 0) ? tag.keywords.join(', ') : ''"
                @click="toggleTag(tag.id)"
                class="px-2 py-0.5 rounded text-[11px] border transition-colors disabled:opacity-60"
                :class="hasTag(tag.id)
                    ? 'bg-emerald-50 text-emerald-700 border-emerald-400 font-semibold dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/40'
                    : 'bg-white dark:bg-[#18181c] text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/[0.12] hover:border-slate-300'"
            >
                {{ tag.name }}
            </button>
        </div>
    </div>
</template>

<script>
export default {
    props: {
        clsMeta: { type: Object, default: null },
        tagMatchMode: { type: String, default: 'any' },
        tagIds: { type: Array, default: () => [] },
        disabled: { type: Boolean, default: false },
        t: { type: Function, required: true }
    },
    emits: ['update:tagMatchMode', 'update:tagIds'],
    methods: {
        hasTag(tagId) {
            return Array.isArray(this.tagIds) && this.tagIds.includes(tagId);
        },
        toggleTag(tagId) {
            const cur = Array.isArray(this.tagIds) ? [...this.tagIds] : [];
            const idx = cur.indexOf(tagId);
            if (idx >= 0) {
                cur.splice(idx, 1);
            } else {
                cur.push(tagId);
            }
            this.$emit('update:tagIds', cur);
        }
    }
};
</script>
