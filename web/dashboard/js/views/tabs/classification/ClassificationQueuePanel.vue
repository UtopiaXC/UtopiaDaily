<template>
    <div class="space-y-4">
        <div class="ui-card p-4 space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-center gap-2.5">
                    <span class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('classification.queue_title') }}</span>
                    <span
                        class="text-[11px] px-2 py-0.5 rounded border font-medium"
                        :class="workerStateBadgeClass"
                    >
                        {{ t('classification.queue_state.' + (queueStatus.worker_state || 'idle'), queueStatus.worker_state || 'idle') }}
                    </span>
                </div>

                <div v-if="canEdit" class="flex flex-wrap items-center gap-2">
                    <button
                        @click="$emit('enqueue-untagged')"
                        :disabled="queueBusy"
                        class="ui-btn-primary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]">playlist_add</span>
                        <span>{{ t('classification.queue_enqueue_untagged') }}</span>
                    </button>
                    <button
                        @click="$emit('toggle-pause')"
                        :disabled="queueBusy"
                        class="ui-btn-secondary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]">
                            {{ queueStatus.paused ? 'play_arrow' : 'pause' }}
                        </span>
                        <span>{{ queueStatus.paused ? t('classification.queue_resume') : t('classification.queue_pause') }}</span>
                    </button>
                    <button
                        @click="$emit('bulk-action', 'retry-failed')"
                        :disabled="queueBusy || !queueStatus.stats?.failed"
                        class="ui-btn-secondary text-xs py-1.5 px-3"
                    >
                        <span>{{ t('classification.queue_retry_failed') }}</span>
                    </button>
                    <button
                        @click="$emit('bulk-action', 'clear-finished')"
                        :disabled="queueBusy"
                        class="ui-btn-secondary text-xs py-1.5 px-3"
                    >
                        <span>{{ t('classification.queue_clear_finished') }}</span>
                    </button>
                    <button
                        @click="$emit('bulk-action', 'cancel-pending')"
                        :disabled="queueBusy || (!queueStatus.stats?.pending && !queueStatus.stats?.batch_waiting)"
                        class="ui-btn-secondary text-xs py-1.5 px-3 text-rose-600 dark:text-rose-400"
                    >
                        <span>{{ t('classification.queue_cancel_pending') }}</span>
                    </button>
                </div>
            </div>

            <div class="grid grid-cols-2 sm:grid-cols-4 lg:grid-cols-8 gap-2.5">
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_pending') }}</div>
                    <div class="text-lg font-semibold font-mono text-slate-900 dark:text-white">{{ queueStatus.stats?.pending || 0 }}</div>
                </div>
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_batch_waiting') }}</div>
                    <div class="text-lg font-semibold font-mono text-amber-600 dark:text-amber-400">{{ queueStatus.stats?.batch_waiting || 0 }}</div>
                </div>
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_batching') }}</div>
                    <div class="text-lg font-semibold font-mono text-indigo-600 dark:text-indigo-400">{{ queueStatus.stats?.batching || 0 }}</div>
                </div>
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_running') }}</div>
                    <div class="text-lg font-semibold font-mono text-[#18a058] dark:text-[#63e2b7]">{{ queueStatus.stats?.running || 0 }}</div>
                </div>
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_completed') }}</div>
                    <div class="text-lg font-semibold font-mono text-[#18a058] dark:text-[#63e2b7]">{{ queueStatus.stats?.completed || 0 }}</div>
                </div>
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_failed') }}</div>
                    <div class="text-lg font-semibold font-mono text-rose-600 dark:text-rose-400">{{ queueStatus.stats?.failed || 0 }}</div>
                </div>
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_skipped') }}</div>
                    <div class="text-lg font-semibold font-mono text-slate-600 dark:text-slate-300">{{ queueStatus.stats?.skipped || 0 }}</div>
                </div>
                <div class="p-3 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                    <div class="text-[11px] text-slate-500">{{ t('classification.queue_cancelled') }}</div>
                    <div class="text-lg font-semibold font-mono text-slate-500">{{ queueStatus.stats?.cancelled || 0 }}</div>
                </div>
            </div>
        </div>

        <div class="ui-card overflow-hidden">
            <div class="px-4 py-2.5 border-b border-slate-200 dark:border-white/[0.09] flex flex-wrap gap-2 bg-slate-50/70 dark:bg-[#18181c]">
                <button
                    v-for="st in queueStatusFilters"
                    :key="st.value"
                    @click="$emit('change-filter', st.value)"
                    class="px-2.5 py-1 rounded text-xs font-medium border transition-colors"
                    :class="queueFilter === st.value
                        ? 'bg-slate-900 text-white border-slate-900 dark:bg-[#63e2b7] dark:text-[#09130d] dark:border-[#63e2b7]'
                        : 'bg-white dark:bg-[#18181c] text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/[0.12] hover:bg-slate-50 dark:hover:bg-[#28282e]'"
                >
                    {{ st.label }}
                </button>
            </div>

            <div class="overflow-x-auto">
                <table class="hidden md:table min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
                    <thead class="bg-slate-50 dark:bg-[#18181c]/95 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                        <tr>
                            <th class="px-4 py-2.5 text-left font-semibold">{{ t('classification.queue_col_article') }}</th>
                            <th class="px-4 py-2.5 text-left font-semibold w-28">{{ t('classification.queue_col_status') }}</th>
                            <th class="px-4 py-2.5 text-left font-semibold w-52">{{ t('classification.queue_col_engine') }}</th>
                            <th class="px-4 py-2.5 text-left font-semibold w-40">{{ t('classification.queue_col_time') }}</th>
                            <th class="px-4 py-2.5 text-right font-semibold w-36">{{ t('common.actions') }}</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                        <tr v-if="queueTasks.length === 0">
                            <td colspan="5" class="px-4 py-8 text-center text-xs text-slate-400">
                                {{ t('classification.no_tasks') }}
                            </td>
                        </tr>
                        <tr v-for="task in queueTasks" :key="task.id" class="hover:bg-slate-50/70 dark:hover:bg-[#28282e]/40">
                            <td class="px-4 py-3 max-w-md">
                                <button
                                    type="button"
                                    @click="$emit('open-detail', task.id)"
                                    class="text-left font-medium text-slate-900 dark:text-white hover:text-[#18a058] dark:hover:text-[#63e2b7] transition-colors truncate block w-full"
                                >
                                    {{ plainText(task.article_title) || `#${task.result_id}` }}
                                </button>
                                <div class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5">
                                    {{ task.article_source || (task.module_name_key ? t(task.module_name_key, task.module_id) : task.module_id) }}
                                </div>
                                <div v-if="task.error_message" class="text-xs text-rose-600 dark:text-rose-400 mt-1 break-all line-clamp-2">
                                    {{ task.error_message }}
                                </div>
                            </td>
                            <td class="px-4 py-3">
                                <span class="text-[11px] px-2 py-0.5 rounded border font-medium" :class="taskStatusClass(task.status)">
                                    {{ t('classification.queue_' + task.status, task.status) }}
                                </span>
                            </td>
                            <td class="px-4 py-3 text-xs text-slate-600 dark:text-slate-300">
                                <div class="font-mono">{{ task.provider || '-' }} <span v-if="task.model_name">/ {{ task.model_name }}</span></div>
                                <div class="text-[11px] text-slate-400 mt-0.5">{{ t('classification.unit_tags') }}: {{ task.assigned_tags_count || 0 }}</div>
                            </td>
                            <td class="px-4 py-3 text-xs font-mono text-slate-500 dark:text-slate-400 whitespace-nowrap">
                                {{ formatDateTime(task.finished_at || task.started_at || task.created_at) }}
                            </td>
                            <td class="px-4 py-3 text-right whitespace-nowrap">
                                <div class="inline-flex items-center gap-1.5">
                                    <button
                                        type="button"
                                        @click="$emit('open-detail', task.id)"
                                        class="ui-btn-secondary text-xs py-1 px-2 text-slate-700 dark:text-slate-200"
                                    >
                                        {{ t('classification.queue_details') }}
                                    </button>
                                    <button
                                        v-if="canEdit && (task.status === 'pending' || task.status === 'batch_waiting')"
                                        @click="$emit('cancel-task', task.id)"
                                        class="ui-btn-secondary text-xs py-1 px-2 text-rose-600 dark:text-rose-400"
                                    >
                                        {{ t('classification.queue_cancel') }}
                                    </button>
                                    <button
                                        v-else-if="canEdit && (task.status === 'failed' || task.status === 'cancelled' || task.status === 'skipped')"
                                        @click="$emit('retry-task', task.id)"
                                        class="ui-btn-secondary text-xs py-1 px-2 text-[#18a058] dark:text-[#63e2b7]"
                                    >
                                        {{ t('classification.queue_retry') }}
                                    </button>
                                </div>
                            </td>
                        </tr>
                    </tbody>
                </table>

                <div class="md:hidden divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                    <div v-if="queueTasks.length === 0" class="px-4 py-8 text-center text-xs text-slate-400">
                        {{ t('classification.no_tasks') }}
                    </div>
                    <div v-for="task in queueTasks" :key="'mq-' + task.id" class="p-3.5 space-y-2 text-xs">
                        <div class="flex items-start justify-between gap-2">
                            <button
                                type="button"
                                @click="$emit('open-detail', task.id)"
                                class="text-left font-semibold text-sm text-slate-900 dark:text-white hover:text-[#18a058] break-words flex-1 min-w-0"
                            >
                                {{ plainText(task.article_title) || `#${task.result_id}` }}
                            </button>
                            <span class="text-[10px] px-2 py-0.5 rounded border font-medium shrink-0" :class="taskStatusClass(task.status)">
                                {{ t('classification.queue_' + task.status, task.status) }}
                            </span>
                        </div>
                        <div class="flex flex-wrap items-center justify-between gap-1 text-[11px] text-slate-500 dark:text-slate-400">
                            <span>{{ task.article_source || (task.module_name_key ? t(task.module_name_key, task.module_id) : task.module_id) }}</span>
                            <span class="font-mono">{{ task.provider || '-' }}<template v-if="task.model_name"> / {{ task.model_name }}</template></span>
                        </div>
                        <div v-if="task.error_message" class="text-xs text-rose-600 dark:text-rose-400 break-all">{{ task.error_message }}</div>
                        <div class="flex items-center justify-between gap-2 pt-1">
                            <span class="text-[11px] font-mono text-slate-400">{{ formatDateTime(task.finished_at || task.started_at || task.created_at) }}</span>
                            <div class="inline-flex items-center gap-1.5">
                                <button type="button" @click="$emit('open-detail', task.id)" class="ui-btn-secondary text-xs py-1 px-2">
                                    {{ t('classification.queue_details') }}
                                </button>
                                <button
                                    v-if="canEdit && (task.status === 'pending' || task.status === 'batch_waiting')"
                                    @click="$emit('cancel-task', task.id)"
                                    class="ui-btn-secondary text-xs py-1 px-2 text-rose-600 dark:text-rose-400"
                                >
                                    {{ t('classification.queue_cancel') }}
                                </button>
                                <button
                                    v-else-if="canEdit && (task.status === 'failed' || task.status === 'cancelled' || task.status === 'skipped')"
                                    @click="$emit('retry-task', task.id)"
                                    class="ui-btn-secondary text-xs py-1 px-2 text-[#18a058] dark:text-[#63e2b7]"
                                >
                                    {{ t('classification.queue_retry') }}
                                </button>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <div v-if="queueTotalPages > 1" class="px-4 py-3 border-t border-slate-200 dark:border-white/[0.09] flex items-center justify-between text-xs text-slate-500">
                <span>{{ t('common.page_info').replace('{page}', String(queuePage)).replace('{total}', String(queueTotalPages)) }}</span>
                <div class="flex gap-2">
                    <button @click="$emit('change-page', queuePage - 1)" :disabled="queuePage <= 1" class="ui-btn-secondary text-xs py-1 px-2.5">
                        {{ t('common.prev') }}
                    </button>
                    <button @click="$emit('change-page', queuePage + 1)" :disabled="queuePage >= queueTotalPages" class="ui-btn-secondary text-xs py-1 px-2.5">
                        {{ t('common.next') }}
                    </button>
                </div>
            </div>
        </div>
    </div>
</template>

<script>
import { stripMarkdownPlain } from '../../../utils/markdown.js';
import { formatDateTime } from './jobUtils.js';

export default {
    props: {
        queueStatus: { type: Object, default: () => ({ stats: {} }) },
        queueTasks: { type: Array, default: () => [] },
        queuePage: { type: Number, default: 1 },
        queuePageSize: { type: Number, default: 20 },
        queueTotal: { type: Number, default: 0 },
        queueFilter: { type: String, default: 'all' },
        queueBusy: Boolean,
        canEdit: Boolean,
        t: { type: Function, required: true }
    },
    emits: [
        'enqueue-untagged',
        'toggle-pause',
        'bulk-action',
        'change-filter',
        'change-page',
        'open-detail',
        'cancel-task',
        'retry-task'
    ],
    computed: {
        queueTotalPages() {
            return Math.max(1, Math.ceil((this.queueTotal || 0) / this.queuePageSize));
        },
        workerStateBadgeClass() {
            const st = this.queueStatus?.worker_state || 'idle';
            if (st === 'running') {
                return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30';
            }
            if (st === 'paused') {
                return 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-300 dark:border-amber-900';
            }
            return 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-[#28282e] dark:text-slate-300 dark:border-white/[0.12]';
        },
        queueStatusFilters() {
            return [
                { value: 'all', label: this.t('common.all') },
                { value: 'pending', label: this.t('classification.queue_pending') },
                { value: 'batch_waiting', label: this.t('classification.queue_batch_waiting') },
                { value: 'batching', label: this.t('classification.queue_batching') },
                { value: 'running', label: this.t('classification.queue_running') },
                { value: 'completed', label: this.t('classification.queue_completed') },
                { value: 'failed', label: this.t('classification.queue_failed') },
                { value: 'skipped', label: this.t('classification.queue_skipped') },
                { value: 'cancelled', label: this.t('classification.queue_cancelled') }
            ];
        }
    },
    methods: {
        plainText: stripMarkdownPlain,
        formatDateTime,
        taskStatusClass(status) {
            switch (status) {
                case 'completed':
                    return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900';
                case 'running':
                    return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30';
                case 'batching':
                    return 'bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/40 dark:text-indigo-300 dark:border-indigo-900';
                case 'batch_waiting':
                case 'pending':
                    return 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-300 dark:border-amber-900';
                case 'failed':
                    return 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900';
                default:
                    return 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-[#28282e] dark:text-slate-300 dark:border-white/[0.12]';
            }
        }
    }
};
</script>
