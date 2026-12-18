<template>
    <div class="relative w-full" ref="container">
        <div class="relative flex items-center">
            <input
                :value="modelValue"
                :type="type"
                :disabled="disabled"
                :placeholder="placeholder"
                :class="inputClass"
                @focus="onFocus"
                @input="onInput($event.target.value)"
                @keydown.enter="onEnter"
                @keydown.escape="open = false"
            >
            <span
                v-if="loading"
                class="material-icons text-[15px] text-slate-400 animate-spin absolute right-2.5 pointer-events-none"
            >sync</span>
        </div>

        <div
            v-if="open && !disabled && filteredItems.length > 0"
            class="absolute left-0 right-0 mt-1 max-h-56 overflow-y-auto rounded-lg border border-slate-200 dark:border-white/[0.12] bg-white dark:bg-[#222227] shadow-lg py-1 z-30"
        >
            <button
                v-for="item in filteredItems"
                :key="item.value"
                type="button"
                @mousedown.prevent="chooseItem(item)"
                class="w-full text-left px-3 py-1.5 hover:bg-slate-100 dark:hover:bg-white/[0.06] flex flex-col gap-0.5 transition-colors"
            >
                <div class="flex items-center justify-between gap-2">
                    <span class="text-xs font-medium text-slate-800 dark:text-slate-100 break-all">{{ item.label }}</span>
                    <span v-if="item.label !== item.value" class="text-[11px] font-mono text-slate-400 shrink-0">{{ item.value }}</span>
                </div>
                <span v-if="item.description" class="text-[11px] text-slate-500 dark:text-slate-400 break-words">{{ item.description }}</span>
            </button>
        </div>
    </div>
</template>

<script>
export default {
    props: {
        modelValue: { type: [String, Number], default: '' },
        suggestions: { type: Array, default: () => [] },
        suggestAction: { type: String, default: '' },
        fieldKey: { type: String, required: true },
        fetchSuggestions: { type: Function, default: null },
        type: { type: String, default: 'text' },
        disabled: { type: Boolean, default: false },
        placeholder: { type: String, default: '' },
        inputClass: { type: String, default: 'ui-input w-full' },
        chooseClears: { type: Boolean, default: false }
    },
    emits: ['update:modelValue', 'choose', 'enter'],
    data() {
        return {
            open: false,
            loading: false,
            dynamicItems: [],
            fetchedOnce: false
        };
    },
    computed: {
        normalizedSuggestions() {
            const seen = new Set();
            const out = [];
            const push = (raw) => {
                if (raw === null || raw === undefined) return;
                let value = '';
                let label = '';
                let description = '';
                if (typeof raw === 'object') {
                    value = String(raw.value ?? raw.label ?? '').trim();
                    label = String(raw.label ?? value).trim();
                    description = String(raw.description ?? '').trim();
                } else {
                    value = String(raw).trim();
                    label = value;
                }
                if (!value || seen.has(value)) return;
                seen.add(value);
                out.push({ value, label, description });
            };
            (this.suggestions || []).forEach(push);
            (this.dynamicItems || []).forEach(push);
            return out;
        },
        filteredItems() {
            const q = String(this.modelValue ?? '').trim().toLowerCase();
            if (!q) return this.normalizedSuggestions;
            return this.normalizedSuggestions.filter(item =>
                item.value.toLowerCase().includes(q) ||
                item.label.toLowerCase().includes(q) ||
                (item.description && item.description.toLowerCase().includes(q))
            );
        }
    },
    methods: {
        async onFocus() {
            if (this.disabled) return;
            this.open = true;
            if (this.suggestAction && this.fetchSuggestions && !this.fetchedOnce && !this.loading) {
                this.loading = true;
                try {
                    const list = await this.fetchSuggestions(this.suggestAction, {
                        field_key: this.fieldKey,
                        query: String(this.modelValue ?? '').trim()
                    });
                    if (Array.isArray(list)) {
                        this.dynamicItems = list;
                    }
                    this.fetchedOnce = true;
                } catch {
                    // ignore non-fatal suggestion fetch error
                } finally {
                    this.loading = false;
                }
            }
        },
        onInput(val) {
            this.$emit('update:modelValue', val);
            if (!this.open) this.open = true;
        },
        onEnter(e) {
            this.$emit('enter', e);
        },
        chooseItem(item) {
            this.$emit('update:modelValue', this.chooseClears ? '' : item.value);
            this.$emit('choose', item.value, item);
            this.open = false;
        },
        handleOutsideClick(e) {
            if (this.$refs.container && !this.$refs.container.contains(e.target)) {
                this.open = false;
            }
        }
    },
    mounted() {
        document.addEventListener('click', this.handleOutsideClick);
    },
    unmounted() {
        document.removeEventListener('click', this.handleOutsideClick);
    }
};
</script>
