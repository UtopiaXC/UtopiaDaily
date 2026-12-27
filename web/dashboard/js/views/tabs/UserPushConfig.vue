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

            <div class="flex flex-wrap items-center gap-2">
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
            <div
                class="w-full md:w-72 lg:w-80 border-b md:border-b-0 md:border-r border-slate-200 dark:border-white/[0.09] p-3 space-y-1.5 overflow-y-auto flex-shrink-0"
                :class="mobilePanel === 'detail' && hasActiveForm ? 'hidden md:block' : 'block'"
            >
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
                    <div class="flex items-start justify-between gap-2">
                        <span class="font-medium text-sm text-slate-900 dark:text-white break-words min-w-0">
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
                    <div class="flex flex-wrap items-center justify-between gap-1.5 text-[11px] text-slate-500 dark:text-slate-400">
                        <span class="break-words">{{ channelsLabel(sub) }}</span>
                        <span class="font-mono shrink-0">{{ (sub.source_rules || []).length || 0 }} {{ t('user_push.unit_sources') }}</span>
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
            <div
                class="flex-1 overflow-y-auto p-1 sm:p-4 md:p-5"
                :class="mobilePanel === 'list' ? 'hidden md:block' : 'block'"
            >
                <div v-if="hasActiveForm" class="md:hidden mb-3">
                    <button type="button" @click="mobilePanel = 'list'" class="ui-btn-secondary text-xs py-1.5 px-3">
                        <span class="material-icons text-[16px]">arrow_back</span>
                        <span>{{ t('user_push.tasks') }}</span>
                    </button>
                </div>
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

                            <div class="sm:col-span-2">
                                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.channel') }}</label>
                                <n-select
                                    multiple
                                    :value="form.push_module_ids"
                                    @update:value="onChannelsChange"
                                    :options="pushModuleOptions"
                                    :placeholder="t('user_push.channels_required')"
                                />
                                <p class="text-[11px] text-slate-500 dark:text-slate-400 mt-1">{{ t('user_push.channels_hint') }}</p>
                            </div>

                            <!-- Dynamic per-channel user settings driven by plugin user_configs schema -->
                            <div
                                v-if="selectedChannelIds.length > 0"
                                class="sm:col-span-2 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-slate-50/60 dark:bg-[#18181c]/60 overflow-hidden"
                            >
                                <div class="px-3.5 py-2.5 border-b border-slate-200/80 dark:border-white/[0.08] flex flex-wrap items-center justify-between gap-2.5 bg-white/70 dark:bg-[#222227]/60">
                                    <div class="flex items-center gap-2 min-w-0">
                                        <span class="material-icons text-[16px] text-[#18a058] dark:text-[#63e2b7]">tune</span>
                                        <span class="text-xs font-semibold text-slate-800 dark:text-slate-200">
                                            {{ t('user_push.channel_config_title') }}
                                        </span>
                                        <span class="text-[10px] font-mono px-1.5 py-0.5 rounded bg-slate-100 dark:bg-[#28282e] text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-white/[0.1]">
                                            {{ selectedChannelIds.length }}
                                        </span>
                                    </div>
                                    <div class="flex items-center gap-2 w-full sm:w-auto sm:min-w-[220px]">
                                        <span class="text-[11px] text-slate-500 dark:text-slate-400 shrink-0">{{ t('user_push.channel_config_switch') }}</span>
                                        <CustomSelect
                                            v-model="activeConfigChannelId"
                                            :options="selectedChannelSelectOptions"
                                            class="flex-1"
                                        />
                                    </div>
                                </div>

                                <div v-if="activeConfigChannelId" class="p-3.5 space-y-3">
                                    <ModuleConfigFields
                                        v-if="activeChannelUserSchema.length > 0"
                                        :key="activeConfigChannelId"
                                        :fields="activeChannelUserSchema"
                                        :model-value="ensureChannelConfigMap(activeConfigChannelId)"
                                        :drafts-map="ensureChannelDraftsMap(activeConfigChannelId)"
                                        kind="push"
                                        :module-id="activeConfigChannelId"
                                        :placeholder-fn="getUserFieldPlaceholder"
                                        :t="t"
                                        :has-translation="hasTranslation"
                                    />
                                    <div v-else class="space-y-2">
                                        <p class="text-[11px] text-slate-500 dark:text-slate-400">{{ t('user_push.channel_config_empty') }}</p>
                                        <div>
                                            <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.target') }}</label>
                                            <input
                                                v-model="form.target"
                                                type="text"
                                                :placeholder="currentUser?.email || ''"
                                                class="ui-input"
                                            >
                                        </div>
                                    </div>
                                </div>
                            </div>

                            <div class="sm:col-span-2">
                                <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.theme') }}</label>
                                <CustomSelect v-model="form.theme_id" :options="pushThemeOptions" />
                            </div>

                            <div class="sm:col-span-2 grid grid-cols-1 sm:grid-cols-2 gap-3">
                                <div>
                                    <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.lookback_hours') }}</label>
                                    <input v-model.number="form.lookback_hours" type="number" min="1" max="720" class="ui-input font-mono">
                                </div>
                                <div>
                                    <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1.5">{{ t('user_push.max_items') }}</label>
                                    <input v-model.number="form.max_items" type="number" min="1" max="200" class="ui-input font-mono">
                                </div>
                            </div>

                            <div class="sm:col-span-2 pt-3 border-t border-slate-200 dark:border-white/[0.09] space-y-2.5">
                                <div class="flex items-center gap-1.5">
                                    <span class="text-xs font-semibold text-slate-700 dark:text-slate-300">{{ t('user_push.ai_display_title') }}</span>
                                    <div class="relative group flex items-center">
                                        <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                                        <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-64 max-w-[calc(100vw-3rem)] p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                            {{ t('user_push.ai_display_hint') }}
                                        </div>
                                    </div>
                                </div>
                                <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5">
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.show_tags" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.show_tags') }}</span>
                                    </label>
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.show_summary" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.show_summary') }}</span>
                                    </label>
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.show_author" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.show_author') }}</span>
                                    </label>
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.use_ai_title" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.use_ai_title') }}</span>
                                    </label>
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.use_translated_title" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.use_translated_title') }}</span>
                                    </label>
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.use_ai_summary" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.use_ai_summary') }}</span>
                                    </label>
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.use_translated_summary" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.use_translated_summary') }}</span>
                                    </label>
                                    <label class="p-2.5 rounded-md border border-slate-200 dark:border-white/[0.09] bg-slate-50/50 dark:bg-[#18181c]/60 flex items-center gap-2 cursor-pointer">
                                        <input type="checkbox" v-model="form.collapse_long_content" class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4 shrink-0">
                                        <span class="text-xs font-medium text-slate-800 dark:text-slate-200">{{ t('user_push.collapse_long_content') }}</span>
                                    </label>
                                </div>

                                <div v-if="form.collapse_long_content" class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
                                    <div>
                                        <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                                            {{ t('user_push.max_content_length') }}
                                            <span class="text-[11px] font-normal text-slate-400">({{ t('user_push.threshold_zero_hint') }})</span>
                                        </label>
                                        <input v-model.number="form.max_content_length" type="number" min="0" max="20000" class="ui-input font-mono">
                                    </div>
                                    <div>
                                        <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                                            {{ t('user_push.max_image_count') }}
                                            <span class="text-[11px] font-normal text-slate-400">({{ t('user_push.threshold_zero_hint') }})</span>
                                        </label>
                                        <input v-model.number="form.max_image_count" type="number" min="0" max="100" class="ui-input font-mono">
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
                        :global-defaults="globalDisplayDefaults"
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
                        <table class="hidden sm:table min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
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

                        <div class="sm:hidden p-3 space-y-2.5">
                            <div v-if="recentLogs.length === 0" class="py-8 text-center text-slate-400 text-xs">{{ t('push.logs_empty') }}</div>
                            <div
                                v-for="log in recentLogs"
                                :key="'m-' + log.id"
                                class="p-3 rounded-lg border border-slate-200 dark:border-white/[0.09] space-y-1.5 text-xs"
                            >
                                <div class="flex items-center justify-between gap-2">
                                    <span class="font-medium text-slate-900 dark:text-white">{{ channelLabel(log.push_module_id) }}</span>
                                    <span
                                        class="px-2 py-0.5 text-[10px] font-medium rounded border"
                                        :class="log.status === 'success'
                                            ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                            : 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900'"
                                    >
                                        {{ t('push.status.' + log.status, log.status) }}
                                    </span>
                                </div>
                                <div class="text-slate-600 dark:text-slate-300 break-all">{{ log.recipient }}</div>
                                <div class="flex items-center justify-between text-[11px] text-slate-400 font-mono">
                                    <span>{{ formatDate(log.created_at) }}</span>
                                    <span>{{ log.item_count }} {{ t('push.items') }}</span>
                                </div>
                            </div>
                        </div>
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
import { hydrateModuleFormValues } from '../../utils/moduleSlots.js';
import CustomSelect from '../../components/CustomSelect.vue';
import ConfirmModal from '../../components/ConfirmModal.vue';
import ModuleConfigFields from '../../components/ModuleConfigFields.vue';
import PushScheduleEditor from './userpush/PushScheduleEditor.vue';
import PushSourceRulesEditor from './userpush/PushSourceRulesEditor.vue';

function defaultForm(moduleId, userEmail) {
    const channelIds = moduleId ? [moduleId] : [];
    return {
        id: 0,
        name: '',
        push_module_id: moduleId || '',
        push_module_ids: channelIds,
        channel_configs: {},
        theme_id: '',
        enabled: true,
        target: '',
        schedules: [{ time_of_day: '08:00', frequency: 'daily' }],
        digest_title: 'Daily Digest',
        max_items: 25,
        lookback_hours: 24,
        show_tags: true,
        show_summary: true,
        show_author: true,
        use_ai_title: false,
        use_translated_title: false,
        use_ai_summary: false,
        use_translated_summary: false,
        collapse_long_content: false,
        max_content_length: 200,
        max_image_count: 3,
        source_rules: []
    };
}

export default {
    components: { CustomSelect, ConfirmModal, ModuleConfigFields, PushScheduleEditor, PushSourceRulesEditor },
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
            mobilePanel: 'list',
            subscriptions: [],
            pushModules: [],
            pushThemes: [],
            scraperModules: [],
            sourceClassification: [],
            quotas: { max_tasks: 5, max_schedules: 4, min_interval_minutes: 30 },
            recentLogs: [],
            activeConfigChannelId: '',
            channelDrafts: {},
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
        selectedChannelIds() {
            return Array.isArray(this.form.push_module_ids) ? this.form.push_module_ids.filter(Boolean) : [];
        },
        selectedChannelSelectOptions() {
            return this.selectedChannelIds.map(id => ({
                value: id,
                label: this.channelLabel(id)
            }));
        },
        activeChannelUserSchema() {
            const mod = this.pushModules.find(m => m.module_id === this.activeConfigChannelId);
            return Array.isArray(mod?.user_config) ? mod.user_config : [];
        },
        pushThemeOptions() {
            const opts = [{ value: '', label: this.t('user_push.theme_default') }];
            const channelIds = Array.isArray(this.form.push_module_ids) && this.form.push_module_ids.length > 0
                ? this.form.push_module_ids
                : (this.form.push_module_id ? [this.form.push_module_id] : []);
            (this.pushThemes || []).forEach(th => {
                if (!th.enabled) return;
                if (Array.isArray(th.compatible_channels) && th.compatible_channels.length > 0 && channelIds.length > 0) {
                    if (!channelIds.some(cid => th.compatible_channels.includes(cid))) return;
                }
                opts.push({
                    value: th.theme_id,
                    label: this.t(th.name, th.theme_id)
                });
            });
            return opts;
        },
        globalDisplayDefaults() {
            return {
                max_items: this.form.max_items || 25,
                lookback_hours: this.form.lookback_hours || 24,
                show_tags: this.form.show_tags !== false,
                show_summary: this.form.show_summary !== false,
                show_author: this.form.show_author !== false,
                use_ai_title: Boolean(this.form.use_ai_title),
                use_translated_title: Boolean(this.form.use_translated_title),
                use_ai_summary: Boolean(this.form.use_ai_summary),
                use_translated_summary: Boolean(this.form.use_translated_summary),
                collapse_long_content: Boolean(this.form.collapse_long_content),
                max_content_length: Math.max(0, Number(this.form.max_content_length) || 0),
                max_image_count: Math.max(0, Number(this.form.max_image_count) || 0)
            };
        },
        hasActiveForm() {
            return this.isDraftNew || this.form.id > 0;
        }
    },
    mounted() {
        this.fetchData();
    },
    methods: {
        hasTranslation(key) {
            if (!key) return false;
            const v = this.t(key, '');
            return Boolean(v && v !== key);
        },
        getUserFieldPlaceholder(field) {
            if (field?.default_from === 'user_email') {
                return this.currentUser?.email || '';
            }
            if (field?.default_from === 'user_name') {
                return this.currentUser?.username || '';
            }
            return '';
        },
        ensureChannelConfigMap(moduleId) {
            if (!this.form.channel_configs || typeof this.form.channel_configs !== 'object') {
                this.form.channel_configs = {};
            }
            if (!this.form.channel_configs[moduleId] || typeof this.form.channel_configs[moduleId] !== 'object') {
                const mod = this.pushModules.find(m => m.module_id === moduleId);
                const schema = Array.isArray(mod?.user_config) ? mod.user_config : [];
                const { vals, drafts } = hydrateModuleFormValues(schema);
                this.form.channel_configs[moduleId] = vals;
                this.channelDrafts[moduleId] = drafts;
            }
            return this.form.channel_configs[moduleId];
        },
        ensureChannelDraftsMap(moduleId) {
            if (!this.channelDrafts[moduleId] || typeof this.channelDrafts[moduleId] !== 'object') {
                const mod = this.pushModules.find(m => m.module_id === moduleId);
                const schema = Array.isArray(mod?.user_config) ? mod.user_config : [];
                const { drafts } = hydrateModuleFormValues(schema);
                this.channelDrafts[moduleId] = drafts;
            }
            return this.channelDrafts[moduleId];
        },
        onChannelsChange(val) {
            const prev = Array.isArray(this.form.push_module_ids) ? [...this.form.push_module_ids] : [];
            const list = Array.isArray(val) ? val.filter(Boolean) : [];
            const added = list.find(id => !prev.includes(id));
            this.form.push_module_ids = list;
            this.form.push_module_id = list[0] || '';
            list.forEach(id => this.ensureChannelConfigMap(id));
            if (added) {
                this.activeConfigChannelId = added;
            } else if (!list.includes(this.activeConfigChannelId)) {
                this.activeConfigChannelId = list[0] || '';
            }
        },
        channelLabel(moduleId) {
            const mod = this.pushModules.find(m => m.module_id === moduleId);
            return mod ? this.t(mod.name, mod.module_id) : moduleId;
        },
        channelsLabel(sub) {
            const ids = Array.isArray(sub?.push_module_ids) && sub.push_module_ids.length > 0
                ? sub.push_module_ids
                : (sub?.push_module_id ? [sub.push_module_id] : []);
            return ids.map(id => this.channelLabel(id)).join(', ');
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
                    this.populateFormFromSubscription(matched);
                } else if (this.enabledPushModules.length > 0) {
                    this.createNewTask(true);
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loading = false;
            }
        },
        populateFormFromSubscription(sub) {
            this.isDraftNew = false;
            const rules = Array.isArray(sub.source_rules) && sub.source_rules.length > 0
                ? sub.source_rules.map(r => ({
                    scraper_module_id: r.scraper_module_id,
                    override_global: Boolean(r.override_global),
                    max_items_override: r.max_items_override || 0,
                    lookback_hours_override: r.lookback_hours_override || 0,
                    show_tags: r.show_tags !== false,
                    show_summary: r.show_summary !== false,
                    show_author: r.show_author !== false,
                    use_ai_title: Boolean(r.use_ai_title),
                    use_translated_title: Boolean(r.use_translated_title),
                    use_ai_summary: Boolean(r.use_ai_summary),
                    use_translated_summary: Boolean(r.use_translated_summary),
                    collapse_long_content: Boolean(r.collapse_long_content),
                    max_content_length: typeof r.max_content_length === 'number' ? r.max_content_length : 200,
                    max_image_count: typeof r.max_image_count === 'number' ? r.max_image_count : 3,
                    summary_only: Boolean(r.summary_only),
                    tag_match_mode: r.tag_match_mode === 'all' ? 'all' : 'any',
                    tag_ids: Array.isArray(r.tag_ids) ? [...r.tag_ids] : []
                }))
                : (Array.isArray(sub.source_ids) ? sub.source_ids.map(id => ({
                    scraper_module_id: id,
                    override_global: false,
                    max_items_override: 0,
                    lookback_hours_override: 0,
                    show_tags: true,
                    show_summary: true,
                    show_author: true,
                    use_ai_title: false,
                    use_translated_title: false,
                    use_ai_summary: false,
                    use_translated_summary: false,
                    collapse_long_content: false,
                    max_content_length: 200,
                    max_image_count: 3,
                    summary_only: false,
                    tag_match_mode: 'any',
                    tag_ids: []
                })) : []);
            const schedules = Array.isArray(sub.schedules) && sub.schedules.length > 0
                ? sub.schedules.map(s => ({ time_of_day: s.time_of_day, frequency: s.frequency || 'daily' }))
                : [{ time_of_day: '08:00', frequency: 'daily' }];
            const channelIds = Array.isArray(sub.push_module_ids) && sub.push_module_ids.length > 0
                ? [...sub.push_module_ids]
                : (sub.push_module_id ? [sub.push_module_id] : []);
            const nextChannelConfigs = {};
            const nextDrafts = {};
            channelIds.forEach(chId => {
                const mod = this.pushModules.find(m => m.module_id === chId);
                const schema = Array.isArray(mod?.user_config) ? mod.user_config : [];
                const saved = sub.channel_configs && sub.channel_configs[chId] && typeof sub.channel_configs[chId] === 'object'
                    ? sub.channel_configs[chId]
                    : null;
                const { vals, drafts } = hydrateModuleFormValues(schema.map(f => {
                    if (saved && Object.prototype.hasOwnProperty.call(saved, f.key)) {
                        return { ...f, value: saved[f.key] };
                    }
                    return f;
                }));
                if (saved) {
                    Object.keys(saved).forEach(k => {
                        if (k.endsWith('__options') && saved[k] && typeof saved[k] === 'object') {
                            vals[k] = JSON.parse(JSON.stringify(saved[k]));
                        }
                    });
                }
                nextChannelConfigs[chId] = vals;
                nextDrafts[chId] = drafts;
            });
            this.channelDrafts = nextDrafts;

            this.form = {
                id: sub.id,
                name: sub.name || '',
                push_module_id: channelIds[0] || '',
                push_module_ids: channelIds,
                channel_configs: nextChannelConfigs,
                theme_id: sub.theme_id || '',
                enabled: Boolean(sub.enabled),
                target: sub.target || '',
                schedules,
                digest_title: sub.digest_title || 'Daily Digest',
                max_items: sub.max_items || 25,
                lookback_hours: sub.lookback_hours || 24,
                show_tags: sub.show_tags !== false,
                show_summary: sub.show_summary !== false,
                show_author: sub.show_author !== false,
                use_ai_title: Boolean(sub.use_ai_title),
                use_translated_title: Boolean(sub.use_translated_title),
                use_ai_summary: Boolean(sub.use_ai_summary),
                use_translated_summary: Boolean(sub.use_translated_summary),
                collapse_long_content: Boolean(sub.collapse_long_content),
                max_content_length: typeof sub.max_content_length === 'number' ? sub.max_content_length : 200,
                max_image_count: typeof sub.max_image_count === 'number' ? sub.max_image_count : 3,
                source_rules: rules
            };
            if (!channelIds.includes(this.activeConfigChannelId)) {
                this.activeConfigChannelId = channelIds[0] || '';
            }
        },
        selectTask(sub) {
            this.populateFormFromSubscription(sub);
            this.mobilePanel = 'detail';
        },
        createNewTask(initialLoad = false) {
            this.isDraftNew = true;
            const firstId = this.enabledPushModules[0]?.module_id || '';
            this.channelDrafts = {};
            this.form = defaultForm(firstId, this.currentUser?.email || '');
            this.activeConfigChannelId = firstId;
            if (firstId) {
                this.ensureChannelConfigMap(firstId);
            }
            if (!initialLoad) {
                this.mobilePanel = 'detail';
            }
        },
        buildPayload() {
            const channelIds = Array.isArray(this.form.push_module_ids) && this.form.push_module_ids.length > 0
                ? this.form.push_module_ids
                : (this.form.push_module_id ? [this.form.push_module_id] : []);
            const channelConfigs = {};
            channelIds.forEach(chId => {
                const mod = this.pushModules.find(m => m.module_id === chId);
                const schema = Array.isArray(mod?.user_config) ? mod.user_config : [];
                if (schema.length === 0) return;
                const rawMap = this.form.channel_configs?.[chId] || {};
                const clean = {};
                schema.forEach(f => {
                    const val = rawMap[f.key];
                    if (f.type === 'int') {
                        clean[f.key] = String(val ?? '0');
                    } else if (val !== undefined) {
                        clean[f.key] = val;
                    }
                    const hasLinked = (Array.isArray(f.item_configs) && f.item_configs.length > 0) ||
                        Boolean(f.option_configs && Object.keys(f.option_configs).length > 0);
                    if (hasLinked) {
                        const optKey = `${f.key}__options`;
                        if (rawMap[optKey] && typeof rawMap[optKey] === 'object') {
                            clean[optKey] = rawMap[optKey];
                        }
                    }
                });
                channelConfigs[chId] = clean;
            });
            return {
                id: this.form.id || 0,
                name: this.form.name.trim(),
                push_module_id: channelIds[0] || '',
                push_module_ids: channelIds,
                channel_configs: channelConfigs,
                theme_id: this.form.theme_id || '',
                enabled: Boolean(this.form.enabled),
                target: this.form.target.trim(),
                schedules: this.form.schedules || [],
                digest_title: this.form.digest_title.trim(),
                max_items: Number(this.form.max_items) || 25,
                lookback_hours: Number(this.form.lookback_hours) || 24,
                show_tags: this.form.show_tags !== false,
                show_summary: this.form.show_summary !== false,
                show_author: this.form.show_author !== false,
                use_ai_title: Boolean(this.form.use_ai_title),
                use_translated_title: Boolean(this.form.use_translated_title),
                use_ai_summary: Boolean(this.form.use_ai_summary),
                use_translated_summary: Boolean(this.form.use_translated_summary),
                collapse_long_content: Boolean(this.form.collapse_long_content),
                max_content_length: Math.max(0, Number(this.form.max_content_length) || 0),
                max_image_count: Math.max(0, Number(this.form.max_image_count) || 0),
                source_rules: this.form.source_rules || []
            };
        },
        async saveSubscription() {
            const payload = this.buildPayload();
            if (!payload.push_module_ids || payload.push_module_ids.length === 0) {
                this.showToast(this.t('user_push.channels_required'), 'warning');
                return;
            }
            this.saving = true;
            try {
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
            const payload = this.buildPayload();
            if (!payload.push_module_ids || payload.push_module_ids.length === 0) {
                this.showToast(this.t('user_push.channels_required'), 'warning');
                return;
            }
            this.testing = true;
            try {
                await http.post('/api/dashboard/user-push/test', payload);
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
                this.mobilePanel = 'list';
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
