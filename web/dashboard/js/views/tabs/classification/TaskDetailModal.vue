<template>
    <transition name="modal">
        <div v-if="show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
            <div class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-3xl max-h-[90vh] flex flex-col overflow-hidden">
                <div class="px-5 py-3.5 border-b border-slate-200 dark:border-white/[0.09] flex items-center justify-between gap-3">
                    <div class="flex items-center gap-2.5 min-w-0">
                        <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('classification.task_detail_title') }}</h3>
                        <span
                            v-if="task"
                            class="text-[11px] px-2 py-0.5 rounded border font-medium"
                            :class="taskStatusClass(task.status)"
                        >
                            {{ t('classification.queue_' + task.status, task.status) }}
                        </span>
                    </div>
                    <button @click="$emit('close')" class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded">
                        <span class="material-icons text-[18px]">close</span>
                    </button>
                </div>

                <div v-if="loading" class="p-12 text-center text-slate-400 text-xs flex-1">
                    <span class="material-icons animate-spin text-2xl text-[#18a058] mb-2 block">sync</span>
                    <span>{{ t('common.loading') }}</span>
                </div>

                <div v-else-if="task" class="p-5 overflow-y-auto space-y-5 flex-1">
                    <div>
                        <h2 class="text-base font-semibold text-slate-900 dark:text-white leading-snug">
                            {{ plainText(task.article?.title || task.article_title) || `#${task.result_id}` }}
                        </h2>
                        <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 dark:text-slate-400 mt-1.5">
                            <span>{{ task.article?.source || task.article_source || '-' }}</span>
                            <span class="font-mono">{{ task.module_id }}</span>
                            <span v-if="task.article?.author">{{ task.article.author }}</span>
                            <a
                                v-if="safeUrl(task.article?.from_url)"
                                :href="safeUrl(task.article.from_url)"
                                target="_blank"
                                rel="noopener noreferrer"
                                class="inline-flex items-center gap-1 text-[#18a058] dark:text-[#63e2b7] hover:underline"
                            >
                                <span>{{ t('data.open_original') }}</span>
                                <span class="material-icons text-[13px]">open_in_new</span>
                            </a>
                        </div>
                    </div>

                    <div class="space-y-2">
                        <div class="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
                            {{ t('classification.task_detail_meta') }}
                        </div>
                        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5 text-xs">
                            <div class="p-2.5 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                                <span class="text-slate-400 block text-[11px]">{{ t('classification.task_detail_id') }}</span>
                                <span class="font-mono font-semibold text-slate-800 dark:text-slate-200">#{{ task.id }}</span>
                            </div>
                            <div class="p-2.5 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                                <span class="text-slate-400 block text-[11px]">{{ t('classification.queue_col_engine') }}</span>
                                <span class="font-mono font-semibold text-slate-800 dark:text-slate-200 break-all">
                                    {{ task.provider || '-' }}<template v-if="task.model_name"> / {{ task.model_name }}</template>
                                </span>
                            </div>
                            <div class="p-2.5 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                                <span class="text-slate-400 block text-[11px]">{{ t('classification.task_detail_attempts') }}</span>
                                <span class="font-mono font-semibold text-slate-800 dark:text-slate-200">{{ task.attempts || 0 }}</span>
                            </div>
                            <div class="p-2.5 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                                <span class="text-slate-400 block text-[11px]">{{ t('classification.task_detail_source') }}</span>
                                <span class="font-mono font-semibold text-slate-800 dark:text-slate-200 truncate block">{{ task.module_id || '-' }}</span>
                            </div>
                            <div class="p-2.5 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80 sm:col-span-2">
                                <span class="text-slate-400 block text-[11px]">{{ t('classification.task_detail_created') }}</span>
                                <span class="font-mono text-slate-700 dark:text-slate-300">{{ formatDateTime(task.created_at) }}</span>
                            </div>
                            <div class="p-2.5 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                                <span class="text-slate-400 block text-[11px]">{{ t('classification.task_detail_started') }}</span>
                                <span class="font-mono text-slate-700 dark:text-slate-300">{{ formatDateTime(task.started_at) }}</span>
                            </div>
                            <div class="p-2.5 rounded border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80">
                                <span class="text-slate-400 block text-[11px]">{{ t('classification.task_detail_finished') }}</span>
                                <span class="font-mono text-slate-700 dark:text-slate-300">{{ formatDateTime(task.finished_at) }}</span>
                            </div>
                        </div>
                    </div>

                    <div
                        v-if="task.error_message"
                        class="p-3.5 rounded-lg border border-rose-200 dark:border-rose-900/70 bg-rose-50/70 dark:bg-rose-950/30 space-y-1.5"
                    >
                        <div class="text-xs font-semibold text-rose-700 dark:text-rose-300 flex items-center gap-1.5">
                            <span class="material-icons text-[16px]">error_outline</span>
                            <span>{{ t('classification.task_detail_error') }}</span>
                        </div>
                        <pre class="text-xs font-mono text-rose-700 dark:text-rose-300 whitespace-pre-wrap break-all">{{ task.error_message }}</pre>
                    </div>

                    <div
                        v-if="task.article && (task.article.ai_title || task.article.ai_summary || task.article.translated_title || task.article.translated_summary)"
                        class="p-3.5 rounded-lg border border-emerald-200/70 dark:border-[#63e2b7]/30/50 bg-emerald-50/40 dark:bg-[#63e2b7]/[0.12] space-y-1.5 text-xs"
                    >
                        <div class="flex items-center justify-between gap-2">
                            <span class="font-semibold uppercase tracking-wider text-emerald-700 dark:text-emerald-300">{{ t('data.ai_enrichment_title') }}</span>
                            <span v-if="task.article.translated_language" class="font-mono px-1.5 py-0.5 rounded bg-white dark:bg-[#18181c] border border-emerald-200 dark:border-[#63e2b7]/30 text-emerald-700 dark:text-emerald-300">
                                {{ task.article.translated_language }}
                            </span>
                        </div>
                        <div v-if="task.article.ai_title"><span class="text-slate-500 dark:text-slate-400 mr-1.5">{{ t('data.ai_title_label') }}:</span><span class="font-medium text-slate-900 dark:text-white">{{ task.article.ai_title }}</span></div>
                        <div v-if="task.article.ai_summary"><span class="text-slate-500 dark:text-slate-400 mr-1.5">{{ t('data.ai_summary_label') }}:</span><span class="text-slate-700 dark:text-slate-200">{{ task.article.ai_summary }}</span></div>
                        <div v-if="task.article.translated_title"><span class="text-slate-500 dark:text-slate-400 mr-1.5">{{ t('data.translated_title_label') }}:</span><span class="font-medium text-slate-900 dark:text-white">{{ task.article.translated_title }}</span></div>
                        <div v-if="task.article.translated_summary"><span class="text-slate-500 dark:text-slate-400 mr-1.5">{{ t('data.translated_summary_label') }}:</span><span class="text-slate-700 dark:text-slate-200">{{ task.article.translated_summary }}</span></div>
                    </div>

                    <div class="space-y-2">
                        <div class="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
                            {{ t('classification.task_detail_attempts_history') }}
                        </div>
                        <div
                            v-if="!task.attempt_history || task.attempt_history.length === 0"
                            class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80 text-xs text-slate-500 dark:text-slate-400"
                        >
                            {{ t('classification.task_detail_attempts_empty') }}
                        </div>
                        <div v-else class="space-y-2">
                            <div
                                v-for="att in task.attempt_history"
                                :key="att.id"
                                class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80 space-y-1.5"
                            >
                                <div class="flex flex-wrap items-center justify-between gap-2">
                                    <div class="flex items-center gap-2 flex-wrap">
                                        <span class="text-xs font-mono font-semibold text-slate-500 dark:text-slate-400">#{{ att.attempt_no }}</span>
                                        <span class="text-xs font-semibold text-slate-900 dark:text-white">{{ att.profile_name || att.model_name || att.provider }}</span>
                                        <span v-if="att.model_name" class="text-[11px] font-mono text-slate-500 dark:text-slate-400">{{ att.model_name }}</span>
                                        <span v-if="att.protocol" class="text-[10px] font-mono uppercase px-1.5 py-0.5 rounded bg-white dark:bg-[#222227] border border-slate-200 dark:border-white/[0.1] text-slate-600 dark:text-slate-300">{{ att.protocol }}</span>
                                    </div>
                                    <div class="flex items-center gap-2">
                                        <span class="text-[11px] font-mono text-slate-500 dark:text-slate-400">{{ t('classification.attempt_duration').replace('{ms}', String(att.duration_ms || 0)) }}</span>
                                        <span
                                            class="text-[11px] px-2 py-0.5 rounded border font-medium"
                                            :class="att.status === 'success'
                                                ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                                : 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900'"
                                        >
                                            {{ att.status === 'success' ? t('schedule.status.success') : t('schedule.status.failed') }}
                                        </span>
                                    </div>
                                </div>
                                <div v-if="att.error_message" class="text-xs font-mono text-rose-600 dark:text-rose-400 break-all">
                                    {{ att.error_message }}
                                </div>
                                <div class="text-[11px] font-mono text-slate-400">
                                    {{ formatDateTime(att.started_at) }}
                                </div>
                            </div>
                        </div>
                    </div>

                    <div class="space-y-2">
                        <div class="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
                            {{ t('classification.task_detail_tags') }}
                        </div>
                        <div
                            v-if="!task.assigned_tags || task.assigned_tags.length === 0"
                            class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80 text-xs text-slate-500 dark:text-slate-400"
                        >
                            {{ t('classification.task_detail_tags_empty') }}
                        </div>
                        <div v-else class="space-y-2">
                            <div
                                v-for="tag in task.assigned_tags"
                                :key="tag.tag_id"
                                class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/80 space-y-1"
                            >
                                <div class="flex flex-wrap items-center justify-between gap-2">
                                    <div class="flex items-center gap-2">
                                        <span class="text-xs font-semibold text-slate-900 dark:text-white">
                                            <span v-if="tag.group_name" class="text-slate-400 font-normal">{{ tag.group_name }} / </span>{{ tag.tag_name || `#${tag.tag_id}` }}
                                        </span>
                                        <span class="text-[11px] font-mono px-1.5 py-0.5 rounded bg-white dark:bg-[#18181c] border border-slate-200 dark:border-white/[0.12] text-slate-600 dark:text-slate-300">
                                            {{ tag.provider || 'auto' }}
                                        </span>
                                    </div>
                                    <span class="text-xs font-mono font-semibold text-[#18a058] dark:text-[#63e2b7]">
                                        {{ t('classification.task_detail_confidence') }}: {{ Math.round((Number(tag.confidence) || 0) * 100) }}%
                                    </span>
                                </div>
                                <div v-if="tag.reason" class="text-xs text-slate-600 dark:text-slate-300">
                                    <span class="text-slate-400 mr-1">{{ t('classification.task_detail_reason') }}:</span>{{ tag.reason }}
                                </div>
                                <div v-if="tag.keywords && tag.keywords.length > 0" class="flex flex-wrap items-center gap-1 pt-1">
                                    <span class="text-[11px] text-slate-400 mr-1">{{ t('classification.keywords_label') }}:</span>
                                    <span
                                        v-for="kw in tag.keywords"
                                        :key="kw"
                                        class="inline-flex items-center px-1.5 py-0.5 rounded text-[11px] font-medium bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-[#63e2b7]/[0.12] dark:text-emerald-300 dark:border-[#63e2b7]/25"
                                    >
                                        {{ kw }}
                                    </span>
                                </div>
                            </div>
                        </div>
                    </div>

                    <div v-if="task.article" class="space-y-2">
                        <div class="text-xs font-semibold uppercase tracking-wider text-slate-600 dark:text-slate-300">
                            {{ t('classification.task_detail_article') }}
                        </div>
                        <div class="p-3.5 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-slate-50/40 dark:bg-[#18181c]/60 max-h-72 overflow-y-auto text-sm text-slate-700 dark:text-slate-200">
                            <div
                                v-if="isArticleHtml(task.article)"
                                class="leading-relaxed space-y-2 overflow-x-auto"
                                v-html="cleanHtml(task.article.content)"
                            ></div>
                            <div
                                v-else-if="isArticleMarkdown(task.article)"
                                class="leading-relaxed space-y-2"
                                v-html="renderMd(task.article.content || task.article.summary || '')"
                            ></div>
                            <div v-else class="leading-relaxed whitespace-pre-wrap break-words">
                                {{ task.article.content || task.article.summary || '' }}
                            </div>
                        </div>
                    </div>
                </div>

                <div class="px-5 py-3 border-t border-slate-200 dark:border-white/[0.09] bg-slate-50/70 dark:bg-[#18181c] flex justify-end gap-2">
                    <button
                        v-if="canEdit && task && (task.status === 'failed' || task.status === 'cancelled' || task.status === 'skipped')"
                        @click="$emit('retry', task.id)"
                        class="ui-btn-primary text-xs py-1.5 px-3"
                    >
                        {{ t('classification.queue_retry') }}
                    </button>
                    <button @click="$emit('close')" class="ui-btn-secondary text-xs">{{ t('common.close') }}</button>
                </div>
            </div>
        </div>
    </transition>
</template>

<script>
import {
    stripMarkdownPlain,
    renderMarkdown,
    sanitizeRichHtml,
    sanitizeHttpUrl
} from '../../../utils/markdown.js';
import { formatDateTime } from './jobUtils.js';

export default {
    props: {
        show: Boolean,
        loading: Boolean,
        task: { type: Object, default: null },
        canEdit: Boolean,
        t: { type: Function, required: true }
    },
    emits: ['close', 'retry'],
    methods: {
        plainText: stripMarkdownPlain,
        renderMd: renderMarkdown,
        cleanHtml: sanitizeRichHtml,
        safeUrl: sanitizeHttpUrl,
        formatDateTime,
        isArticleHtml(article) {
            return article?.render_type === 'html' || article?.content_type === 'html';
        },
        isArticleMarkdown(article) {
            return !this.isArticleHtml(article) && (article?.content_type === 'markdown' || article?.render_type === 'markdown');
        },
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
