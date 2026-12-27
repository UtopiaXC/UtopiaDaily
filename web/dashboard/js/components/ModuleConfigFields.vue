<template>
    <div :class="gridClass">
        <div
            v-for="field in visibleFields"
            :key="field.key"
            class="flex flex-col gap-1.5"
            :class="field.type === 'array' || hasLinkedOptions(field) ? 'md:col-span-2' : ''"
        >
            <div class="flex items-center gap-1.5">
                <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">
                    {{ t(field.description, field.key) }}
                </label>
                <div v-if="hasTranslation(field.hint)" class="relative group flex items-center">
                    <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                    <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-64 max-w-[calc(100vw-3rem)] p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                        {{ t(field.hint) }}
                    </div>
                </div>
            </div>

            <!-- Array input -->
            <div v-if="field.type === 'array'" class="space-y-2">
                <div class="flex flex-wrap gap-1.5">
                    <span
                        v-for="(item, idx) in (modelValue[field.key] || [])"
                        :key="idx"
                        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded text-xs font-medium bg-emerald-50 text-emerald-700 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 border border-emerald-200 dark:border-[#63e2b7]/30 max-w-full"
                    >
                        <template v-if="field.display_separator && parseChip(field, item).label">
                            <span class="break-all">{{ parseChip(field, item).label }}</span>
                            <span class="text-[11px] font-mono opacity-75">({{ parseChip(field, item).rawVal }})</span>
                        </template>
                        <span v-else class="break-all">{{ item }}</span>
                        <button
                            v-if="!isFieldDisabled(field)"
                            type="button"
                            @click="removeArrayItem(field.key, idx)"
                            class="hover:text-rose-500 flex items-center shrink-0"
                        >
                            <span class="material-icons text-[14px]">close</span>
                        </button>
                    </span>
                </div>
                <div v-if="!isFieldDisabled(field)" class="flex flex-wrap gap-2">
                    <SuggestInput
                        v-if="hasSuggestions(field)"
                        v-model="draftsMap[field.key]"
                        :suggestions="field.suggestions || []"
                        :suggest-action="field.suggest_action || ''"
                        :field-key="field.key"
                        :fetch-suggestions="fetchSuggestions"
                        :placeholder="t('scraper.array_placeholder')"
                        input-class="ui-input w-full py-1.5"
                        class="flex-1 min-w-[140px]"
                        @enter.prevent="addArrayItem(field)"
                        @choose="val => onChooseArraySuggestion(field, val)"
                    />
                    <input
                        v-else
                        v-model="draftsMap[field.key]"
                        @keyup.enter.prevent="addArrayItem(field)"
                        type="text"
                        :placeholder="t('scraper.array_placeholder')"
                        class="ui-input flex-1 min-w-[140px] py-1.5"
                    >
                    <button
                        type="button"
                        @click="addArrayItem(field)"
                        :disabled="Boolean(slotRunning['resolve:' + field.key])"
                        class="ui-btn-secondary py-1.5 px-3 text-xs shrink-0"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': Boolean(slotRunning['resolve:' + field.key]) }">
                            {{ slotRunning['resolve:' + field.key] ? 'sync' : 'add' }}
                        </span>
                        <span>{{ t('common.add') }}</span>
                    </button>
                    <ModuleSlotArea
                        v-if="field.actions && field.actions.length > 0"
                        :items="field.actions"
                        :kind="kind"
                        :module-id="moduleId"
                        :running-map="slotRunning"
                        :run-prefix="field.key + ':'"
                        :frame-heights="slotFrameHeights"
                        :register-frame="registerFrame"
                        compact
                        :t="t"
                        :has-translation="hasTranslation"
                        @trigger="act => $emit('trigger-action', act, field)"
                        @frame-ready="$emit('frame-ready')"
                    />
                </div>
            </div>

            <!-- Select (single) -->
            <CustomSelect
                v-else-if="field.type === 'select'"
                v-model="modelValue[field.key]"
                :options="formatSelectOptions(field)"
                :disabled="isFieldDisabled(field)"
            />

            <!-- Multi-select -->
            <CustomSelect
                v-else-if="field.type === 'multiselect'"
                v-model="modelValue[field.key]"
                :options="formatSelectOptions(field)"
                :multiple="true"
                :filterable="true"
                :clearable="true"
                :placeholder="t('module.multiselect.placeholder', 'Select options')"
                :disabled="isFieldDisabled(field)"
            />

            <!-- Boolean -->
            <CustomSelect
                v-else-if="field.type === 'bool' || field.type === 'boolean'"
                v-model="modelValue[field.key]"
                :options="[
                    { label: t('common.true'), value: true },
                    { label: t('common.false'), value: false }
                ]"
                :disabled="isFieldDisabled(field)"
            />

            <!-- Integer -->
            <input
                v-else-if="field.type === 'int'"
                v-model="modelValue[field.key]"
                type="number"
                :disabled="isFieldDisabled(field)"
                class="ui-input"
            >

            <!-- String / Password (with optional autocomplete suggestions) -->
            <SuggestInput
                v-else-if="!field.secret && field.type !== 'password' && hasSuggestions(field)"
                v-model="modelValue[field.key]"
                :suggestions="field.suggestions || []"
                :suggest-action="field.suggest_action || ''"
                :field-key="field.key"
                :fetch-suggestions="fetchSuggestions"
                :placeholder="getFieldPlaceholder(field)"
                :disabled="isFieldDisabled(field)"
            />
            <input
                v-else
                v-model="modelValue[field.key]"
                :type="field.secret || field.type === 'password' ? 'password' : 'text'"
                :placeholder="getFieldPlaceholder(field)"
                :disabled="isFieldDisabled(field)"
                class="ui-input"
            >

            <!-- Linked Per-Option / Per-Item Cascading Sub-Settings -->
            <div v-if="activeLinkedOptionEntries(field).length > 0" class="mt-1 space-y-2">
                <div
                    v-for="entry in activeLinkedOptionEntries(field)"
                    :key="entry.key"
                    class="rounded-lg border border-slate-200 dark:border-white/[0.1] bg-slate-50/70 dark:bg-[#18181c]/70 overflow-hidden"
                >
                    <button
                        type="button"
                        @click="toggleOptionExpand(field.key, entry.key)"
                        class="w-full px-3 py-2 flex items-center justify-between gap-2 text-left hover:bg-slate-100/80 dark:hover:bg-white/[0.04] transition-colors"
                    >
                        <div class="flex items-center gap-2 min-w-0">
                            <span class="material-icons text-[15px] text-[#18a058] dark:text-[#63e2b7]">tune</span>
                            <span class="text-xs font-semibold text-slate-800 dark:text-slate-200 truncate">
                                {{ formatOptionHeader(field, entry.key) }}
                            </span>
                            <span class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-100/80 dark:bg-[#63e2b7]/15 text-emerald-700 dark:text-[#63e2b7] font-medium shrink-0">
                                {{ t('module.linked.badge', 'Linked Settings') }}
                            </span>
                        </div>
                        <span class="material-icons text-[17px] text-slate-400 shrink-0">
                            {{ isOptionExpanded(field.key, entry.key) ? 'expand_less' : 'expand_more' }}
                        </span>
                    </button>

                    <div
                        v-if="isOptionExpanded(field.key, entry.key)"
                        class="px-3 pb-3 pt-2.5 border-t border-slate-200/80 dark:border-white/[0.08] bg-white/70 dark:bg-[#222227]/60"
                    >
                        <ModuleConfigFields
                            :fields="entry.subFields"
                            :model-value="ensureOptionSubMap(field.key, entry.key, entry.subFields)"
                            :drafts-map="subDraftsFor(field.key, entry.key)"
                            :kind="kind"
                            :module-id="moduleId"
                            :disabled="isFieldDisabled(field)"
                            :slot-running="slotRunning"
                            :slot-frame-heights="slotFrameHeights"
                            :register-frame="registerFrame"
                            :fetch-suggestions="fetchSuggestions"
                            :on-resolve-array="onResolveArray"
                            :t="t"
                            :has-translation="hasTranslation"
                            single-column
                            @trigger-action="(act, sf) => $emit('trigger-action', act, sf)"
                            @frame-ready="$emit('frame-ready')"
                        />
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<script>
import CustomSelect from './CustomSelect.vue';
import SuggestInput from './SuggestInput.vue';
import ModuleSlotArea from './ModuleSlotArea.vue';
import { evaluateFieldCondition, parseSeparatedValue } from '../utils/moduleSlots.js';

export default {
    name: 'ModuleConfigFields',
    components: { CustomSelect, SuggestInput, ModuleSlotArea },
    props: {
        fields: { type: Array, default: () => [] },
        modelValue: { type: Object, required: true },
        draftsMap: { type: Object, default: () => ({}) },
        kind: { type: String, default: 'scraper' },
        moduleId: { type: String, default: '' },
        disabled: { type: Boolean, default: false },
        fieldDisabledFn: { type: Function, default: null },
        placeholderFn: { type: Function, default: null },
        slotRunning: { type: Object, default: () => ({}) },
        slotFrameHeights: { type: Object, default: () => ({}) },
        registerFrame: { type: Function, default: () => {} },
        fetchSuggestions: { type: Function, default: null },
        onResolveArray: { type: Function, default: null },
        t: { type: Function, required: true },
        hasTranslation: { type: Function, required: true },
        singleColumn: { type: Boolean, default: false }
    },
    emits: ['trigger-action', 'frame-ready'],
    data() {
        return {
            expandedOptions: {},
            subDrafts: {}
        };
    },
    computed: {
        gridClass() {
            return this.singleColumn ? 'space-y-3' : 'grid grid-cols-1 md:grid-cols-2 gap-4';
        },
        visibleFields() {
            return (this.fields || [])
                .slice()
                .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0))
                .filter(f => !f.visible_when || evaluateFieldCondition(f.visible_when, this.modelValue));
        }
    },
    methods: {
        isFieldDisabled(field) {
            if (this.disabled) return true;
            return this.fieldDisabledFn ? Boolean(this.fieldDisabledFn(field)) : false;
        },
        getFieldPlaceholder(field) {
            return this.placeholderFn ? (this.placeholderFn(field) || '') : '';
        },
        hasSuggestions(field) {
            return Boolean(field.suggest_action || (Array.isArray(field.suggestions) && field.suggestions.length > 0));
        },
        hasLinkedOptions(field) {
            return (Array.isArray(field.item_configs) && field.item_configs.length > 0) ||
                Boolean(field.option_configs && Object.keys(field.option_configs).length > 0);
        },
        formatSelectOptions(field) {
            return (field.options || []).map(opt => {
                if (typeof opt === 'object' && opt !== null && 'value' in opt) return opt;
                const val = String(opt);
                const trKey = `module.${this.moduleId}.config.${field.key}.option.${val}`;
                const label = this.hasTranslation(trKey) ? this.t(trKey) : val;
                return { value: val, label };
            });
        },
        parseChip(field, item) {
            return parseSeparatedValue(item, field.display_separator || '');
        },
        removeArrayItem(key, idx) {
            if (Array.isArray(this.modelValue[key])) {
                this.modelValue[key].splice(idx, 1);
            }
        },
        async addArrayItem(field) {
            if (this.onResolveArray) {
                await this.onResolveArray(field, this.modelValue, this.draftsMap);
                return;
            }
            const key = field.key;
            const rawInput = String(this.draftsMap[key] || '').trim();
            if (!rawInput) return;
            if (!Array.isArray(this.modelValue[key])) {
                this.modelValue[key] = [];
            }
            if (!this.modelValue[key].includes(rawInput)) {
                this.modelValue[key].push(rawInput);
            }
            this.draftsMap[key] = '';
        },
        async onChooseArraySuggestion(field, val) {
            this.draftsMap[field.key] = val;
            await this.addArrayItem(field);
        },
        activeLinkedOptionEntries(field) {
            if (!this.hasLinkedOptions(field)) return [];
            let activeKeys = [];
            if (field.type === 'array' || field.type === 'multiselect') {
                activeKeys = Array.isArray(this.modelValue[field.key]) ? this.modelValue[field.key] : [];
            } else if (field.type === 'select') {
                const v = String(this.modelValue[field.key] ?? '').trim();
                if (v) activeKeys = [v];
            }
            const seen = new Set();
            const out = [];
            for (const rawKey of activeKeys) {
                const k = String(rawKey || '').trim();
                if (!k || seen.has(k)) continue;
                seen.add(k);
                const subFields = this.mergedSubFields(field, k);
                if (subFields.length > 0) {
                    out.push({ key: k, subFields });
                }
            }
            return out;
        },
        mergedSubFields(field, optionKey) {
            const byKey = new Map();
            const order = [];
            const push = (sf) => {
                if (!sf || !sf.key) return;
                if (!byKey.has(sf.key)) order.push(sf.key);
                byKey.set(sf.key, sf);
            };
            (field.item_configs || []).forEach(push);
            const specific = field.option_configs && field.option_configs[optionKey];
            if (Array.isArray(specific)) {
                specific.forEach(push);
            }
            return order.map(k => byKey.get(k));
        },
        formatOptionHeader(field, optKey) {
            if (field.display_separator) {
                const parsed = parseSeparatedValue(optKey, field.display_separator);
                if (parsed.label) return `${parsed.label} (${parsed.rawVal})`;
            }
            const trKey = `module.${this.moduleId}.config.${field.key}.option.${optKey}`;
            return this.hasTranslation(trKey) ? this.t(trKey) : optKey;
        },
        toggleOptionExpand(fieldKey, optKey) {
            const id = `${fieldKey}::${optKey}`;
            this.expandedOptions = { ...this.expandedOptions, [id]: !this.expandedOptions[id] };
        },
        isOptionExpanded(fieldKey, optKey) {
            return Boolean(this.expandedOptions[`${fieldKey}::${optKey}`]);
        },
        subDraftsFor(fieldKey, optKey) {
            const id = `${fieldKey}::${optKey}`;
            if (!this.subDrafts[id]) {
                this.subDrafts[id] = {};
            }
            return this.subDrafts[id];
        },
        ensureOptionSubMap(fieldKey, optKey, subFields) {
            const mapKey = `${fieldKey}__options`;
            if (!this.modelValue[mapKey] || typeof this.modelValue[mapKey] !== 'object') {
                this.modelValue[mapKey] = {};
            }
            if (!this.modelValue[mapKey][optKey] || typeof this.modelValue[mapKey][optKey] !== 'object') {
                const init = {};
                (subFields || []).forEach(sf => {
                    if (sf.type === 'array' || sf.type === 'multiselect') {
                        init[sf.key] = Array.isArray(sf.value) ? [...sf.value] : [];
                    } else if (sf.type === 'bool' || sf.type === 'boolean') {
                        init[sf.key] = Boolean(sf.value === true || sf.value === 'true');
                    } else {
                        init[sf.key] = sf.value ?? '';
                    }
                });
                this.modelValue[mapKey][optKey] = init;
            }
            return this.modelValue[mapKey][optKey];
        }
    }
};
</script>
