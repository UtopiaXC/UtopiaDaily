<template>
    <transition name="modal">
        <div v-if="show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
            <div class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-lg flex flex-col max-h-[85vh] overflow-hidden">
                <div class="px-5 py-3.5 border-b border-slate-200 dark:border-white/[0.09] flex items-center justify-between">
                    <h3 class="text-sm font-semibold text-slate-900 dark:text-white">
                        {{ title || t('theme.configure') }}
                    </h3>
                    <button @click="$emit('close')" class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded">
                        <span class="material-icons text-[18px]">close</span>
                    </button>
                </div>

                <div class="p-5 overflow-y-auto space-y-4 flex-1">
                    <div v-if="!fields || fields.length === 0" class="py-6 text-center text-xs text-slate-400">
                        {{ t('theme.no_config') }}
                    </div>
                    <div v-for="field in sortedFields" :key="field.key" class="flex flex-col gap-1.5">
                        <div class="flex items-center gap-1.5">
                            <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">
                                {{ t(field.description, field.key) }}
                            </label>
                            <div v-if="hasTranslation(field.hint)" class="relative group flex items-center">
                                <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                                <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-60 max-w-[calc(100vw-3rem)] p-2 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                    {{ t(field.hint) }}
                                </div>
                            </div>
                        </div>

                        <CustomSelect
                            v-if="field.type === 'select'"
                            v-model="form[field.key]"
                            :options="field.options || []"
                        />
                        <CustomSelect
                            v-else-if="field.type === 'bool' || field.type === 'boolean'"
                            v-model="form[field.key]"
                            :options="[
                                { label: t('common.true'), value: true },
                                { label: t('common.false'), value: false }
                            ]"
                        />
                        <input
                            v-else-if="field.type === 'int'"
                            v-model="form[field.key]"
                            type="number"
                            class="ui-input"
                        >
                        <input
                            v-else
                            v-model="form[field.key]"
                            type="text"
                            class="ui-input"
                        >
                    </div>
                </div>

                <div class="px-5 py-3 border-t border-slate-200 dark:border-white/[0.09] flex justify-end gap-2 bg-slate-50/60 dark:bg-[#18181c]/60">
                    <button @click="$emit('close')" class="ui-btn-secondary text-xs">{{ t('common.cancel') }}</button>
                    <button
                        v-if="fields && fields.length > 0"
                        @click="submit"
                        :disabled="saving"
                        class="ui-btn-primary text-xs"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': saving }">{{ saving ? 'sync' : 'save' }}</span>
                        <span>{{ saving ? t('common.saving') : t('common.save') }}</span>
                    </button>
                </div>
            </div>
        </div>
    </transition>
</template>

<script>
import CustomSelect from './CustomSelect.vue';

export default {
    components: { CustomSelect },
    props: {
        show: Boolean,
        title: String,
        fields: { type: Array, default: () => [] },
        saving: Boolean,
        t: { type: Function, required: true }
    },
    emits: ['close', 'save'],
    data() {
        return {
            form: {}
        };
    },
    computed: {
        sortedFields() {
            return (this.fields || []).slice().sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0));
        }
    },
    watch: {
        show(val) {
            if (val) {
                this.initForm();
            }
        },
        fields() {
            if (this.show) {
                this.initForm();
            }
        }
    },
    methods: {
        initForm() {
            const next = {};
            (this.fields || []).forEach(f => {
                if (f.type === 'bool' || f.type === 'boolean') {
                    next[f.key] = Boolean(f.value === true || f.value === 'true');
                } else {
                    next[f.key] = f.value ?? '';
                }
            });
            this.form = next;
        },
        hasTranslation(key) {
            if (!key) return false;
            const v = this.t(key, '');
            return Boolean(v && v !== key);
        },
        submit() {
            this.$emit('save', { ...this.form });
        }
    }
};
</script>
