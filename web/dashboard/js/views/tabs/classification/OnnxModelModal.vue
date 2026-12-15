<template>
    <transition name="modal">
        <div v-if="show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
            <div class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-2xl max-h-[85vh] flex flex-col overflow-hidden">
                <div class="px-5 py-3.5 border-b border-slate-200 dark:border-white/[0.09] flex items-center justify-between">
                    <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('classification.onnx_download_btn') }}</h3>
                    <button @click="$emit('close')" class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded">
                        <span class="material-icons text-[18px]">close</span>
                    </button>
                </div>

                <div class="p-5 overflow-y-auto space-y-5 flex-1">
                    <div class="flex flex-col sm:flex-row gap-2">
                        <input
                            v-model="customRepo"
                            type="text"
                            :placeholder="t('classification.onnx_custom_repo')"
                            class="ui-input flex-1 font-mono text-xs"
                        >
                        <button
                            @click="$emit('download', customRepo)"
                            :disabled="submitting || !customRepo.trim() || isRunning(customRepo)"
                            class="ui-btn-primary text-xs py-2 px-3.5 flex-shrink-0"
                        >
                            <span class="material-icons text-[15px]" :class="{ 'animate-spin': submitting || isRunning(customRepo) }">
                                {{ (submitting || isRunning(customRepo)) ? 'sync' : 'download' }}
                            </span>
                            <span>{{ isRunning(customRepo) ? t('classification.onnx_downloading') : t('classification.onnx_download_btn') }}</span>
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
                                <span v-if="activeJob.current_item && activeJob.current_item !== activeJob.target" class="text-[11px] font-mono text-slate-500 dark:text-slate-400 truncate max-w-[180px]">
                                    {{ activeJob.current_item }}
                                </span>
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

                    <div v-for="grp in presets" :key="grp.group" class="space-y-2">
                        <div class="text-xs font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400">
                            {{ t(grp.group, grp.group) }}
                        </div>
                        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                            <div
                                v-for="item in (grp.models || [])"
                                :key="item.hf_repo"
                                class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80 flex flex-col justify-between gap-2.5"
                            >
                                <div>
                                    <div class="flex items-center justify-between gap-2">
                                        <span class="text-xs font-semibold text-slate-900 dark:text-white">{{ item.name }}</span>
                                        <span class="text-[11px] font-mono text-slate-400">{{ item.size_about }}</span>
                                    </div>
                                    <div class="text-[11px] font-mono text-slate-400 mt-0.5 truncate">{{ item.hf_repo }}</div>
                                    <p class="text-xs text-slate-600 dark:text-slate-300 mt-1">{{ t(item.desc, item.desc) }}</p>
                                </div>
                                <div class="flex justify-end">
                                    <button
                                        @click="$emit('download', item.hf_repo)"
                                        :disabled="submitting || isRunning(item.hf_repo)"
                                        class="ui-btn-secondary text-xs py-1 px-2.5 text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25"
                                    >
                                        <span>{{ isRunning(item.hf_repo) ? t('classification.onnx_downloading') : t('classification.onnx_download_btn') }}</span>
                                    </button>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>

                <div class="px-5 py-3 border-t border-slate-200 dark:border-white/[0.09] flex justify-end bg-slate-50/60 dark:bg-[#18181c]/60">
                    <button @click="$emit('close')" class="ui-btn-secondary text-xs">{{ t('common.close') }}</button>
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
        submitting: Boolean,
        canEdit: Boolean,
        presets: { type: Array, default: () => [] },
        activeJob: { type: Object, default: null },
        downloadJobs: { type: Array, default: () => [] },
        t: { type: Function, required: true }
    },
    emits: ['close', 'download', 'cancel-job'],
    data() {
        return {
            customRepo: ''
        };
    },
    watch: {
        show(val) {
            if (val) {
                this.customRepo = '';
            }
        }
    },
    methods: {
        isJobIndeterminate,
        jobBarWidth,
        jobBarColorClass,
        jobStageBadgeClass,
        formatJobProgressSummary,
        isRunning(repoID) {
            const target = String(repoID || '').trim();
            if (!target) return false;
            return (this.downloadJobs || []).some(j => j.target === target && j.status === 'running');
        }
    }
};
</script>
