<template>
    <div class="flex flex-col lg:flex-row gap-5 min-h-[520px]">
        <!-- Left Profile List -->
        <div class="w-full lg:w-72 flex-shrink-0 ui-card flex flex-col">
            <div class="ui-card-header">
                <span class="font-semibold text-slate-700 dark:text-slate-200 text-xs uppercase tracking-wider">
                    {{ t('classification.profiles_list') }}
                </span>
                <button
                    v-if="canEdit"
                    @click="$emit('open-create')"
                    class="ui-btn-primary text-xs py-1 px-2.5"
                >
                    <span class="material-icons text-[14px]">add</span>
                    <span>{{ t('classification.create_profile') }}</span>
                </button>
            </div>

            <div class="flex-1 overflow-y-auto p-2 space-y-1.5">
                <div v-if="profiles.length === 0" class="p-6 text-center text-xs text-slate-400">
                    {{ t('classification.no_profiles') }}
                </div>
                <div
                    v-for="p in profiles"
                    :key="p.id"
                    @click="$emit('select-profile', p)"
                    class="p-3 rounded-md border cursor-pointer transition-colors"
                    :class="profileDraft && profileDraft.id === p.id
                        ? 'bg-emerald-50/70 border-emerald-200 dark:bg-[#63e2b7]/[0.12] dark:border-[#63e2b7]/30'
                        : 'border-transparent hover:bg-slate-50 dark:hover:bg-[#28282e]/50'"
                >
                    <div class="flex items-center justify-between gap-2">
                        <span class="text-sm font-medium text-slate-900 dark:text-white truncate">{{ p.name }}</span>
                        <span
                            v-if="p.is_default"
                            class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30 font-medium flex-shrink-0"
                        >
                            {{ t('classification.profile_default') }}
                        </span>
                    </div>
                    <div class="flex items-center gap-3 mt-1.5 text-[11px] font-mono text-slate-400">
                        <span>{{ (p.groups || []).length }} {{ t('classification.unit_groups') }}</span>
                        <span>{{ countTags(p) }} {{ t('classification.unit_tags') }}</span>
                    </div>
                </div>
            </div>
        </div>

        <!-- Right Profile Editor -->
        <div class="flex-1 ui-card flex flex-col overflow-hidden">
            <div v-if="!profileDraft" class="flex-1 flex flex-col items-center justify-center p-8 text-slate-400 text-xs">
                {{ t('classification.no_profiles') }}
            </div>

            <template v-else>
                <div class="ui-card-header flex-wrap gap-2">
                    <div class="flex items-center gap-2 min-w-0">
                        <span class="font-semibold text-slate-900 dark:text-white text-sm truncate">{{ profileDraft.name }}</span>
                        <span
                            v-if="profileDraft.is_default"
                            class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30 font-medium"
                        >
                            {{ t('classification.profile_default') }}
                        </span>
                    </div>

                    <div v-if="canEdit" class="flex flex-wrap items-center gap-2">
                        <div class="relative">
                            <button
                                type="button"
                                @click="templateMenuOpen = !templateMenuOpen"
                                :disabled="loadingTemplate"
                                class="ui-btn-secondary text-xs py-1 px-2.5"
                            >
                                <span class="material-icons text-[15px]">auto_fix_high</span>
                                <span>{{ t('classification.import_template') }}</span>
                                <span class="material-icons text-[15px]">expand_more</span>
                            </button>
                            <div
                                v-if="templateMenuOpen"
                                class="absolute right-0 mt-1 w-44 rounded-md bg-white dark:bg-[#18181c] border border-slate-200 dark:border-white/[0.12] shadow-lg py-1 z-20"
                            >
                                <button
                                    type="button"
                                    @click="triggerTemplate('zh_CN')"
                                    class="w-full text-left px-3 py-1.5 text-xs text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-[#28282e]"
                                >
                                    {{ t('classification.profile_load_zh') }}
                                </button>
                                <button
                                    type="button"
                                    @click="triggerTemplate('en_US')"
                                    class="w-full text-left px-3 py-1.5 text-xs text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-[#28282e]"
                                >
                                    {{ t('classification.profile_load_en') }}
                                </button>
                            </div>
                        </div>

                        <button
                            v-if="profiles.length > 1"
                            @click="$emit('request-delete')"
                            class="ui-btn-secondary text-xs py-1 px-2.5 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/60"
                        >
                            {{ t('common.delete') }}
                        </button>
                        <button
                            @click="$emit('save-profile')"
                            :disabled="savingProfile"
                            class="ui-btn-primary text-xs py-1.5 px-3"
                        >
                            <span class="material-icons text-[15px]" :class="{ 'animate-spin': savingProfile }">
                                {{ savingProfile ? 'sync' : 'save' }}
                            </span>
                            <span>{{ savingProfile ? t('common.saving') : t('classification.profile_save') }}</span>
                        </button>
                    </div>
                </div>

                <div class="p-4 space-y-4 overflow-y-auto flex-1">
                    <!-- Compact Metadata Bar -->
                    <div class="grid grid-cols-1 md:grid-cols-12 gap-3 items-end">
                        <div class="md:col-span-4">
                            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                                {{ t('classification.profile_name') }}
                            </label>
                            <input v-model="profileDraft.name" type="text" :disabled="!canEdit" class="ui-input py-1.5 text-xs">
                        </div>
                        <div class="md:col-span-5">
                            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                                {{ t('classification.profile_desc') }}
                            </label>
                            <input v-model="profileDraft.description" type="text" :disabled="!canEdit" class="ui-input py-1.5 text-xs">
                        </div>
                        <div class="md:col-span-3 pb-1.5">
                            <label class="inline-flex items-center gap-2 cursor-pointer select-none">
                                <input
                                    type="checkbox"
                                    v-model="profileDraft.is_default"
                                    :disabled="!canEdit"
                                    class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                                >
                                <span class="text-xs font-medium text-slate-700 dark:text-slate-300">
                                    {{ t('classification.profile_set_default') }}
                                </span>
                            </label>
                        </div>
                    </div>

                    <!-- Groups Header -->
                    <div class="flex items-center justify-between pt-3 border-t border-slate-200 dark:border-white/[0.09]">
                        <div class="flex items-center gap-2">
                            <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                                {{ t('classification.groups_title') }}
                            </span>
                            <button
                                v-if="profileDraft.groups.length > 0"
                                type="button"
                                @click="toggleAllGroups"
                                class="text-[11px] text-[#18a058] dark:text-[#63e2b7] hover:underline"
                            >
                                {{ allExpanded ? t('classification.collapse_all') : t('classification.expand_all') }}
                            </button>
                        </div>
                        <button
                            v-if="canEdit"
                            @click="addGroupAndExpand"
                            class="ui-btn-secondary text-xs py-1 px-2.5"
                        >
                            <span class="material-icons text-[14px]">add</span>
                            <span>{{ t('classification.add_group') }}</span>
                        </button>
                    </div>

                    <!-- Collapsible Group Accordions -->
                    <div class="space-y-2.5">
                        <div
                            v-for="(grp, gIdx) in profileDraft.groups"
                            :key="gIdx"
                            class="border border-slate-200 dark:border-white/[0.09] rounded-lg bg-slate-50/40 dark:bg-[#18181c]/60 overflow-hidden"
                        >
                            <div
                                @click="toggleGroup(gIdx)"
                                class="px-3.5 py-2.5 flex items-center justify-between gap-3 cursor-pointer hover:bg-slate-100/70 dark:hover:bg-[#222227]/60 select-none"
                            >
                                <div class="flex items-center gap-2.5 min-w-0">
                                    <span class="material-icons text-slate-400 text-[18px]">
                                        {{ isExpanded(gIdx) ? 'expand_more' : 'chevron_right' }}
                                    </span>
                                    <span class="text-sm font-semibold text-slate-900 dark:text-white truncate">
                                        {{ grp.name || t('classification.unnamed_group') }}
                                    </span>
                                    <span class="text-[10px] px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-white/[0.12] font-medium">
                                        {{ t('classification.mode.' + (grp.selection_mode || 'limit')) }}
                                    </span>
                                    <span class="text-[11px] font-mono text-slate-400">
                                        {{ (grp.tags || []).length }} {{ t('classification.unit_tags') }}
                                    </span>
                                </div>
                                <button
                                    v-if="canEdit"
                                    type="button"
                                    @click.stop="removeGroup(gIdx)"
                                    :title="t('classification.delete_group')"
                                    class="p-1 rounded text-slate-400 hover:text-rose-600 dark:hover:text-rose-400"
                                >
                                    <span class="material-icons text-[16px]">delete_outline</span>
                                </button>
                            </div>

                            <div v-if="isExpanded(gIdx)" class="p-3.5 pt-2 border-t border-slate-200 dark:border-white/[0.09] space-y-3 bg-white/50 dark:bg-[#222227]">
                                <div class="grid grid-cols-1 md:grid-cols-12 gap-3 items-end">
                                    <div class="md:col-span-4">
                                        <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                            {{ t('classification.group_name') }}
                                        </label>
                                        <input v-model="grp.name" type="text" :disabled="!canEdit" class="ui-input py-1.5 text-xs">
                                    </div>
                                    <div class="md:col-span-4">
                                        <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                            {{ t('classification.group_desc') }}
                                        </label>
                                        <input v-model="grp.description" type="text" :disabled="!canEdit" class="ui-input py-1.5 text-xs">
                                    </div>
                                    <div class="md:col-span-2">
                                        <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                            {{ t('classification.selection_mode') }}
                                        </label>
                                        <CustomSelect
                                            v-model="grp.selection_mode"
                                            :disabled="!canEdit"
                                            :options="[
                                                { value: 'single', label: t('classification.mode.single') },
                                                { value: 'limit', label: t('classification.mode.limit') },
                                                { value: 'multi', label: t('classification.mode.multi') }
                                            ]"
                                        />
                                    </div>
                                    <div class="md:col-span-2">
                                        <label class="block text-[11px] font-semibold text-slate-600 dark:text-slate-400 mb-1">
                                            {{ t('classification.max_tags') }}
                                        </label>
                                        <input
                                            v-model.number="grp.max_results"
                                            type="number"
                                            min="1"
                                            :disabled="!canEdit || grp.selection_mode === 'single'"
                                            class="ui-input py-1.5 text-xs font-mono"
                                        >
                                    </div>
                                </div>

                                <!-- Tag Items with Keyword Chips -->
                                <div class="space-y-2 pt-2 border-t border-slate-200/80 dark:border-white/[0.09]">
                                    <div
                                        v-for="(tag, tIdx) in grp.tags"
                                        :key="tIdx"
                                        class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-white dark:bg-[#18181c] space-y-2"
                                    >
                                        <div class="grid grid-cols-1 md:grid-cols-12 gap-2 items-center">
                                            <div class="md:col-span-3">
                                                <input
                                                    v-model="tag.name"
                                                    type="text"
                                                    :disabled="!canEdit"
                                                    :placeholder="t('classification.tag_name')"
                                                    class="ui-input py-1 text-xs font-medium"
                                                >
                                            </div>
                                            <div class="md:col-span-6">
                                                <input
                                                    v-model="tag.description"
                                                    type="text"
                                                    :disabled="!canEdit"
                                                    :placeholder="t('classification.tag_desc')"
                                                    class="ui-input py-1 text-xs"
                                                >
                                            </div>
                                            <div class="md:col-span-2">
                                                <input
                                                    v-model.number="tag.priority"
                                                    type="number"
                                                    :disabled="!canEdit"
                                                    :placeholder="t('classification.tag_priority')"
                                                    class="ui-input py-1 text-xs font-mono"
                                                >
                                            </div>
                                            <div v-if="canEdit" class="md:col-span-1 flex justify-end">
                                                <button
                                                    type="button"
                                                    @click="removeTag(gIdx, tIdx)"
                                                    class="p-1 text-slate-400 hover:text-rose-500 rounded"
                                                >
                                                    <span class="material-icons text-[16px]">close</span>
                                                </button>
                                            </div>
                                        </div>

                                        <div class="flex flex-wrap items-center gap-1.5">
                                            <span class="text-[11px] text-slate-400 mr-1">{{ t('classification.keywords_label') }}</span>
                                            <span
                                                v-for="(kw, kIdx) in parseKeywords(tag)"
                                                :key="kIdx"
                                                class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30"
                                            >
                                                <span>{{ kw }}</span>
                                                <button
                                                    v-if="canEdit"
                                                    type="button"
                                                    @click="removeKeyword(tag, kIdx)"
                                                    class="hover:text-rose-500 flex items-center"
                                                >
                                                    <span class="material-icons text-[12px]">close</span>
                                                </button>
                                            </span>
                                            <input
                                                v-if="canEdit"
                                                v-model="keywordDrafts[kwKey(gIdx, tIdx)]"
                                                @keydown.enter.prevent="addKeyword(tag, kwKey(gIdx, tIdx))"
                                                type="text"
                                                :placeholder="t('classification.keyword_add_placeholder')"
                                                class="px-2 py-0.5 text-[11px] rounded border border-dashed border-slate-300 dark:border-white/[0.12] bg-transparent text-slate-700 dark:text-slate-200 focus:outline-none focus:border-[#18a058] dark:border-[#63e2b7] w-28"
                                            >
                                        </div>
                                    </div>

                                    <button
                                        v-if="canEdit"
                                        type="button"
                                        @click="addTag(gIdx)"
                                        class="ui-btn-secondary text-xs py-1 px-2.5"
                                    >
                                        <span class="material-icons text-[14px]">add</span>
                                        <span>{{ t('classification.add_tag') }}</span>
                                    </button>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </template>
        </div>
    </div>
</template>

<script>
import CustomSelect from '../../../components/CustomSelect.vue';

export default {
    components: { CustomSelect },
    props: {
        profiles: { type: Array, default: () => [] },
        profileDraft: { type: Object, default: null },
        canEdit: Boolean,
        savingProfile: Boolean,
        loadingTemplate: Boolean,
        t: { type: Function, required: true }
    },
    emits: [
        'open-create',
        'select-profile',
        'save-profile',
        'load-template',
        'request-delete'
    ],
    data() {
        return {
            expandedGroups: { 0: true },
            templateMenuOpen: false,
            keywordDrafts: {}
        };
    },
    computed: {
        allExpanded() {
            const len = this.profileDraft?.groups?.length || 0;
            if (len === 0) return false;
            for (let i = 0; i < len; i++) {
                if (!this.expandedGroups[i]) return false;
            }
            return true;
        }
    },
    watch: {
        'profileDraft.id'() {
            this.expandedGroups = { 0: true };
            this.keywordDrafts = {};
            this.templateMenuOpen = false;
        }
    },
    methods: {
        countTags(profile) {
            return (profile?.groups || []).reduce((sum, g) => sum + ((g.tags || []).length), 0);
        },
        isExpanded(idx) {
            return Boolean(this.expandedGroups[idx]);
        },
        toggleGroup(idx) {
            this.expandedGroups = {
                ...this.expandedGroups,
                [idx]: !this.expandedGroups[idx]
            };
        },
        toggleAllGroups() {
            const target = !this.allExpanded;
            const next = {};
            (this.profileDraft?.groups || []).forEach((_, idx) => {
                next[idx] = target;
            });
            this.expandedGroups = next;
        },
        triggerTemplate(locale) {
            this.templateMenuOpen = false;
            this.$emit('load-template', locale);
        },
        addGroupAndExpand() {
            if (!this.profileDraft) return;
            const idx = this.profileDraft.groups.length;
            this.profileDraft.groups.push({
                id: 0,
                name: '',
                description: '',
                selection_mode: 'limit',
                max_results: 2,
                tags: []
            });
            this.expandedGroups = { ...this.expandedGroups, [idx]: true };
        },
        removeGroup(gIdx) {
            if (!this.profileDraft) return;
            this.profileDraft.groups.splice(gIdx, 1);
        },
        addTag(gIdx) {
            const grp = this.profileDraft?.groups?.[gIdx];
            if (!grp) return;
            grp.tags.push({
                id: 0,
                name: '',
                description: '',
                priority: 0,
                keywordsText: ''
            });
        },
        removeTag(gIdx, tIdx) {
            const grp = this.profileDraft?.groups?.[gIdx];
            if (!grp) return;
            grp.tags.splice(tIdx, 1);
        },
        kwKey(gIdx, tIdx) {
            return `${gIdx}:${tIdx}`;
        },
        parseKeywords(tag) {
            return String(tag?.keywordsText || '')
                .split(/[,，\n]/)
                .map(s => s.trim())
                .filter(Boolean);
        },
        addKeyword(tag, key) {
            const val = String(this.keywordDrafts[key] || '').trim();
            if (!val) return;
            const list = this.parseKeywords(tag);
            if (!list.includes(val)) {
                list.push(val);
            }
            tag.keywordsText = list.join(', ');
            this.keywordDrafts[key] = '';
        },
        removeKeyword(tag, kIdx) {
            const list = this.parseKeywords(tag);
            list.splice(kIdx, 1);
            tag.keywordsText = list.join(', ');
        }
    }
};
</script>
