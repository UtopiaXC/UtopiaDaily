<template>
    <div class="ui-surface flex flex-col h-full">
        <div class="ui-surface-header pb-0 flex flex-col gap-3">
            <div class="flex flex-wrap justify-between items-center gap-3">
                <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">{{ t('schedule.title') }}</h1>
                <div class="flex items-center gap-2">
                    <button
                        v-if="activeTab === 'jobs' && canEdit && jobs.length > 0"
                        @click="saveAll"
                        :disabled="savingAll"
                        class="ui-btn-primary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': savingAll }">
                            {{ savingAll ? 'sync' : 'save' }}
                        </span>
                        <span>{{ savingAll ? t('common.saving') : t('schedule.save_all') }}</span>
                    </button>
                    <button @click="refreshActive" class="ui-btn-secondary">
                        <span class="material-icons text-[16px]" :class="{ 'animate-spin': activeTab === 'jobs' ? loading : loadingHistory }">refresh</span>
                        <span>{{ t('common.refresh') }}</span>
                    </button>
                </div>
            </div>

            <div class="flex gap-6 overflow-x-auto">
                <button
                    @click="switchTab('jobs')"
                    :class="[
                        'pb-2.5 px-1 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
                        activeTab === 'jobs'
                            ? 'border-[#18a058] dark:border-[#63e2b7] text-[#18a058] dark:text-[#63e2b7]'
                            : 'border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                    ]"
                >
                    {{ t('schedule.tab.jobs') }}
                </button>
                <button
                    @click="switchTab('history')"
                    :class="[
                        'pb-2.5 px-1 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
                        activeTab === 'history'
                            ? 'border-[#18a058] dark:border-[#63e2b7] text-[#18a058] dark:text-[#63e2b7]'
                            : 'border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                    ]"
                >
                    {{ t('schedule.tab.history') }}
                </button>
            </div>
        </div>

        <div v-if="activeTab === 'jobs'" class="p-0 sm:p-4 md:p-5 flex-1 overflow-y-auto">
            <div class="hidden md:block overflow-x-auto border border-slate-200 dark:border-white/[0.09] rounded-lg">
                <table class="min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
                    <thead class="bg-slate-50 dark:bg-[#18181c]/95 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                        <tr>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.module') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.task') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">
                                <div class="flex items-center gap-1">
                                    <span>{{ t('schedule.cron') }}</span>
                                    <div class="relative group flex items-center normal-case font-normal">
                                        <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                                        <div class="absolute left-1/2 -translate-x-1/2 top-full mt-1.5 w-52 p-2 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                            {{ t('schedule.cron_hint') }}
                                        </div>
                                    </div>
                                </div>
                            </th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('common.enable') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.last_run') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.last_status') }}</th>
                            <th v-if="canEdit" class="px-4 py-3 text-right font-semibold">{{ t('common.actions') }}</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                        <tr v-if="loading && jobs.length === 0">
                            <td :colspan="canEdit ? 7 : 6" class="px-4 py-10 text-center text-slate-400 text-xs">
                                {{ t('common.loading') }}
                            </td>
                        </tr>
                        <tr v-else-if="jobs.length === 0">
                            <td :colspan="canEdit ? 7 : 6" class="px-4 py-10 text-center text-slate-400 text-xs">
                                {{ t('common.no_data') }}
                            </td>
                        </tr>
                        <tr v-for="job in jobs" :key="job.id" class="hover:bg-slate-50/70 dark:hover:bg-[#28282e]/40">
                            <td class="px-4 py-3.5 align-top">
                                <div class="font-medium text-slate-900 dark:text-white">{{ t(job.module_name, job.module_id) }}</div>
                                <span
                                    v-if="!job.module_enabled"
                                    class="inline-block mt-1 text-[10px] px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-500 dark:text-slate-400 border border-slate-200 dark:border-white/[0.12]"
                                >
                                    {{ t('schedule.module_disabled') }}
                                </span>
                            </td>
                            <td class="px-4 py-3.5 align-top">
                                <div class="font-medium text-slate-800 dark:text-slate-200">{{ t(job.name_key, job.task_key) }}</div>
                                <div v-if="hasTranslation(job.description_key)" class="text-xs text-slate-400 mt-0.5">
                                    {{ t(job.description_key) }}
                                </div>
                            </td>
                            <td class="px-4 py-3.5 align-top">
                                <input
                                    v-model="job.cron_expr"
                                    type="text"
                                    :disabled="!canEdit"
                                    class="ui-input w-36 font-mono text-xs py-1.5 px-2.5"
                                >
                            </td>
                            <td class="px-4 py-3.5 align-top">
                                <label
                                    class="inline-flex items-center pt-1"
                                    :class="(!canEdit || !job.module_enabled) ? 'cursor-not-allowed opacity-60' : 'cursor-pointer'"
                                    :title="!job.module_enabled ? t('schedule.enable_module_first') : ''"
                                >
                                    <input
                                        type="checkbox"
                                        v-model="job.enabled"
                                        :disabled="!canEdit || !job.module_enabled"
                                        class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                                    >
                                </label>
                            </td>
                            <td class="px-4 py-3.5 align-top whitespace-nowrap font-mono text-xs text-slate-500 dark:text-slate-400">
                                {{ job.last_run_at ? formatDate(job.last_run_at) : t('schedule.never') }}
                            </td>
                            <td class="px-4 py-3.5 align-top whitespace-nowrap">
                                <div class="flex items-center gap-1.5">
                                    <span :class="statusBadgeClass(job.last_status)" class="px-2 py-0.5 text-[11px] font-medium rounded border">
                                        {{ t('schedule.status.' + (job.last_status || 'idle'), job.last_status || 'idle') }}
                                    </span>
                                    <button
                                        v-if="job.last_error"
                                        @click="openError(job)"
                                        class="text-rose-500 hover:text-rose-700 flex items-center"
                                        :title="t('events.details')"
                                    >
                                        <span class="material-icons text-[16px]">error_outline</span>
                                    </button>
                                </div>
                            </td>
                            <td v-if="canEdit" class="px-4 py-3.5 align-top whitespace-nowrap text-right">
                                <button
                                    @click="runJob(job)"
                                    :disabled="runningId === job.id || !job.module_enabled"
                                    :title="!job.module_enabled ? t('schedule.enable_module_first') : ''"
                                    class="ui-btn-secondary text-xs py-1 px-2.5"
                                >
                                    <span class="material-icons text-[14px]" :class="{ 'animate-spin': runningId === job.id }">
                                        {{ runningId === job.id ? 'sync' : 'play_arrow' }}
                                    </span>
                                    <span>{{ runningId === job.id ? t('common.running') : t('schedule.run_now') }}</span>
                                </button>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <div class="md:hidden space-y-3">
                <div v-if="loading && jobs.length === 0" class="py-10 text-center text-slate-400 text-xs">
                    {{ t('common.loading') }}
                </div>
                <div v-else-if="jobs.length === 0" class="py-10 text-center text-slate-400 text-xs">
                    {{ t('common.no_data') }}
                </div>
                <div
                    v-for="job in jobs"
                    :key="'mj-' + job.id"
                    class="ui-card p-3.5 space-y-3"
                >
                    <div class="flex items-start justify-between gap-2">
                        <div class="min-w-0">
                            <div class="text-sm font-semibold text-slate-900 dark:text-white break-words">
                                {{ t(job.module_name, job.module_id) }}
                            </div>
                            <div class="text-xs font-medium text-slate-700 dark:text-slate-300 mt-0.5 break-words">
                                {{ t(job.name_key, job.task_key) }}
                            </div>
                            <div v-if="hasTranslation(job.description_key)" class="text-[11px] text-slate-400 mt-0.5">
                                {{ t(job.description_key) }}
                            </div>
                        </div>
                        <label
                            class="inline-flex items-center gap-1.5 shrink-0"
                            :class="(!canEdit || !job.module_enabled) ? 'cursor-not-allowed opacity-60' : 'cursor-pointer'"
                            :title="!job.module_enabled ? t('schedule.enable_module_first') : ''"
                        >
                            <input
                                type="checkbox"
                                v-model="job.enabled"
                                :disabled="!canEdit || !job.module_enabled"
                                class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                            >
                        </label>
                    </div>

                    <div>
                        <label class="block text-[11px] font-semibold text-slate-500 dark:text-slate-400 mb-1">
                            {{ t('schedule.cron') }}
                        </label>
                        <input
                            v-model="job.cron_expr"
                            type="text"
                            :disabled="!canEdit"
                            class="ui-input w-full font-mono text-xs py-1.5 px-2.5"
                        >
                    </div>

                    <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                        <div class="flex items-center gap-2">
                            <span :class="statusBadgeClass(job.last_status)" class="px-2 py-0.5 text-[11px] font-medium rounded border">
                                {{ t('schedule.status.' + (job.last_status || 'idle'), job.last_status || 'idle') }}
                            </span>
                            <button
                                v-if="job.last_error"
                                @click="openError(job)"
                                class="text-rose-500 hover:text-rose-700 flex items-center"
                            >
                                <span class="material-icons text-[16px]">error_outline</span>
                            </button>
                            <span class="font-mono text-[11px] text-slate-500 dark:text-slate-400">
                                {{ job.last_run_at ? formatDate(job.last_run_at) : t('schedule.never') }}
                            </span>
                        </div>

                        <button
                            v-if="canEdit"
                            @click="runJob(job)"
                            :disabled="runningId === job.id || !job.module_enabled"
                            :title="!job.module_enabled ? t('schedule.enable_module_first') : ''"
                            class="ui-btn-secondary text-xs py-1 px-2.5"
                        >
                            <span class="material-icons text-[14px]" :class="{ 'animate-spin': runningId === job.id }">
                                {{ runningId === job.id ? 'sync' : 'play_arrow' }}
                            </span>
                            <span>{{ runningId === job.id ? t('common.running') : t('schedule.run_now') }}</span>
                        </button>
                    </div>
                </div>
            </div>
        </div>

        <div v-else class="p-0 sm:p-4 md:p-5 flex-1 overflow-y-auto space-y-4">
            <div class="grid grid-cols-1 sm:grid-cols-3 lg:grid-cols-4 gap-3 items-center">
                <CustomSelect v-model="historyFilters.module_id" :options="historyModuleOptions" />
                <CustomSelect v-model="historyFilters.task_key" :options="historyTaskOptions" />
                <CustomSelect v-model="historyFilters.status" :options="historyStatusOptions" />
                <div class="flex justify-end">
                    <button @click="resetHistoryFilters" class="ui-btn-secondary text-xs py-1.5 px-3">
                        {{ t('common.reset') }}
                    </button>
                </div>
            </div>

            <div class="hidden md:block overflow-x-auto border border-slate-200 dark:border-white/[0.09] rounded-lg">
                <table class="min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
                    <thead class="bg-slate-50 dark:bg-[#18181c]/95 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                        <tr>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.module') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.task') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.history.trigger') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('common.status') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.history.fetched') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.history.inserted') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.history.duration') }}</th>
                            <th class="px-4 py-3 text-left font-semibold">{{ t('schedule.history.started_at') }}</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                        <tr v-if="loadingHistory && historyItems.length === 0">
                            <td colspan="8" class="px-4 py-10 text-center text-slate-400 text-xs">{{ t('common.loading') }}</td>
                        </tr>
                        <tr v-else-if="historyItems.length === 0">
                            <td colspan="8" class="px-4 py-10 text-center text-slate-400 text-xs">{{ t('schedule.history.empty') }}</td>
                        </tr>
                        <tr v-for="log in historyItems" :key="log.id" class="hover:bg-slate-50/70 dark:hover:bg-[#28282e]/40">
                            <td class="px-4 py-3 text-xs font-medium text-slate-900 dark:text-white">
                                {{ t(log.module_name_key, log.module_id) }}
                            </td>
                            <td class="px-4 py-3 text-xs font-mono text-slate-700 dark:text-slate-300">
                                {{ log.task_key }}
                            </td>
                            <td class="px-4 py-3 text-xs text-slate-600 dark:text-slate-300">
                                {{ log.trigger_type === 'schedule' ? t('schedule.history.trigger_schedule') : t('schedule.history.trigger_manual') }}
                            </td>
                            <td class="px-4 py-3 whitespace-nowrap">
                                <div class="flex items-center gap-1.5">
                                    <span :class="statusBadgeClass(log.status)" class="px-2 py-0.5 text-[11px] font-medium rounded border">
                                        {{ t('schedule.status.' + log.status, log.status) }}
                                    </span>
                                    <button
                                        v-if="log.error_message"
                                        @click="errorModal = { show: true, message: log.error_message }"
                                        class="text-rose-500 hover:text-rose-700 flex items-center"
                                        :title="t('events.details')"
                                    >
                                        <span class="material-icons text-[16px]">error_outline</span>
                                    </button>
                                </div>
                            </td>
                            <td class="px-4 py-3 text-xs font-mono text-slate-600 dark:text-slate-300">{{ log.fetched_count }}</td>
                            <td class="px-4 py-3 text-xs font-mono text-slate-600 dark:text-slate-300">{{ log.inserted_count }}</td>
                            <td class="px-4 py-3 text-xs font-mono text-slate-500 dark:text-slate-400">{{ log.duration_ms }}</td>
                            <td class="px-4 py-3 text-xs font-mono text-slate-500 dark:text-slate-400 whitespace-nowrap">{{ formatDate(log.started_at) }}</td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <div class="md:hidden space-y-2.5">
                <div v-if="loadingHistory && historyItems.length === 0" class="py-10 text-center text-slate-400 text-xs">{{ t('common.loading') }}</div>
                <div v-else-if="historyItems.length === 0" class="py-10 text-center text-slate-400 text-xs">{{ t('schedule.history.empty') }}</div>
                <div
                    v-for="log in historyItems"
                    :key="'mh-' + log.id"
                    class="ui-card p-3.5 space-y-2 text-xs"
                >
                    <div class="flex items-start justify-between gap-2">
                        <div class="min-w-0">
                            <div class="font-semibold text-slate-900 dark:text-white break-words">{{ t(log.module_name_key, log.module_id) }}</div>
                            <div class="font-mono text-[11px] text-slate-500 dark:text-slate-400">{{ log.task_key }}</div>
                        </div>
                        <div class="flex items-center gap-1.5 shrink-0">
                            <span :class="statusBadgeClass(log.status)" class="px-2 py-0.5 text-[11px] font-medium rounded border">
                                {{ t('schedule.status.' + log.status, log.status) }}
                            </span>
                            <button
                                v-if="log.error_message"
                                @click="errorModal = { show: true, message: log.error_message }"
                                class="text-rose-500 hover:text-rose-700 flex items-center"
                            >
                                <span class="material-icons text-[16px]">error_outline</span>
                            </button>
                        </div>
                    </div>
                    <div class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-slate-500 dark:text-slate-400 font-mono">
                        <span>{{ log.trigger_type === 'schedule' ? t('schedule.history.trigger_schedule') : t('schedule.history.trigger_manual') }}</span>
                        <span>{{ t('schedule.history.fetched') }}: {{ log.fetched_count }} · {{ t('schedule.history.inserted') }}: {{ log.inserted_count }} · {{ log.duration_ms }}ms</span>
                    </div>
                    <div class="text-[11px] font-mono text-slate-400">{{ formatDate(log.started_at) }}</div>
                </div>
            </div>

            <div v-if="historyTotalPages > 1" class="flex items-center justify-between text-xs text-slate-500 pt-1">
                <span>{{ t('common.page_info').replace('{page}', String(historyPage)).replace('{total}', String(historyTotalPages)) }}</span>
                <div class="flex gap-2">
                    <button @click="fetchHistory(historyPage - 1)" :disabled="historyPage <= 1" class="ui-btn-secondary py-1 px-2.5 text-xs">
                        {{ t('common.prev') }}
                    </button>
                    <button @click="fetchHistory(historyPage + 1)" :disabled="historyPage >= historyTotalPages" class="ui-btn-secondary py-1 px-2.5 text-xs">
                        {{ t('common.next') }}
                    </button>
                </div>
            </div>
        </div>

        <InfoModal
            :show="errorModal.show"
            :title="t('events.details')"
            :message="errorModal.message"
            :t="t"
            @close="errorModal.show = false"
        />
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import InfoModal from '../../components/InfoModal.vue';
import CustomSelect from '../../components/CustomSelect.vue';

export default {
    components: { InfoModal, CustomSelect },
    props: ['t', 'currentUser'],
    inject: ['showToast'],
    data() {
        return {
            activeTab: 'jobs',
            jobs: [],
            loading: false,
            savingAll: false,
            runningId: 0,
            errorModal: { show: false, message: '' },

            loadingHistory: false,
            historyItems: [],
            historyTotal: 0,
            historyPage: 1,
            historyPageSize: 20,
            historyModules: [],
            historyTasks: [],
            historyFilters: {
                module_id: '',
                task_key: '',
                status: ''
            }
        };
    },
    computed: {
        canEdit() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('schedule.edit');
        },
        historyTotalPages() {
            return Math.max(1, Math.ceil((this.historyTotal || 0) / this.historyPageSize));
        },
        historyModuleOptions() {
            const opts = [{ value: '', label: this.t('schedule.history.filter_module') }];
            (this.historyModules || []).forEach(m => {
                opts.push({ value: m.id, label: this.t(m.name_key, m.id) });
            });
            return opts;
        },
        historyTaskOptions() {
            const opts = [{ value: '', label: this.t('schedule.history.filter_task') }];
            (this.historyTasks || []).forEach(tk => {
                opts.push({ value: tk, label: tk });
            });
            return opts;
        },
        historyStatusOptions() {
            return [
                { value: '', label: this.t('schedule.history.filter_status') },
                { value: 'success', label: this.t('schedule.status.success') },
                { value: 'failed', label: this.t('schedule.status.failed') }
            ];
        }
    },
    watch: {
        historyFilters: {
            deep: true,
            handler() {
                if (this.activeTab === 'history') {
                    this.fetchHistory(1);
                }
            }
        }
    },
    mounted() {
        this.fetchJobs();
    },
    methods: {
        switchTab(tab) {
            this.activeTab = tab;
            if (tab === 'history' && this.historyItems.length === 0) {
                this.fetchHistory(1);
            }
        },
        refreshActive() {
            if (this.activeTab === 'history') {
                this.fetchHistory(this.historyPage);
            } else {
                this.fetchJobs();
            }
        },
        hasTranslation(key) {
            if (!key) return false;
            const v = this.t(key, '');
            return Boolean(v && v !== key);
        },
        async fetchJobs() {
            this.loading = true;
            try {
                const res = await http.get('/api/dashboard/schedule');
                this.jobs = res.data || [];
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loading = false;
            }
        },
        async fetchHistory(targetPage = 1) {
            if (targetPage < 1) targetPage = 1;
            this.loadingHistory = true;
            try {
                const res = await http.get('/api/dashboard/schedule/history', {
                    params: {
                        page: targetPage,
                        page_size: this.historyPageSize,
                        module_id: this.historyFilters.module_id,
                        task_key: this.historyFilters.task_key,
                        status: this.historyFilters.status
                    }
                });
                const data = res.data || {};
                this.historyItems = Array.isArray(data.items) ? data.items : [];
                this.historyTotal = Number(data.total) || 0;
                this.historyPage = Number(data.page) || targetPage;
                if (Array.isArray(data.modules)) this.historyModules = data.modules;
                if (Array.isArray(data.tasks)) this.historyTasks = data.tasks;
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loadingHistory = false;
            }
        },
        resetHistoryFilters() {
            this.historyFilters = { module_id: '', task_key: '', status: '' };
        },
        async saveAll() {
            this.savingAll = true;
            try {
                const payload = this.jobs.map(job => ({
                    id: job.id,
                    cron_expr: String(job.cron_expr || '').trim(),
                    enabled: Boolean(job.enabled)
                }));
                await http.put('/api/dashboard/schedule', { jobs: payload });
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchJobs();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingAll = false;
            }
        },
        async runJob(job) {
            this.runningId = job.id;
            try {
                await http.post(`/api/dashboard/schedule/${job.id}/run`, null, { timeout: 0 });
                this.showToast(this.t('scraper.task_started'), 'success');
                await this.fetchJobs();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
                await this.fetchJobs();
            } finally {
                this.runningId = 0;
            }
        },
        openError(job) {
            this.errorModal = { show: true, message: job.last_error };
        },
        statusBadgeClass(status) {
            switch (status) {
                case 'success':
                    return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900';
                case 'failed':
                    return 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900';
                default:
                    return 'bg-slate-50 text-slate-600 border-slate-200 dark:bg-[#28282e] dark:text-slate-300 dark:border-white/[0.12]';
            }
        },
        formatDate(iso) {
            if (!iso) return '-';
            const d = new Date(iso);
            if (Number.isNaN(d.getTime())) return iso;
            const pad = n => String(n).padStart(2, '0');
            return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
        }
    }
};
</script>
