<template>
    <transition name="modal">
        <div v-if="show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
            <div class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-md p-5 space-y-4">
                <div class="flex items-center justify-between">
                    <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('classification.llm_pull_modal') }}</h3>
                    <button @click="$emit('close')" class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded">
                        <span class="material-icons text-[18px]">close</span>
                    </button>
                </div>

                <div>
                    <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                        {{ t('config.classification.llm_url.desc') }}
                    </label>
                    <input v-model="url" type="text" class="ui-input font-mono text-xs">
                </div>

                <div>
                    <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                        {{ t('classification.llm_pull_custom') }}
                    </label>
                    <input v-model="model" type="text" class="ui-input font-mono text-xs">
                </div>

                <div v-if="presets.length > 0" class="flex flex-wrap gap-1.5">
                    <button
                        v-for="m in presets"
                        :key="m"
                        type="button"
                        @click="model = m"
                        class="px-2 py-0.5 text-[11px] font-mono rounded border transition-colors"
                        :class="model === m
                            ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30'
                            : 'bg-slate-50 text-slate-600 border-slate-200 dark:bg-[#28282e] dark:text-slate-300 dark:border-white/[0.12]'"
                    >
                        {{ m }}
                    </button>
                </div>

                <div
                    v-if="activeJob"
                    class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/70 dark:bg-[#18181c]/80 space-y-2"
                >
                    <div class="flex flex-wrap items-center justify-between gap-2">
                        <div class="flex items-center gap-2 min-w-0">
                            <span class="text-[11px] px-1.5 py-0.5 rounded border font-medium" :class="jobStageBadgeClass(activeJob)">
                                {{ t('classification.job_stage.' + (activeJob.stage || 'resolving'), activeJob.stage || 'resolving') }}
                            </span>
                            <span class="font-mono text-xs font-semibold text-slate-900 dark:text-white truncate">{{ activeJob.target }}</span>
                        </div>
                        <div class="flex items-center gap-2">
                            <span class="text-xs font-mono text-slate-600 dark:text-slate-300">
                                {{ formatJobProgressSummary(activeJob, t) }}
                            </span>
                            <button
                                v-if="canEdit && activeJob.status === 'running'"
                                type="button"
                                @click="$emit('cancel-job', activeJob.id)"
                                class="ui-btn-secondary text-[11px] py-0.5 px-2 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/60"
                            >
                                {{ t('classification.job_cancel') }}
                            </button>
                        </div>
                    </div>
                    <div v-if="activeJob.current_item && activeJob.current_item !== activeJob.target" class="text-[11px] font-mono text-slate-500 dark:text-slate-400 truncate">
                        {{ activeJob.current_item }}
                    </div>
                    <div class="h-1.5 w-full rounded-full bg-slate-200 dark:bg-[#28282e] overflow-hidden">
                        <div
                            v-if="isJobIndeterminate(activeJob)"
                            class="h-full bg-emerald-500 dark:bg-[#63e2b7] dark:bg-emerald-500 rounded-full ui-progress-indeterminate"
                        ></div>
                        <div
                            v-else
                            class="h-full rounded-full transition-all duration-200"
                            :class="jobBarColorClass(activeJob)"
                            :style="{ width: jobBarWidth(activeJob) }"
                        ></div>
                    </div>
                    <div v-if="activeJob.error" class="text-xs font-mono text-rose-600 dark:text-rose-400 break-all">
                        {{ activeJob.error }}
                    </div>
                </div>

                <div class="flex justify-end gap-2 pt-2">
                    <button @click="$emit('close')" class="ui-btn-secondary text-xs">{{ t('common.close') }}</button>
                    <button
                        @click="$emit('pull', { url, model })"
                        :disabled="submitting || !model.trim() || isModelRunning"
                        class="ui-btn-primary text-xs"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': submitting || isModelRunning }">
                            {{ (submitting || isModelRunning) ? 'sync' : 'cloud_download' }}
                        </span>
                        <span>{{ isModelRunning ? t('classification.llm_pulling') : t('classification.llm_pull_btn') }}</span>
                    </button>
                </div>
            </div>
        </div>
    </transition>
</template>

<script>
import {
    isJobIndeterminate,
    jobBarWidth,
    jobBarColorClass,
    jobStageBadgeClass,
    formatJobProgressSummary
} from './jobUtils.js';

export default {
    props: {
        show: Boolean,
        initialUrl: { type: String, default: 'http://127.0.0.1:11434' },
        initialModel: { type: String, default: '' },
        submitting: Boolean,
        canEdit: Boolean,
        presets: { type: Array, default: () => [] },
        activeJob: { type: Object, default: null },
        pullJobs: { type: Array, default: () => [] },
        t: { type: Function, required: true }
    },
    emits: ['close', 'pull', 'cancel-job'],
    data() {
        return {
            url: this.initialUrl,
            model: this.initialModel
        };
    },
    computed: {
        isModelRunning() {
            const target = String(this.model || '').trim();
            if (!target) return false;
            return (this.pullJobs || []).some(j => j.target === target && j.status === 'running');
        }
    },
    watch: {
        show(val) {
            if (val) {
                this.url = this.initialUrl || 'http://127.0.0.1:11434';
                this.model = this.initialModel || '';
            }
        }
    },
    methods: {
        isJobIndeterminate,
        jobBarWidth,
        jobBarColorClass,
        jobStageBadgeClass,
        formatJobProgressSummary
    }
};
</script>
