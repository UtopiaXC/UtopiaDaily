<template>
    <div class="ui-card">
        <div class="ui-card-header flex-wrap gap-2">
            <div class="flex items-center gap-2">
                <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">schedule</span>
                <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                    {{ t('user_push.schedule_title') }}
                </span>
                <div class="relative group flex items-center">
                    <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                    <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-64 max-w-[calc(100vw-3rem)] p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 font-normal normal-case tracking-normal">
                        {{ t('user_push.schedule_hint').replace('{min}', String(quotas.min_interval_minutes || 0)) }}
                    </div>
                </div>
            </div>
            <span class="text-[11px] font-mono px-2 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-white/[0.12]">
                {{ modelValue.length }} / {{ quotas.max_schedules || 4 }}
            </span>
        </div>

        <div class="p-4 space-y-3">
            <div v-if="modelValue.length === 0" class="text-xs text-slate-400 py-2">
                {{ t('user_push.schedule_empty') }}
            </div>

            <div class="flex flex-wrap gap-2">
                <div
                    v-for="(item, idx) in modelValue"
                    :key="idx"
                    class="inline-flex items-center gap-2 px-2.5 py-1.5 rounded-md border border-slate-200 dark:border-white/[0.12] bg-slate-50/70 dark:bg-[#18181c]/80"
                >
                    <input
                        type="time"
                        :value="item.time_of_day"
                        @input="updateItem(idx, 'time_of_day', $event.target.value)"
                        class="bg-transparent text-xs font-mono font-semibold text-slate-900 dark:text-white focus:outline-none"
                    >
                    <select
                        :value="item.frequency"
                        @change="updateItem(idx, 'frequency', $event.target.value)"
                        class="bg-white dark:bg-[#18181c] border border-slate-200 dark:border-white/[0.12] rounded px-1.5 py-0.5 text-[11px] text-slate-700 dark:text-slate-200 focus:outline-none"
                    >
                        <option value="daily">{{ t('user_push.freq.daily') }}</option>
                        <option value="weekdays">{{ t('user_push.freq.weekdays') }}</option>
                        <option value="weekends">{{ t('user_push.freq.weekends') }}</option>
                    </select>
                    <button
                        type="button"
                        @click="removeItem(idx)"
                        class="text-slate-400 hover:text-rose-500 flex items-center"
                        :title="t('common.delete')"
                    >
                        <span class="material-icons text-[15px]">close</span>
                    </button>
                </div>
            </div>

            <div class="flex flex-wrap items-center gap-2 pt-2 border-t border-slate-200/70 dark:border-white/[0.09]">
                <input
                    v-model="draftTime"
                    type="time"
                    class="ui-input py-1 px-2.5 text-xs font-mono w-32"
                >
                <div class="w-36">
                    <CustomSelect
                        v-model="draftFreq"
                        :options="freqOptions"
                    />
                </div>
                <button
                    type="button"
                    @click="addSchedule"
                    :disabled="atQuota"
                    class="ui-btn-secondary text-xs py-1.5 px-3"
                >
                    <span class="material-icons text-[15px]">add_alarm</span>
                    <span>{{ t('user_push.add_schedule') }}</span>
                </button>
            </div>
        </div>
    </div>
</template>

<script>
import CustomSelect from '../../../components/CustomSelect.vue';

export default {
    components: { CustomSelect },
    props: {
        modelValue: { type: Array, default: () => [] },
        quotas: { type: Object, default: () => ({ max_schedules: 4, min_interval_minutes: 30 }) },
        t: { type: Function, required: true }
    },
    emits: ['update:modelValue', 'error'],
    data() {
        return {
            draftTime: '08:00',
            draftFreq: 'daily'
        };
    },
    computed: {
        atQuota() {
            const max = Number(this.quotas?.max_schedules) || 4;
            return this.modelValue.length >= max;
        },
        freqOptions() {
            return [
                { value: 'daily', label: this.t('user_push.freq.daily') },
                { value: 'weekdays', label: this.t('user_push.freq.weekdays') },
                { value: 'weekends', label: this.t('user_push.freq.weekends') }
            ];
        }
    },
    methods: {
        parseMins(hhmm) {
            const [h, m] = String(hhmm || '').split(':').map(Number);
            if (Number.isNaN(h) || Number.isNaN(m)) return -1;
            return h * 60 + m;
        },
        overlaps(a, b) {
            return a === 'daily' || b === 'daily' || a === b;
        },
        validateInterval(candidateList) {
            const minInt = Number(this.quotas?.min_interval_minutes) || 0;
            if (minInt <= 0) return true;
            for (let i = 0; i < candidateList.length; i++) {
                for (let j = i + 1; j < candidateList.length; j++) {
                    if (!this.overlaps(candidateList[i].frequency, candidateList[j].frequency)) continue;
                    const ma = this.parseMins(candidateList[i].time_of_day);
                    const mb = this.parseMins(candidateList[j].time_of_day);
                    if (ma < 0 || mb < 0) continue;
                    const diff = Math.abs(ma - mb);
                    const circ = Math.min(diff, 1440 - diff);
                    if (circ < minInt) {
                        return false;
                    }
                }
            }
            return true;
        },
        addSchedule() {
            if (this.atQuota) return;
            const time = String(this.draftTime || '').trim();
            if (!time) return;
            const next = [
                ...this.modelValue,
                { time_of_day: time, frequency: this.draftFreq || 'daily' }
            ];
            if (!this.validateInterval(next)) {
                this.$emit('error', this.t('user_push.interval_error').replace('{min}', String(this.quotas?.min_interval_minutes || 30)));
                return;
            }
            this.$emit('update:modelValue', next);
        },
        updateItem(idx, field, val) {
            const next = this.modelValue.map((it, i) => (i === idx ? { ...it, [field]: val } : it));
            if (!this.validateInterval(next)) {
                this.$emit('error', this.t('user_push.interval_error').replace('{min}', String(this.quotas?.min_interval_minutes || 30)));
                return;
            }
            this.$emit('update:modelValue', next);
        },
        removeItem(idx) {
            const next = this.modelValue.slice();
            next.splice(idx, 1);
            this.$emit('update:modelValue', next);
        }
    }
};
</script>
