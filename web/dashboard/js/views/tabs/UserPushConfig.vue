<template>
    <div class="ui-surface flex flex-col h-full">
        <div class="ui-surface-header flex flex-wrap justify-between items-center gap-3">
            <div class="flex items-center gap-3">
                <div>
                    <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">{{ t('user_push.title') }}</h1>
                    <p class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{{ t('user_push.subtitle') }}</p>
                </div>
                <span class="text-[11px] font-mono px-2 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-white/[0.12]">
                    {{ subscriptions.length }} / {{ quotas.max_tasks || 5 }}
                </span>
            </div>

            <div class="flex items-center gap-2">
                <button @click="logsModalOpen = true" class="ui-btn-secondary text-xs py-1.5 px-3">
                    <span class="material-icons text-[15px]">history</span>
                    <span>{{ t('user_push.recent_logs') }}</span>
                </button>
                <button
                    v-if="enabledPushModules.length > 0"
                    @click="createNewTask"
                    :disabled="subscriptions.length >= (quotas.max_tasks || 5)"
                    class="ui-btn-primary text-xs py-1.5 px-3"
                >
                    <span class="material-icons text-[15px]">add</span>
                    <span>{{ t('user_push.new_task') }}</span>
                </button>
                <button @click="fetchData" class="ui-btn-secondary">
                    <span class="material-icons text-[16px]" :class="{ 'animate-spin': loading }">refresh</span>
                    <span>{{ t('common.refresh') }}</span>
                </button>
            </div>
        </div>

        <div v-if="loading" class="p-12 text-center text-slate-500 dark:text-slate-400 flex-1">
            <span class="material-icons animate-spin text-2xl mb-2 text-[#18a058]">sync</span>
            <p class="text-xs">{{ t('common.loading') }}</p>
        </div>

        <div v-else-if="enabledPushModules.length === 0" class="p-5 flex-1">
            <div class="p-4 rounded-md border border-amber-200 dark:border-amber-900 bg-amber-50 dark:bg-amber-950/30 text-amber-800 dark:text-amber-300 text-xs flex items-center gap-2">
                <span class="material-icons text-[18px]">warning</span>
                <span>{{ t('user_push.no_modules') }}</span>
            </div>
        </div>

        <div v-else class="flex-1 overflow-hidden flex flex-col md:flex-row">
            <!-- Left Task List -->
            <div class="w-full md:w-72 lg:w-80 border-b md:border-b-0 md:border-r border-slate-200 dark:border-white/[0.09] p-3 space-y-1.5 overflow-y-auto flex-shrink-0">
                <div class="px-1 pb-1 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                    {{ t('user_push.tasks') }}
                </div>
                <div v-if="subscriptions.length === 0 && !isDraftNew" class="p-6 text-center text-xs text-slate-400">
                    {{ t('common.no_data') }}
                </div>
                <div
                    v-for="sub in subscriptions"
                    :key="sub.id"
                    @click="selectTask(sub)"
                    class="p-3 rounded-md cursor-pointer transition-colors border space-y-2"
                    :class="!isDraftNew && form.id === sub.id
                        ? 'bg-emerald-50/70 dark:bg-[#63e2b7]/[0.12] border-emerald-200 dark:border-[#63e2b7]/30'
                        : 'hover:bg-slate-50 dark:hover:bg-[#28282e]/50 border-transparent'"
                >
                    <div class="flex items-center justify-between gap-2">
                        <span class="font-medium text-sm text-slate-900 dark:text-white truncate">
                            {{ sub.name || sub.digest_title || t('user_push.unnamed_task') }}
                        </span>
                        <span
                            class="text-[10px] px-1.5 py-0.5 rounded border font-medium flex-shrink-0"
                            :class="sub.enabled
                                ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                : 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]'"
                        >
                            {{ sub.enabled ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                        </span>
                    </div>
                    <div class="flex items-center justify-between gap-2 text-[11px] text-slate-500 dark:text-slate-400">
                        <span class="truncate">{{ channelLabel(sub.push_module_id) }}</span>
                        <span class="font-mono">{{ (sub.source_rules || []).length || 0 }} {{ t('user_push.unit_sources') }}</span>
                    </div>
                    <div v-if="sub.schedules && sub.schedules.length > 0" class="flex flex-wrap gap-1">
                        <span
                            v-for="(sc, sIdx) in sub.schedules"
                            :key="sIdx"
                            class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-600 dark:text-slate-300"
                        >
                            {{ sc.time_of_day }}
                        </span>
                    </div>
                </div>
            </div>

            <!-- Right Task Workspace -->
            <div class="flex-1 overflow-y-auto p-5">
                <form v-if="hasActiveForm" @submit.prevent="saveSubscription" class="max-w-3xl space-y-5">
                    <!-- Section 1: Basic & Delivery Style -->
                    <div class="ui-card">
                        <div class="ui-card-header">
                            <div class="flex items-center gap-2">
                                <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">settings</span>
                                <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                                    {{ t('user_push.basic_section') }}
                                </span>
                            </div>
                            <label class="inline-flex items-center gap-2 cursor-pointer">
                                <input
                                    type="checkbox"
                                    v-model="form.enabled"
                                    class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                                >
                                <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('common.enable') }}</span>
                            </label>
                        </div>

                        <div class="p-4 grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div>
                                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.task_name') }}</label>
                                <input v-model="form.name" type="text" :placeholder="t('user_push.unnamed_task')" class="ui-input">
                            </div>

                            <div>
                                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.digest_title') }}</label>
                                <input v-model="form.digest_title" type="text" class="ui-input">
                            </div>

                            <div>
                                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.channel') }}</label>
                                <CustomSelect v-model="form.push_module_id" :options="pushModuleOptions" />
                            </div>

                            <div>
                                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.theme') }}</label>
                                <CustomSelect v-model="form.theme_id" :options="pushThemeOptions" />
                            </div>

                            <div>
                                <div class="flex items-center gap-1.5 mb-1.5">
                                    <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">{{ t('user_push.target') }}</label>
                                    <div class="relative group flex items-center">
                                        <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                                        <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-60 p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                            {{ t('user_push.target_hint') }}
                                        </div>
                                    </div>
                                </div>
                                <input
                                    v-model="form.target"
                                    type="text"
                                    :placeholder="currentUser?.email || ''"
                                    class="ui-input"
                                >
                            </div>

                            <div class="grid grid-cols-2 gap-3">
                                <div>
                                    <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.max_items') }}</label>
                                    <input v-model.number="form.max_items" type="number" min="1" max="200" class="ui-input font-mono">
                                </div>
                                <div>
                                    <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.lookback_hours') }}</label>
                                    <input v-model.number="form.lookback_hours" type="number" min="1" max="720" class="ui-input font-mono">
                                </div>
                            </div>

                            <div class="sm:col-span-2 pt-3 border-t border-slate-200 dark:border-white/[0.09] space-y-2.5">
                                <div class="flex items-center gap-1.5">
                                    <span class="text-xs font-semibold text-slate-700 dark:text-slate-300">{{ t('user_push.ai_display_title') }}</span>
                                    <div class="relative group flex items-center">
                                        <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                                        <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-64 p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                            {{ t('user_push.ai_display_hint') }}
                                        </div>
                                    </div>
                                </div>
                                <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                                    <div class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 space-y-2">
                                        <label class="inline-flex items-center gap-2 cursor-pointer">
                                            <input type="checkbox" v-model="form.use_ai_title" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4">
                                            <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.use_ai_title') }}</span>
                                        </label>
                                        <div v-if="form.use_ai_title" class="pl-6">
                                            <label class="inline-flex items-center gap-2 cursor-pointer">
                                                <input type="checkbox" v-model="form.use_translated_title" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-3.5 w-3.5">
                                                <span class="text-xs text-slate-600 dark:text-slate-300">{{ t('user_push.use_translated_title') }}</span>
                                            </label>
                                        </div>
                                    </div>
                                    <div class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 space-y-2">
                                        <label class="inline-flex items-center gap-2 cursor-pointer">
                                            <input type="checkbox" v-model="form.use_ai_summary" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4">
                                            <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.use_ai_summary') }}</span>
                                        </label>
                                        <div v-if="form.use_ai_summary" class="pl-6">
                                            <label class="inline-flex items-center gap-2 cursor-pointer">
                                                <input type="checkbox" v-model="form.use_translated_summary" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-3.5 w-3.5">
                                                <span class="text-xs text-slate-600 dark:text-slate-300">{{ t('user_push.use_translated_summary') }}</span>
                                            </label>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    <!-- Section 2: Multi-Time Schedules -->
                    <PushScheduleEditor
                        v-model="form.schedules"
                        :quotas="quotas"
                        :t="t"
                        @error="msg => showToast(msg, 'warning')"
                    />

                    <!-- Section 3: Per-Source Content & Tag Rules -->
                    <PushSourceRulesEditor
                        v-model="form.source_rules"
                        :scraper-modules="scraperModules"
                        :source-classification="sourceClassification"
                        :t="t"
                    />

                    <div class="flex flex-wrap items-center justify-between gap-3 pt-2">
                        <div class="flex gap-2">
                            <button type="button" @click="sendTest" :disabled="testing" class="ui-btn-emerald">
                                <span class="material-icons text-[16px]" :class="{ 'animate-spin': testing }">
                                    {{ testing ? 'sync' : 'send' }}
                                </span>
                                <span>{{ testing ? t('common.testing') : t('user_push.test_send') }}</span>
                            </button>
                            <button
                                v-if="form.id > 0"
                                type="button"
                                @click="confirmDelete"
                                class="ui-btn-secondary text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/60"
                            >
                                {{ t('common.delete') }}
                            </button>
                        </div>

                        <button type="submit" :disabled="saving" class="ui-btn-primary">
                            <span class="material-icons text-[16px]" :class="{ 'animate-spin': saving }">
                                {{ saving ? 'sync' : 'save' }}
                            </span>
                            <span>{{ saving ? t('common.saving') : t('common.save') }}</span>
                        </button>
                    </div>
                </form>

                <div v-else class="h-full flex flex-col items-center justify-center text-slate-400 py-12 text-center">
                    <span class="material-icons text-4xl mb-2 opacity-40">notifications_active</span>
                    <p class="text-xs">{{ t('user_push.select_task') }}</p>
                </div>
            </div>
        </div>

        <!-- Personal Delivery Logs Modal -->
        <transition name="modal">
            <div v-if="logsModalOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
                <div class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-3xl max-h-[85vh] flex flex-col overflow-hidden">
                    <div class="px-5 py-3.5 border-b border-slate-200 dark:border-white/[0.09] flex items-center justify-between">
                        <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('user_push.recent_logs') }}</h3>
                        <button @click="logsModalOpen = false" class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded">
                            <span class="material-icons text-[18px]">close</span>
                        </button>
                    </div>
                    <div class="overflow-y-auto flex-1">
                        <table class="min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
                            <thead class="bg-slate-50 dark:bg-[#18181c]/95 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                                <tr>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.time') }}</th>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.module') }}</th>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.recipient') }}</th>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.items') }}</th>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('common.status') }}</th>
                                </tr>
                            </thead>
                            <tbody class="divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                                <tr v-if="recentLogs.length === 0">
                                    <td colspan="5" class="px-4 py-6 text-center text-slate-400 text-xs">{{ t('push.logs_empty') }}</td>
                                </tr>
                                <tr v-for="log in recentLogs" :key="log.id" class="hover:bg-slate-50/70 dark:hover:bg-[#28282e]/40">
                                    <td class="px-4 py-2.5 font-mono text-xs text-slate-500 dark:text-slate-400 whitespace-nowrap">{{ formatDate(log.created_at) }}</td>
                                    <td class="px-4 py-2.5 text-xs text-slate-700 dark:text-slate-300">{{ channelLabel(log.push_module_id) }}</td>
                                    <td class="px-4 py-2.5 text-xs text-slate-700 dark:text-slate-300">{{ log.recipient }}</td>
                                    <td class="px-4 py-2.5 text-xs font-mono text-slate-600 dark:text-slate-400">{{ log.item_count }}</td>
                                    <td class="px-4 py-2.5">
                                        <span
                                            class="px-2 py-0.5 text-[11px] font-medium rounded border"
                                            :class="log.status === 'success'
                                                ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                                : 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900'"
                                        >
                                            {{ t('push.status.' + log.status, log.status) }}
                                        </span>
                                    </td>
                                </tr>
                            </tbody>
                        </table>
                    </div>
                </div>
            </div>
        </transition>

        <ConfirmModal
            :show="deleteConfirm"
            :title="t('common.delete')"
            :message="t('user_push.delete_confirm')"
            :t="t"
            @confirm="deleteSubscription"
            @cancel="deleteConfirm = false"
        />
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import CustomSelect from '../../components/CustomSelect.vue';
import ConfirmModal from '../../components/ConfirmModal.vue';
import PushScheduleEditor from './userpush/PushScheduleEditor.vue';
import PushSourceRulesEditor from './userpush/PushSourceRulesEditor.vue';

function defaultForm(moduleId, userEmail) {
    return {
        id: 0,
        name: '',
        push_module_id: moduleId || '',
        theme_id: '',
        enabled: true,
        target: userEmail || '',
        schedules: [{ time_of_day: '08:00', frequency: 'daily' }],
        digest_title: 'Daily Digest',
        max_items: 25,
        lookback_hours: 24,
        use_ai_title: false,
        use_translated_title: false,
        use_ai_summary: false,
        use_translated_summary: false,
        source_rules: []
    };
}

export default {
    components: { CustomSelect, ConfirmModal, PushScheduleEditor, PushSourceRulesEditor },
    props: ['t', 'currentUser'],
    inject: ['showToast'],
    data() {
        return {
            loading: false,
            saving: false,
            testing: false,
            deleteConfirm: false,
            logsModalOpen: false,
            isDraftNew: false,
            subscriptions: [],
            pushModules: [],
            pushThemes: [],
            scraperModules: [],
            sourceClassification: [],
            quotas: { max_tasks: 5, max_schedules: 4, min_interval_minutes: 30 },
            recentLogs: [],
            form: defaultForm('', '')
        };
    },
    computed: {
        enabledPushModules() {
            return this.pushModules.filter(m => m.is_enable);
        },
        pushModuleOptions() {
            return this.enabledPushModules.map(m => ({
                value: m.module_id,
                label: this.t(m.name, m.module_id)
            }));
        },
        pushThemeOptions() {
            const opts = [{ value: '', label: this.t('user_push.theme_default') }];
            const channelId = this.form.push_module_id;
            (this.pushThemes || []).forEach(th => {
                if (!th.enabled) return;
                if (Array.isArray(th.compatible_channels) && th.compatible_channels.length > 0 && channelId) {
                    if (!th.compatible_channels.includes(channelId)) return;
                }
                opts.push({
                    value: th.theme_id,
                    label: this.t(th.name, th.theme_id)
                });
            });
            return opts;
        },
        hasActiveForm() {
            return this.isDraftNew || this.form.id > 0;
        }
    },
    mounted() {
        this.fetchData();
    },
    methods: {
        channelLabel(moduleId) {
            const mod = this.pushModules.find(m => m.module_id === moduleId);
            return mod ? this.t(mod.name, mod.module_id) : moduleId;
        },
        async fetchData() {
            this.loading = true;
            try {
                const res = await http.get('/api/dashboard/user-push');
                const data = res.data || {};
                this.subscriptions = data.subscriptions || [];
                this.pushModules = data.push_modules || [];
                this.pushThemes = data.push_themes || [];
                this.scraperModules = data.scraper_modules || [];
                this.sourceClassification = data.source_classification || [];
                if (data.quotas) {
                    this.quotas = data.quotas;
                }
                this.recentLogs = data.recent_logs || [];

                if (this.subscriptions.length > 0) {
                    const matched = this.subscriptions.find(s => s.id === this.form.id) || this.subscriptions[0];
                    this.selectTask(matched);
                } else if (this.enabledPushModules.length > 0) {
                    this.createNewTask();
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loading = false;
            }
        },
        selectTask(sub) {
            this.isDraftNew = false;
            const rules = Array.isArray(sub.source_rules) && sub.source_rules.length > 0
                ? sub.source_rules.map(r => ({
                    scraper_module_id: r.scraper_module_id,
                    max_items_override: r.max_items_override || 0,
                    lookback_hours_override: r.lookback_hours_override || 0,
                    summary_only: Boolean(r.summary_only),
                    tag_match_mode: r.tag_match_mode === 'all' ? 'all' : 'any',
                    tag_ids: Array.isArray(r.tag_ids) ? [...r.tag_ids] : []
                }))
                : (Array.isArray(sub.source_ids) ? sub.source_ids.map(id => ({
                    scraper_module_id: id,
                    max_items_override: 0,
                    lookback_hours_override: 0,
                    summary_only: false,
                    tag_match_mode: 'any',
                    tag_ids: []
                })) : []);
            const schedules = Array.isArray(sub.schedules) && sub.schedules.length > 0
                ? sub.schedules.map(s => ({ time_of_day: s.time_of_day, frequency: s.frequency || 'daily' }))
                : [{ time_of_day: '08:00', frequency: 'daily' }];

            this.form = {
                id: sub.id,
                name: sub.name || '',
                push_module_id: sub.push_module_id,
                theme_id: sub.theme_id || '',
                enabled: Boolean(sub.enabled),
                target: sub.target || '',
                schedules,
                digest_title: sub.digest_title || 'Daily Digest',
                max_items: sub.max_items || 25,
                lookback_hours: sub.lookback_hours || 24,
                use_ai_title: Boolean(sub.use_ai_title),
                use_translated_title: Boolean(sub.use_translated_title),
                use_ai_summary: Boolean(sub.use_ai_summary),
                use_translated_summary: Boolean(sub.use_translated_summary),
                source_rules: rules
            };
        },
        createNewTask() {
            this.isDraftNew = true;
            const firstId = this.enabledPushModules[0]?.module_id || '';
            this.form = defaultForm(firstId, this.currentUser?.email || '');
        },
        buildPayload() {
            return {
                id: this.form.id || 0,
                name: this.form.name.trim(),
                push_module_id: this.form.push_module_id,
                theme_id: this.form.theme_id || '',
                enabled: Boolean(this.form.enabled),
                target: this.form.target.trim(),
                schedules: this.form.schedules || [],
                digest_title: this.form.digest_title.trim(),
                max_items: Number(this.form.max_items) || 25,
                lookback_hours: Number(this.form.lookback_hours) || 24,
                use_ai_title: Boolean(this.form.use_ai_title),
                use_translated_title: Boolean(this.form.use_translated_title),
                use_ai_summary: Boolean(this.form.use_ai_summary),
                use_translated_summary: Boolean(this.form.use_translated_summary),
                source_rules: this.form.source_rules || []
            };
        },
        async saveSubscription() {
            this.saving = true;
            try {
                const payload = this.buildPayload();
                const res = this.form.id > 0
                    ? await http.put(`/api/dashboard/user-push/${this.form.id}`, payload)
                    : await http.post('/api/dashboard/user-push', payload);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchData();
                if (res.data?.id) {
                    const updated = this.subscriptions.find(s => s.id === res.data.id);
                    if (updated) this.selectTask(updated);
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.saving = false;
            }
        },
        async sendTest() {
            this.testing = true;
            try {
                await http.post('/api/dashboard/user-push/test', this.buildPayload());
                this.showToast(this.t('user_push.test_sent'), 'success');
                await this.fetchData();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.testing = false;
            }
        },
        confirmDelete() {
            if (this.form.id > 0) {
                this.deleteConfirm = true;
            }
        },
        async deleteSubscription() {
            this.deleteConfirm = false;
            if (!this.form.id) return;
            try {
                await http.delete(`/api/dashboard/user-push/${this.form.id}`);
                this.form = defaultForm('', '');
                this.isDraftNew = false;
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchData();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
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
