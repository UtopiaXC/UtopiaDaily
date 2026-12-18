<template>
    <div class="ui-surface flex flex-col h-full">
        <div class="ui-surface-header pb-0">
            <div class="flex flex-wrap justify-between items-center gap-3 pb-3">
                <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">{{ t('push.modules') }}</h1>
                <div class="flex items-center gap-2">
                    <StoreButton
                        v-if="canViewStore"
                        :kinds="['push', 'push_theme']"
                        :t="t"
                        @click="storeOpen = true"
                    />
                    <button
                        v-if="canEdit && activeView === 'channels'"
                        @click="reloadModules"
                        :disabled="reloading"
                        class="ui-btn-secondary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': reloading }">refresh</span>
                        <span>{{ t('scraper.reload_modules') }}</span>
                    </button>
                    <button
                        v-else-if="activeView === 'logs'"
                        @click="fetchLogs"
                        class="ui-btn-secondary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': loadingLogs }">refresh</span>
                        <span>{{ t('common.refresh') }}</span>
                    </button>
                </div>
            </div>

            <div class="flex gap-6 overflow-x-auto">
                <button
                    @click="activeView = 'channels'"
                    :class="[
                        'pb-2.5 px-1 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
                        activeView === 'channels'
                            ? 'border-[#18a058] dark:border-[#63e2b7] text-[#18a058] dark:text-[#63e2b7]'
                            : 'border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                    ]"
                >
                    {{ t('push.tab.channels') }}
                </button>
                <button
                    @click="switchToThemes"
                    :class="[
                        'pb-2.5 px-1 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
                        activeView === 'themes'
                            ? 'border-[#18a058] dark:border-[#63e2b7] text-[#18a058] dark:text-[#63e2b7]'
                            : 'border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                    ]"
                >
                    {{ t('push.tab.themes') }}
                </button>
                <button
                    @click="activeView = 'logs'"
                    :class="[
                        'pb-2.5 px-1 text-sm font-medium border-b-2 transition-colors whitespace-nowrap',
                        activeView === 'logs'
                            ? 'border-[#18a058] dark:border-[#63e2b7] text-[#18a058] dark:text-[#63e2b7]'
                            : 'border-transparent text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                    ]"
                >
                    {{ t('push.tab.logs') }}
                </button>
            </div>
        </div>

        <!-- Channels Master-Detail View -->
        <div v-if="activeView === 'channels'" class="flex-1 overflow-hidden flex flex-col md:flex-row">
            <div
                class="border-b md:border-b-0 md:border-r border-slate-200 dark:border-white/[0.09] flex flex-col"
                :class="selectedModule ? 'hidden md:flex md:w-72 lg:w-80 flex-shrink-0' : 'w-full flex-1 md:w-72 lg:w-80 md:flex-none'"
            >
                <div class="flex-1 overflow-y-auto p-2.5 space-y-1.5">
                    <div v-if="loadingList" class="p-6 text-center text-slate-400 text-xs">
                        {{ t('common.loading') }}
                    </div>
                    <div v-else-if="modules.length === 0" class="p-6 text-center text-slate-400 text-xs">
                        {{ t('common.no_data') }}
                    </div>
                    <div
                        v-for="mod in modules"
                        :key="mod.module_id"
                        @click="selectModule(mod)"
                        class="p-3 rounded-md cursor-pointer transition-colors flex flex-col gap-2 border"
                        :class="selectedModule && selectedModule.module_id === mod.module_id
                            ? 'bg-emerald-50/70 dark:bg-[#63e2b7]/[0.12] border-emerald-200 dark:border-[#63e2b7]/30'
                            : 'hover:bg-slate-50 dark:hover:bg-[#28282e]/50 border-transparent'"
                    >
                        <div class="flex justify-between items-start gap-2">
                            <div class="font-medium text-sm text-slate-900 dark:text-white break-words min-w-0">{{ t(mod.name, mod.module_id) }}</div>
                            <div class="text-[11px] text-slate-400 font-mono flex-shrink-0">{{ mod.version }}</div>
                        </div>

                        <div class="flex items-center gap-1.5 flex-wrap">
                            <span
                                class="text-[10px] px-1.5 py-0.5 rounded border font-medium uppercase tracking-wider"
                                :class="mod.source === 'external'
                                    ? 'bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/40 dark:text-indigo-300 dark:border-indigo-900'
                                    : 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30'"
                            >
                                {{ t('scraper.source.' + mod.source, mod.source) }}
                            </span>
                            <span
                                v-if="mod.runtime && mod.runtime !== 'builtin'"
                                class="text-[10px] px-1.5 py-0.5 rounded border font-mono font-medium bg-slate-100 text-slate-700 border-slate-200 dark:bg-[#28282e] dark:text-slate-300 dark:border-white/[0.12]"
                            >
                                {{ t('scraper.runtime.' + mod.runtime, mod.runtime) }}
                            </span>
                            <span
                                class="text-[10px] px-1.5 py-0.5 rounded border font-medium"
                                :class="mod.is_enable
                                    ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                    : 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900'"
                            >
                                {{ mod.is_enable ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                            </span>
                            <span
                                v-if="mod.source === 'external'"
                                class="text-[10px] px-1.5 py-0.5 rounded border font-medium"
                                :class="mod.env_ready
                                    ? 'bg-teal-50 text-teal-700 border-teal-200 dark:bg-teal-950/40 dark:text-teal-300 dark:border-teal-900'
                                    : 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-300 dark:border-amber-900'"
                            >
                                {{ mod.env_ready ? t('scraper.env.ready') : t('scraper.env.pending') }}
                            </span>
                        </div>
                    </div>
                </div>
            </div>

            <div
                class="flex-1 flex flex-col overflow-hidden"
                :class="selectedModule ? 'w-full' : 'hidden md:flex'"
            >
                <div v-if="selectedModule" class="flex flex-col h-full overflow-y-auto">
                    <div class="p-4 md:p-5 border-b border-slate-200 dark:border-white/[0.09] bg-slate-50/40 dark:bg-[#222227]">
                        <div class="flex items-start gap-3 mb-3">
                            <button
                                @click="clearSelectedModule"
                                class="md:hidden p-1 -ml-1 rounded-md hover:bg-slate-100 dark:hover:bg-[#28282e] text-slate-500"
                            >
                                <span class="material-icons">arrow_back</span>
                            </button>
                            <div class="flex-1 min-w-0">
                                <h2 class="text-lg font-semibold text-slate-900 dark:text-white break-words">
                                    {{ t(selectedModule.name, selectedModule.module_id) }}
                                </h2>
                                <p class="text-slate-500 dark:text-slate-400 text-xs mt-1">
                                    {{ t(selectedModule.description, '') }}
                                </p>
                            </div>
                        </div>

                        <div class="flex flex-wrap gap-x-5 gap-y-1.5 text-xs text-slate-500 dark:text-slate-400 mb-4">
                            <span class="flex items-center gap-1">
                                <span class="material-icons text-[14px]">fingerprint</span>
                                <span class="font-mono">{{ selectedModule.module_id }}</span>
                            </span>
                            <span class="flex items-center gap-1">
                                <span class="material-icons text-[14px]">person</span>
                                <span>{{ selectedModule.author }}</span>
                            </span>
                            <span class="flex items-center gap-1">
                                <span class="material-icons text-[14px]">tag</span>
                                <span class="font-mono">{{ selectedModule.version }}</span>
                            </span>
                            <span class="flex items-center gap-1">
                                <span class="material-icons text-[14px]">extension</span>
                                <span>{{ t('scraper.source.' + selectedModule.source, selectedModule.source) }}</span>
                            </span>
                            <span v-if="selectedModule.runtime" class="flex items-center gap-1">
                                <span class="material-icons text-[14px]">terminal</span>
                                <span class="font-mono">{{ t('scraper.runtime.' + selectedModule.runtime, selectedModule.runtime) }}</span>
                            </span>
                        </div>

                        <div v-if="canEdit" class="flex flex-wrap gap-2.5 justify-end">
                            <ModuleSlotArea
                                v-if="moduleDetail && getSlotsFor('header').length > 0"
                                :items="getSlotsFor('header')"
                                kind="push"
                                :module-id="selectedModule.module_id"
                                :running-map="slotRunning"
                                :frame-heights="slotFrameHeights"
                                :register-frame="registerSlotFrame"
                                :t="t"
                                :has-translation="hasTranslation"
                                @trigger="act => triggerSlotAction(act)"
                                @frame-ready="notifyAllSlotFrames"
                            />
                            <div v-if="selectedModule.source === 'external'" class="flex items-center gap-1.5">
                                <button
                                    @click="prepareEnv"
                                    :disabled="preparingEnv"
                                    class="ui-btn-secondary text-xs py-1.5 px-3"
                                >
                                    <span class="material-icons text-[15px]" :class="{ 'animate-spin': preparingEnv }">build</span>
                                    <span>{{ preparingEnv ? t('scraper.env.rebuilding') : t('scraper.prepare_env') }}</span>
                                </button>
                                <div class="relative group flex items-center">
                                    <span class="material-icons text-slate-400 text-[16px] cursor-help hover:text-emerald-500">help_outline</span>
                                    <div class="absolute right-0 bottom-full mb-2 w-60 p-2 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                        {{ t('scraper.prepare_env_hint') }}
                                    </div>
                                </div>
                            </div>

                            <button
                                @click="requestToggleEnable"
                                :disabled="enabling"
                                class="text-xs py-1.5 px-3.5"
                                :class="selectedModule.is_enable ? 'ui-btn-danger' : 'ui-btn-emerald'"
                            >
                                <span class="material-icons text-[15px]" :class="{ 'animate-spin': enabling }">
                                    {{ enabling ? 'sync' : (selectedModule.is_enable ? 'power_settings_new' : 'play_arrow') }}
                                </span>
                                <span>{{ enabling ? t('common.enabling') : (selectedModule.is_enable ? t('common.disable') : t('common.enable')) }}</span>
                            </button>
                        </div>
                    </div>

                    <div class="p-4 md:p-5 space-y-5">
                        <div v-if="loadingDetail" class="flex justify-center py-8">
                            <span class="material-icons animate-spin text-2xl text-[#18a058]">sync</span>
                        </div>

                        <template v-else-if="moduleDetail">
                            <div v-if="getSlotsFor('detail_top').length > 0" class="flex flex-col gap-3">
                                <ModuleSlotArea
                                    :items="getSlotsFor('detail_top')"
                                    kind="push"
                                    :module-id="selectedModule.module_id"
                                    :running-map="slotRunning"
                                    :frame-heights="slotFrameHeights"
                                    :register-frame="registerSlotFrame"
                                    :disabled="!canEdit"
                                    :t="t"
                                    :has-translation="hasTranslation"
                                    @trigger="act => triggerSlotAction(act)"
                                    @frame-ready="notifyAllSlotFrames"
                                />
                            </div>

                            <div class="ui-card">
                            <div class="ui-card-header">
                                <div class="flex items-center gap-2">
                                    <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">tune</span>
                                    <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                                        {{ t('scraper.config.settings') }}
                                    </span>
                                </div>
                                <div v-if="canEdit" class="flex flex-wrap items-center gap-2">
                                    <ModuleSlotArea
                                        v-if="getSlotsFor('config_toolbar').length > 0"
                                        :items="getSlotsFor('config_toolbar')"
                                        kind="push"
                                        :module-id="selectedModule.module_id"
                                        :running-map="slotRunning"
                                        :frame-heights="slotFrameHeights"
                                        :register-frame="registerSlotFrame"
                                        :t="t"
                                        :has-translation="hasTranslation"
                                        @trigger="act => triggerSlotAction(act)"
                                        @frame-ready="notifyAllSlotFrames"
                                    />
                                    <button
                                        @click="openTestModal"
                                        :disabled="testing"
                                        class="ui-btn-secondary text-xs py-1.5 px-3"
                                    >
                                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': testing }">
                                            {{ testing ? 'sync' : 'wifi_tethering' }}
                                        </span>
                                        <span>{{ testing ? t('common.testing') : t('scraper.config.test') }}</span>
                                    </button>
                                    <AutoSaveStatus :status="configSaveStatus" :t="t" />
                                </div>
                            </div>

                            <div class="p-4">
                                <div v-if="getSlotsFor('config_top').length > 0" class="flex flex-wrap gap-2 mb-4">
                                    <ModuleSlotArea
                                        :items="getSlotsFor('config_top')"
                                        kind="push"
                                        :module-id="selectedModule.module_id"
                                        :running-map="slotRunning"
                                        :frame-heights="slotFrameHeights"
                                        :register-frame="registerSlotFrame"
                                        :disabled="!canEdit"
                                        :t="t"
                                        :has-translation="hasTranslation"
                                        @trigger="act => triggerSlotAction(act)"
                                        @frame-ready="notifyAllSlotFrames"
                                    />
                                </div>
                                <div v-if="!moduleDetail.config || moduleDetail.config.length === 0" class="text-xs text-slate-400 py-4 text-center">
                                    {{ t('push.no_config') }}
                                </div>

                                <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
                                    <div v-for="field in sortedConfigFields" :key="field.key" class="flex flex-col gap-1.5">
                                        <div class="flex items-center gap-1.5">
                                            <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">
                                                {{ t(field.description, field.key) }}
                                            </label>
                                            <div v-if="hasTranslation(field.hint)" class="relative group flex items-center">
                                                <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                                                <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-64 p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                                    {{ t(field.hint) }}
                                                </div>
                                            </div>
                                        </div>

                                        <div v-if="field.type === 'array'" class="space-y-2">
                                            <div class="flex flex-wrap gap-1.5">
                                                <span
                                                    v-for="(item, idx) in (formValues[field.key] || [])"
                                                    :key="idx"
                                                    class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded text-xs font-medium bg-emerald-50 text-emerald-700 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 border border-emerald-200 dark:border-[#63e2b7]/30 max-w-full"
                                                >
                                                    <template v-if="field.display_separator && parseFieldChip(field, item).label">
                                                        <span class="break-all">{{ parseFieldChip(field, item).label }}</span>
                                                        <span class="text-[11px] font-mono opacity-75">({{ parseFieldChip(field, item).rawVal }})</span>
                                                    </template>
                                                    <span v-else class="break-all">{{ item }}</span>
                                                    <button
                                                        v-if="canEdit && !isFieldDisabled(field)"
                                                        type="button"
                                                        @click="removeArrayItem(field.key, idx)"
                                                        class="hover:text-rose-500 flex items-center shrink-0"
                                                    >
                                                        <span class="material-icons text-[14px]">close</span>
                                                    </button>
                                                </span>
                                            </div>
                                            <div v-if="canEdit && !isFieldDisabled(field)" class="flex flex-wrap gap-2">
                                                <input
                                                    v-model="arrayDrafts[field.key]"
                                                    @keyup.enter.prevent="addArrayItemWithField(field)"
                                                    type="text"
                                                    :placeholder="t('scraper.array_placeholder')"
                                                    class="ui-input flex-1 min-w-[140px] py-1.5"
                                                >
                                                <button
                                                    type="button"
                                                    @click="addArrayItemWithField(field)"
                                                    :disabled="Boolean(slotRunning['resolve:' + field.key])"
                                                    class="ui-btn-secondary py-1.5 px-3 text-xs shrink-0"
                                                >
                                                    <span class="material-icons text-[15px]" :class="{ 'animate-spin': Boolean(slotRunning['resolve:' + field.key]) }">
                                                        {{ slotRunning['resolve:' + field.key] ? 'sync' : 'add' }}
                                                    </span>
                                                    <span>{{ t('common.add') }}</span>
                                                </button>
                                                <ModuleSlotArea
                                                    v-if="field.actions && field.actions.length > 0"
                                                    :items="field.actions"
                                                    kind="push"
                                                    :module-id="selectedModule.module_id"
                                                    :running-map="slotRunning"
                                                    :run-prefix="field.key + ':'"
                                                    :frame-heights="slotFrameHeights"
                                                    :register-frame="registerSlotFrame"
                                                    compact
                                                    :t="t"
                                                    :has-translation="hasTranslation"
                                                    @trigger="act => triggerSlotAction(act, field)"
                                                    @frame-ready="notifyAllSlotFrames"
                                                />
                                            </div>
                                        </div>

                                        <CustomSelect
                                            v-else-if="field.type === 'select'"
                                            v-model="formValues[field.key]"
                                            :options="field.options || []"
                                            :disabled="!canEdit || isFieldDisabled(field)"
                                        />

                                        <CustomSelect
                                            v-else-if="field.type === 'bool' || field.type === 'boolean'"
                                            v-model="formValues[field.key]"
                                            :options="[
                                                { label: t('common.true'), value: true },
                                                { label: t('common.false'), value: false }
                                            ]"
                                            :disabled="!canEdit || isFieldDisabled(field)"
                                        />

                                        <input
                                            v-else-if="field.type === 'int'"
                                            v-model="formValues[field.key]"
                                            type="number"
                                            :disabled="!canEdit || isFieldDisabled(field)"
                                            class="ui-input"
                                        >

                                        <input
                                            v-else
                                            v-model="formValues[field.key]"
                                            :type="field.secret || field.type === 'password' ? 'password' : 'text'"
                                            :disabled="!canEdit || isFieldDisabled(field)"
                                            class="ui-input"
                                        >
                                    </div>
                                </div>
                                <div v-if="getSlotsFor('config_bottom').length > 0" class="flex flex-col gap-3 mt-4 pt-4 border-t border-slate-200 dark:border-white/[0.08]">
                                    <ModuleSlotArea
                                        :items="getSlotsFor('config_bottom')"
                                        kind="push"
                                        :module-id="selectedModule.module_id"
                                        :running-map="slotRunning"
                                        :frame-heights="slotFrameHeights"
                                        :register-frame="registerSlotFrame"
                                        :disabled="!canEdit"
                                        :t="t"
                                        :has-translation="hasTranslation"
                                        @trigger="act => triggerSlotAction(act)"
                                        @frame-ready="notifyAllSlotFrames"
                                    />
                                </div>
                            </div>
                        </div>

                        <div class="ui-card">
                            <div class="ui-card-header flex-wrap gap-3">
                                <div class="flex items-center gap-2">
                                    <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">lan</span>
                                    <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                                        {{ t('config.proxy.module_card_title') }}
                                    </span>
                                    <n-tooltip trigger="hover" placement="right">
                                        <template #trigger>
                                            <span class="material-icons-outlined text-zinc-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] text-[15px] cursor-help">info</span>
                                        </template>
                                        <div class="max-w-xs text-xs">{{ t('config.proxy.module_card_hint') }}</div>
                                    </n-tooltip>
                                </div>
                                <AutoSaveStatus v-if="canEdit" :status="proxySaveStatus" :t="t" />
                            </div>
                            <div class="p-4">
                                <CustomSelect
                                    v-model="selectedProxyId"
                                    :options="proxySelectOptions"
                                    :disabled="!canEdit"
                                    @update:modelValue="saveModuleProxy"
                                />
                            </div>
                        </div>

                        <div class="ui-card">
                            <div class="ui-card-header flex-wrap gap-3">
                                <div class="flex items-center gap-2">
                                    <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">timer</span>
                                    <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                                        {{ t('module.timeout.card_title') }}
                                    </span>
                                    <n-tooltip trigger="hover" placement="right">
                                        <template #trigger>
                                            <span class="material-icons-outlined text-zinc-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] text-[15px] cursor-help">info</span>
                                        </template>
                                        <div class="max-w-xs text-xs">{{ t('module.timeout.card_hint') }}</div>
                                    </n-tooltip>
                                </div>
                                <AutoSaveStatus v-if="canEdit" :status="timeoutSaveStatus" :t="t" />
                            </div>
                            <div class="p-4 space-y-3">
                                <label class="inline-flex items-center gap-2.5 cursor-pointer select-none">
                                    <input
                                        type="checkbox"
                                        v-model="overrideTimeout"
                                        :disabled="!canEdit"
                                        @change="onToggleTimeoutOverride"
                                        class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                                    >
                                    <span class="text-sm font-medium text-slate-800 dark:text-slate-200">{{ t('module.timeout.override') }}</span>
                                </label>
                                <div v-if="overrideTimeout" class="flex flex-wrap items-center gap-2">
                                    <input
                                        v-model.number="timeoutSecondsValue"
                                        type="number"
                                        min="5"
                                        max="86400"
                                        :disabled="!canEdit"
                                        @change="saveModuleTimeout"
                                        class="ui-input w-40 font-mono text-sm"
                                    >
                                    <span class="text-xs text-slate-500 dark:text-slate-400">{{ t('module.timeout.seconds_unit') }}</span>
                                </div>
                                <div v-else class="text-xs text-slate-500 dark:text-slate-400">
                                    {{ t('module.timeout.follow_system') }}
                                </div>
                            </div>
                        </div>

                        <div v-if="getSlotsFor('detail_bottom').length > 0" class="flex flex-col gap-3">
                            <ModuleSlotArea
                                :items="getSlotsFor('detail_bottom')"
                                kind="push"
                                :module-id="selectedModule.module_id"
                                :running-map="slotRunning"
                                :frame-heights="slotFrameHeights"
                                :register-frame="registerSlotFrame"
                                :disabled="!canEdit"
                                :t="t"
                                :has-translation="hasTranslation"
                                @trigger="act => triggerSlotAction(act)"
                                @frame-ready="notifyAllSlotFrames"
                            />
                        </div>
                        </template>
                    </div>
                </div>

                <div v-else class="flex-1 flex flex-col items-center justify-center text-slate-400 dark:text-slate-500 p-8 text-center">
                    <span class="material-icons text-4xl mb-2 opacity-40">send</span>
                    <p class="text-xs">{{ t('scraper.select_module') }}</p>
                </div>
            </div>
        </div>

        <!-- Push Themes View -->
        <div v-else-if="activeView === 'themes'" class="flex-1 overflow-hidden flex flex-col md:flex-row">
            <div class="w-full md:w-72 lg:w-80 border-b md:border-b-0 md:border-r border-slate-200 dark:border-white/[0.09] flex flex-col flex-shrink-0">
                <div class="p-3 border-b border-slate-200 dark:border-white/[0.09] flex items-center justify-between">
                    <span class="text-xs font-semibold uppercase tracking-wider text-slate-500">{{ t('push.tab.themes') }}</span>
                    <button
                        v-if="canEdit"
                        @click="reloadPushThemes"
                        :disabled="reloadingThemes"
                        class="ui-btn-secondary py-1 px-2 text-xs"
                    >
                        <span class="material-icons text-[14px]" :class="{ 'animate-spin': reloadingThemes }">refresh</span>
                        <span>{{ t('theme.reload') }}</span>
                    </button>
                </div>
                <div class="flex-1 overflow-y-auto p-2.5 space-y-1.5">
                    <div
                        v-for="th in pushThemes"
                        :key="th.theme_id"
                        @click="selectPushTheme(th)"
                        class="p-3 rounded-md cursor-pointer transition-colors border space-y-1.5"
                        :class="selectedPushTheme && selectedPushTheme.theme_id === th.theme_id
                            ? 'bg-emerald-50/70 dark:bg-[#63e2b7]/[0.12] border-emerald-200 dark:border-[#63e2b7]/30'
                            : 'hover:bg-slate-50 dark:hover:bg-[#28282e]/50 border-transparent'"
                    >
                        <div class="flex items-center justify-between gap-2">
                            <span class="font-medium text-sm text-slate-900 dark:text-white truncate">{{ t(th.name, th.theme_id) }}</span>
                            <span class="text-[11px] font-mono text-slate-400">{{ th.version }}</span>
                        </div>
                        <div class="flex flex-wrap items-center gap-1.5">
                            <span
                                class="text-[10px] px-1.5 py-0.5 rounded border font-medium uppercase"
                                :class="th.source === 'external'
                                    ? 'bg-indigo-50 text-indigo-700 border-indigo-200 dark:bg-indigo-950/40 dark:text-indigo-300 dark:border-indigo-900'
                                    : 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30'"
                            >
                                {{ t('theme.source.' + th.source, th.source) }}
                            </span>
                            <span v-if="th.is_default" class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-500 dark:bg-[#63e2b7] text-white font-medium">
                                {{ t('theme.default_badge') }}
                            </span>
                            <span
                                class="text-[10px] px-1.5 py-0.5 rounded border font-medium"
                                :class="th.enabled
                                    ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                    : 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]'"
                            >
                                {{ th.enabled ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                            </span>
                        </div>
                    </div>
                </div>
            </div>

            <div class="flex-1 overflow-y-auto p-5 space-y-5">
                <template v-if="selectedPushTheme">
                    <div class="flex flex-wrap items-start justify-between gap-3">
                        <div>
                            <h2 class="text-lg font-semibold text-slate-900 dark:text-white">{{ t(selectedPushTheme.name, selectedPushTheme.theme_id) }}</h2>
                            <p v-if="hasTranslation(selectedPushTheme.description)" class="text-xs text-slate-500 dark:text-slate-400 mt-1">
                                {{ t(selectedPushTheme.description) }}
                            </p>
                        </div>
                        <div v-if="canEdit" class="flex flex-wrap items-center gap-2">
                            <button
                                v-if="!selectedPushTheme.is_default"
                                @click="togglePushThemeEnabled(selectedPushTheme)"
                                class="ui-btn-secondary text-xs py-1.5 px-3"
                            >
                                {{ selectedPushTheme.enabled ? t('common.disable') : t('common.enable') }}
                            </button>
                            <button
                                v-if="!selectedPushTheme.is_default"
                                @click="setDefaultPushTheme(selectedPushTheme.theme_id)"
                                class="ui-btn-secondary text-xs py-1.5 px-3 text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25"
                            >
                                {{ t('theme.set_default') }}
                            </button>
                        </div>
                    </div>

                    <div v-if="pushThemeDetail && pushThemeDetail.config && pushThemeDetail.config.length > 0" class="ui-card">
                        <div class="ui-card-header">
                            <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">{{ t('theme.configure') }}</span>
                            <div v-if="canEdit" class="flex items-center gap-2">
                                <button @click="previewActivePushTheme" class="ui-btn-secondary text-xs py-1 px-2.5">
                                    {{ t('theme.preview') }}
                                </button>
                                <AutoSaveStatus :status="themeSaveStatus" :t="t" />
                            </div>
                        </div>
                        <div class="p-4 grid grid-cols-1 md:grid-cols-2 gap-4">
                            <div v-for="field in pushThemeDetail.config" :key="field.key" class="flex flex-col gap-1.5">
                                <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">{{ t(field.description, field.key) }}</label>
                                <CustomSelect
                                    v-if="field.type === 'bool' || field.type === 'boolean'"
                                    v-model="pushThemeForm[field.key]"
                                    :options="[{ label: t('common.true'), value: true }, { label: t('common.false'), value: false }]"
                                    :disabled="!canEdit"
                                />
                                <input v-else v-model="pushThemeForm[field.key]" type="text" :disabled="!canEdit" class="ui-input">
                            </div>
                        </div>
                    </div>

                    <div class="ui-card overflow-hidden">
                        <div class="ui-card-header">
                            <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">{{ t('theme.preview') }}</span>
                            <div class="flex items-center gap-1.5">
                                <button
                                    v-for="fmt in ['html', 'markdown', 'text']"
                                    :key="fmt"
                                    type="button"
                                    @click="previewFormat = fmt"
                                    class="px-2 py-0.5 rounded text-[11px] font-mono border uppercase"
                                    :class="previewFormat === fmt
                                        ? 'bg-slate-900 text-white border-slate-900 dark:bg-[#63e2b7] dark:text-[#09130d] dark:border-[#63e2b7]'
                                        : 'bg-white dark:bg-[#18181c] text-slate-600 dark:text-slate-300 border-slate-200 dark:border-white/[0.12]'"
                                >
                                    {{ fmt }}
                                </button>
                            </div>
                        </div>
                        <div v-if="previewFormat === 'html'" class="bg-slate-100 dark:bg-[#101014] p-3">
                            <iframe
                                class="w-full h-[460px] rounded border border-slate-200 dark:border-white/[0.09] bg-white"
                                sandbox=""
                                :srcdoc="previewResult.html || ''"
                            ></iframe>
                        </div>
                        <pre v-else class="p-4 text-xs font-mono text-slate-700 dark:text-slate-200 whitespace-pre-wrap overflow-x-auto max-h-[460px]">{{ previewFormat === 'markdown' ? previewResult.markdown : previewResult.text }}</pre>
                    </div>
                </template>
                <div v-else class="h-full flex items-center justify-center text-xs text-slate-400">
                    {{ t('common.no_data') }}
                </div>
            </div>
        </div>

        <!-- Delivery Logs View -->
        <div v-else-if="activeView === 'logs'" class="flex-1 overflow-y-auto p-1 sm:p-4 md:p-5">
            <div class="ui-card overflow-hidden">
                <div class="hidden md:block overflow-x-auto">
                    <table class="min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
                        <thead class="bg-slate-50 dark:bg-[#18181c]/95 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                            <tr>
                                <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.time') }}</th>
                                <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.module') }}</th>
                                <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.recipient') }}</th>
                                <th class="px-4 py-2.5 text-left font-semibold">{{ t('push.items') }}</th>
                                <th class="px-4 py-2.5 text-left font-semibold">{{ t('common.status') }}</th>
                                <th class="px-4 py-2.5 text-right font-semibold">{{ t('events.details') }}</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                            <tr v-if="logs.length === 0">
                                <td colspan="6" class="px-4 py-6 text-center text-slate-400 text-xs">
                                    {{ t('push.logs_empty') }}
                                </td>
                            </tr>
                            <tr v-for="log in logs" :key="log.id" class="hover:bg-slate-50/70 dark:hover:bg-[#28282e]/40">
                                <td class="px-4 py-2.5 font-mono text-xs text-slate-500 dark:text-slate-400 whitespace-nowrap">{{ formatDate(log.created_at) }}</td>
                                <td class="px-4 py-2.5 text-slate-800 dark:text-slate-200 font-mono text-xs">{{ log.push_module_id }}</td>
                                <td class="px-4 py-2.5 text-slate-700 dark:text-slate-300 text-xs">{{ log.recipient }}</td>
                                <td class="px-4 py-2.5 text-slate-600 dark:text-slate-400 text-xs font-mono">{{ log.item_count }}</td>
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
                                <td class="px-4 py-2.5 text-right">
                                    <button
                                        v-if="log.details"
                                        @click="openLogDetail(log)"
                                        class="text-[#18a058] dark:text-[#63e2b7] hover:underline text-xs font-medium"
                                    >
                                        {{ t('events.details') }}
                                    </button>
                                    <span v-else class="text-xs text-slate-400">-</span>
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>

                <div class="md:hidden divide-y divide-slate-200 dark:divide-white/[0.08]">
                    <div v-if="logs.length === 0" class="px-4 py-8 text-center text-slate-400 text-xs">
                        {{ t('push.logs_empty') }}
                    </div>
                    <div v-for="log in logs" :key="'ml-' + log.id" class="p-3.5 space-y-1.5 text-xs">
                        <div class="flex items-center justify-between gap-2">
                            <span class="font-mono font-medium text-slate-900 dark:text-white">{{ log.push_module_id }}</span>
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
                        <div class="flex items-center justify-between text-[11px] font-mono text-slate-400">
                            <span>{{ formatDate(log.created_at) }} · {{ log.item_count }}</span>
                            <button
                                v-if="log.details"
                                @click="openLogDetail(log)"
                                class="text-[#18a058] dark:text-[#63e2b7] font-sans font-medium"
                            >
                                {{ t('events.details') }}
                            </button>
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <!-- Channel Test Modal -->
        <transition name="modal">
            <div v-if="testModal.show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
                <div class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-md p-5 space-y-4">
                    <div class="flex items-center justify-between">
                        <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('push.test_modal_title') }}</h3>
                        <button @click="testModal.show = false" class="p-1 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded">
                            <span class="material-icons text-[18px]">close</span>
                        </button>
                    </div>
                    <p class="text-xs text-slate-500 dark:text-slate-400">{{ t('push.test_modal_hint') }}</p>
                    <input
                        v-model="testModal.recipient"
                        type="text"
                        :placeholder="t('push.test_target_placeholder')"
                        class="ui-input text-xs"
                    >
                    <div class="flex justify-end gap-2 pt-2">
                        <button @click="testModal.show = false" class="ui-btn-secondary text-xs">{{ t('common.cancel') }}</button>
                        <button @click="testModule" :disabled="testing" class="ui-btn-primary text-xs">
                            <span class="material-icons text-[15px]" :class="{ 'animate-spin': testing }">
                                {{ testing ? 'sync' : 'wifi_tethering' }}
                            </span>
                            <span>{{ testing ? t('common.testing') : t('scraper.config.test') }}</span>
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <ModuleSlotModal
            ref="slotModalRef"
            :modal="slotModal"
            kind="push"
            :module-id="selectedModule?.module_id || ''"
            :frame-heights="slotFrameHeights"
            :register-frame="registerSlotFrame"
            :t="t"
            :has-translation="hasTranslation"
            @close="closeSlotModal"
            @refresh-qr="refreshSlotQR"
            @modal-frame-ready="notifyAllSlotFrames"
        />

        <ConfirmModal
            :show="externalConfirm.show"
            :title="t('scraper.external_warning.title')"
            :message="t('scraper.external_warning.content')"
            :t="t"
            @confirm="performEnableModule"
            @cancel="externalConfirm.show = false"
        />

        <InfoModal
            :show="detailModal.show"
            :title="detailModal.title"
            :message="detailModal.message"
            :t="t"
            @close="detailModal.show = false"
        />

        <StoreModal
            :show="storeOpen"
            :kinds="['push', 'push_theme']"
            :current-user="currentUser"
            :current-locale="currentLocale"
            :t="t"
            @close="storeOpen = false"
            @changed="onStoreChanged"
        />
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import { createModuleSlotsMixin } from '../../utils/moduleSlots.js';
import CustomSelect from '../../components/CustomSelect.vue';
import ConfirmModal from '../../components/ConfirmModal.vue';
import InfoModal from '../../components/InfoModal.vue';
import StoreModal from '../../components/StoreModal.vue';
import StoreButton from '../../components/StoreButton.vue';
import AutoSaveStatus from '../../components/AutoSaveStatus.vue';
import ModuleSlotArea from '../../components/ModuleSlotArea.vue';
import ModuleSlotModal from '../../components/ModuleSlotModal.vue';

const OVERRIDABLE_SMTP_KEYS = new Set([
    'smtp_host',
    'smtp_port',
    'smtp_encryption',
    'smtp_user',
    'smtp_password',
    'smtp_from',
    'smtp_from_name'
]);

export default {
    mixins: [createModuleSlotsMixin('push')],
    components: {
        CustomSelect, ConfirmModal, InfoModal, StoreModal, StoreButton, AutoSaveStatus,
        ModuleSlotArea, ModuleSlotModal
    },
    props: ['t', 'currentUser', 'currentLocale', 'subtab'],
    emits: ['update:subtab'],
    inject: {
        showToast: { from: 'showToast' },
        reloadI18n: { from: 'reloadI18n', default: null }
    },
    data() {
        return {
            activeView: 'channels',
            modules: [],
            selectedModule: null,
            moduleDetail: null,
            formValues: {},
            arrayDrafts: {},
            loadingList: false,
            loadingDetail: false,
            loadingLogs: false,
            reloading: false,
            preparingEnv: false,
            enabling: false,
            saving: false,
            hydrating: false,
            hydratingTheme: false,
            configSaveStatus: 'idle',
            themeSaveStatus: 'idle',
            configSaveTimer: null,
            themeSaveTimer: null,
            testing: false,
            testModal: { show: false, recipient: '' },
            externalConfirm: { show: false },
            detailModal: { show: false, title: '', message: '' },
            logs: [],
            pushThemes: [],
            selectedPushTheme: null,
            pushThemeDetail: null,
            pushThemeForm: {},
            reloadingThemes: false,
            savingThemeCfg: false,
            previewFormat: 'html',
            previewResult: { html: '', markdown: '', text: '' },
            storeOpen: false,
            proxyOptions: [],
            selectedProxyId: 0,
            proxySaveStatus: 'idle',
            overrideTimeout: false,
            timeoutSecondsValue: 30,
            timeoutSaveStatus: 'idle'
        };
    },
    computed: {
        canEdit() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('push_module.edit');
        },
        canViewStore() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('store.view');
        },
        sortedConfigFields() {
            const cfg = this.moduleDetail?.config || [];
            return cfg.slice().sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0));
        },
        proxySelectOptions() {
            const opts = [{ value: 0, label: this.t('config.proxy.direct_option') }];
            (this.proxyOptions || []).forEach(p => {
                if (!p.is_enable && p.id !== this.selectedProxyId) return;
                const statusSuffix = p.is_enable ? '' : ` · ${this.t('scraper.status.disabled')}`;
                opts.push({ value: p.id, label: `${p.name} · ${p.proxy_url}${statusSuffix}` });
            });
            return opts;
        }
    },
    watch: {
        async subtab(next) {
            const targetId = String(next || '').trim();
            if (!targetId) {
                this.stopSlotPoll();
                this.selectedModule = null;
                this.moduleDetail = null;
                return;
            }
            if (this.selectedModule && this.selectedModule.module_id === targetId) {
                return;
            }
            const found = (this.modules || []).find(m => m.module_id === targetId);
            if (found) {
                this.stopSlotPoll();
                this.selectedModule = found;
                await this.fetchModuleDetail(found.module_id);
            }
        },
        formValues: {
            deep: true,
            handler() {
                if (this.hydrating || !this.canEdit || !this.selectedModule) return;
                clearTimeout(this.configSaveTimer);
                this.configSaveStatus = 'saving';
                this.configSaveTimer = setTimeout(() => this.saveConfig(), 450);
            }
        },
        pushThemeForm: {
            deep: true,
            handler() {
                if (this.hydratingTheme || !this.canEdit || !this.selectedPushTheme) return;
                clearTimeout(this.themeSaveTimer);
                this.themeSaveStatus = 'saving';
                this.themeSaveTimer = setTimeout(() => this.savePushThemeConfig(), 450);
            }
        }
    },
    mounted() {
        this.fetchModules();
        this.fetchLogs();
    },
    beforeUnmount() {
        clearTimeout(this.configSaveTimer);
        clearTimeout(this.themeSaveTimer);
    },
    methods: {
        hasTranslation(key) {
            if (!key) return false;
            const v = this.t(key, '');
            return Boolean(v && v !== key);
        },
        isFieldDisabled(field) {
            if (this.selectedModule?.module_id === 'smtp_pusher' && OVERRIDABLE_SMTP_KEYS.has(field.key)) {
                return !this.formValues.override_smtp;
            }
            return false;
        },
        async onStoreChanged() {
            await this.fetchModules();
            await this.fetchPushThemes();
        },
        async fetchModules() {
            this.loadingList = true;
            try {
                const res = await http.get('/api/dashboard/push/modules');
                this.modules = res.data || [];
                const targetSubtab = String(this.subtab || '').trim();
                if (this.selectedModule) {
                    const updated = this.modules.find(m => m.module_id === this.selectedModule.module_id);
                    if (updated) this.selectedModule = updated;
                } else if (targetSubtab) {
                    const matched = this.modules.find(m => m.module_id === targetSubtab);
                    if (matched) {
                        this.selectedModule = matched;
                        await this.fetchModuleDetail(matched.module_id);
                    } else {
                        this.$emit('update:subtab', { subtab: '', replace: true });
                    }
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loadingList = false;
            }
        },
        async reloadModules() {
            this.reloading = true;
            try {
                await http.post('/api/dashboard/push/modules/reload');
                if (typeof this.reloadI18n === 'function') {
                    await this.reloadI18n();
                }
                await this.fetchModules();
                if (this.selectedModule) {
                    await this.fetchModuleDetail(this.selectedModule.module_id);
                }
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.reloading = false;
            }
        },
        async selectModule(mod) {
            this.stopSlotPoll();
            this.selectedModule = mod;
            this.$emit('update:subtab', mod.module_id);
            await this.fetchModuleDetail(mod.module_id);
        },
        clearSelectedModule() {
            this.stopSlotPoll();
            this.selectedModule = null;
            this.moduleDetail = null;
            this.$emit('update:subtab', '');
        },
        async fetchModuleDetail(id) {
            this.loadingDetail = true;
            this.hydrating = true;
            this.configSaveStatus = 'idle';
            this.proxySaveStatus = 'idle';
            this.timeoutSaveStatus = 'idle';
            clearTimeout(this.configSaveTimer);
            try {
                const [res, proxyRes] = await Promise.all([
                    http.get(`/api/dashboard/push/modules/${encodeURIComponent(id)}`),
                    http.get('/api/dashboard/push/proxies').catch(() => ({ data: [] }))
                ]);
                this.moduleDetail = res.data;
                this.proxyOptions = Array.isArray(proxyRes?.data) ? proxyRes.data : [];
                this.selectedProxyId = Number(res.data?.proxy_id || 0);
                const ts = Number(res.data?.timeout_seconds || 0);
                this.overrideTimeout = ts > 0;
                this.timeoutSecondsValue = ts > 0 ? ts : 30;
                const vals = {};
                const drafts = {};
                (res.data?.config || []).forEach(f => {
                    if (f.type === 'array') {
                        vals[f.key] = Array.isArray(f.value) ? [...f.value] : [];
                        drafts[f.key] = '';
                    } else if (f.type === 'bool' || f.type === 'boolean') {
                        vals[f.key] = Boolean(f.value === true || f.value === 'true');
                    } else {
                        vals[f.key] = f.value ?? '';
                    }
                });
                this.formValues = vals;
                this.arrayDrafts = drafts;
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loadingDetail = false;
                this.$nextTick(() => {
                    this.hydrating = false;
                    this.notifyAllSlotFrames();
                    this.resolveMissingFieldLabels();
                });
            }
        },
        removeArrayItem(key, idx) {
            if (Array.isArray(this.formValues[key])) {
                this.formValues[key].splice(idx, 1);
            }
        },
        requestToggleEnable() {
            if (!this.selectedModule) return;
            if (this.selectedModule.is_enable) {
                this.performDisableModule();
            } else if (this.selectedModule.source === 'external') {
                this.externalConfirm.show = true;
            } else {
                this.performEnableModule();
            }
        },
        async performEnableModule() {
            this.externalConfirm.show = false;
            this.enabling = true;
            try {
                await http.post(`/api/dashboard/push/modules/${encodeURIComponent(this.selectedModule.module_id)}/enable`, null, { timeout: 0 });
                await this.fetchModules();
                await this.fetchModuleDetail(this.selectedModule.module_id);
                this.showToast(this.t('scraper.status.enabled'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.enabling = false;
            }
        },
        async performDisableModule() {
            this.enabling = true;
            try {
                await http.post(`/api/dashboard/push/modules/${encodeURIComponent(this.selectedModule.module_id)}/disable`);
                await this.fetchModules();
                await this.fetchModuleDetail(this.selectedModule.module_id);
                this.showToast(this.t('scraper.status.disabled'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.enabling = false;
            }
        },
        async prepareEnv() {
            if (!this.selectedModule) return;
            this.preparingEnv = true;
            try {
                await http.post(`/api/dashboard/push/modules/${encodeURIComponent(this.selectedModule.module_id)}/prepare-env`, null, { timeout: 0 });
                await this.fetchModules();
                this.showToast(this.t('scraper.env.ready'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.preparingEnv = false;
            }
        },
        async saveModuleProxy(val) {
            if (!this.selectedModule || !this.canEdit || this.hydrating) return;
            const num = Number(val || 0);
            this.selectedProxyId = num;
            this.proxySaveStatus = 'saving';
            try {
                await http.put(`/api/dashboard/push/modules/${encodeURIComponent(this.selectedModule.module_id)}/proxy`, {
                    proxy_id: num > 0 ? num : null
                });
                this.proxySaveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.proxySaveStatus = 'error';
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        onToggleTimeoutOverride() {
            if (this.overrideTimeout && (!this.timeoutSecondsValue || this.timeoutSecondsValue < 5)) {
                this.timeoutSecondsValue = 60;
            }
            this.saveModuleTimeout();
        },
        async saveModuleTimeout() {
            if (!this.selectedModule || !this.canEdit || this.hydrating) return;
            const sec = this.overrideTimeout ? Math.max(5, Math.min(86400, parseInt(this.timeoutSecondsValue, 10) || 30)) : null;
            if (this.overrideTimeout) {
                this.timeoutSecondsValue = sec;
            }
            this.timeoutSaveStatus = 'saving';
            try {
                await http.put(`/api/dashboard/push/modules/${encodeURIComponent(this.selectedModule.module_id)}/timeout`, {
                    timeout_seconds: sec
                });
                this.timeoutSaveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.timeoutSaveStatus = 'error';
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        buildConfigPayload() {
            const payload = {};
            (this.moduleDetail?.config || []).forEach(f => {
                const val = this.formValues[f.key];
                if (f.secret && val === '********') return;
                payload[f.key] = f.type === 'int' ? String(val ?? '0') : val;
            });
            return payload;
        },
        async saveConfig() {
            if (!this.selectedModule) return;
            this.saving = true;
            this.configSaveStatus = 'saving';
            try {
                await http.post(
                    `/api/dashboard/push/modules/${encodeURIComponent(this.selectedModule.module_id)}/config`,
                    this.buildConfigPayload()
                );
                this.configSaveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.configSaveStatus = 'error';
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.saving = false;
            }
        },
        openTestModal() {
            this.testModal = {
                show: true,
                recipient: this.currentUser?.email || ''
            };
        },
        async testModule() {
            if (!this.selectedModule) return;
            this.testing = true;
            try {
                const payload = this.buildConfigPayload();
                if (this.testModal.recipient && this.testModal.recipient.trim()) {
                    payload.test_recipient = this.testModal.recipient.trim();
                }
                const res = await http.post(
                    `/api/dashboard/push/modules/${encodeURIComponent(this.selectedModule.module_id)}/test`,
                    payload,
                    { timeout: 0 }
                );
                this.testModal.show = false;
                const result = res.data || {};
                const baseMsg = this.t(result.message_key, result.success ? this.t('module.test.passed') : this.t('module.test.failed'));
                const msg = result.detail ? `${baseMsg}: ${result.detail}` : baseMsg;
                this.showToast(msg, result.success ? 'success' : 'error');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.testing = false;
            }
        },
        async fetchLogs() {
            this.loadingLogs = true;
            try {
                const res = await http.get('/api/dashboard/push/logs', { params: { limit: 30 } });
                this.logs = res.data || [];
            } catch {
                // ignore transient fetch failure
            } finally {
                this.loadingLogs = false;
            }
        },
        async switchToThemes() {
            this.activeView = 'themes';
            await this.fetchPushThemes();
        },
        async fetchPushThemes() {
            try {
                const res = await http.get('/api/dashboard/push/themes');
                this.pushThemes = res.data || [];
                if (this.pushThemes.length > 0) {
                    const current = this.selectedPushTheme
                        ? this.pushThemes.find(th => th.theme_id === this.selectedPushTheme.theme_id)
                        : null;
                    await this.selectPushTheme(current || this.pushThemes[0]);
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async reloadPushThemes() {
            this.reloadingThemes = true;
            try {
                await http.post('/api/dashboard/push/themes/reload');
                if (typeof this.reloadI18n === 'function') {
                    await this.reloadI18n();
                }
                await this.fetchPushThemes();
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.reloadingThemes = false;
            }
        },
        async selectPushTheme(th) {
            this.selectedPushTheme = th;
            this.hydratingTheme = true;
            this.themeSaveStatus = 'idle';
            clearTimeout(this.themeSaveTimer);
            try {
                const res = await http.get(`/api/dashboard/push/themes/${encodeURIComponent(th.theme_id)}`);
                this.pushThemeDetail = res.data;
                const form = {};
                (res.data?.config || []).forEach(f => {
                    form[f.key] = (f.type === 'bool' || f.type === 'boolean')
                        ? Boolean(f.value === true || f.value === 'true')
                        : (f.value ?? '');
                });
                this.pushThemeForm = form;
                await this.previewActivePushTheme();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.$nextTick(() => { this.hydratingTheme = false; });
            }
        },
        async previewActivePushTheme() {
            if (!this.selectedPushTheme) return;
            try {
                const res = await http.post(
                    `/api/dashboard/push/themes/${encodeURIComponent(this.selectedPushTheme.theme_id)}/preview`,
                    this.pushThemeForm
                );
                this.previewResult = res.data || {};
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async savePushThemeConfig() {
            if (!this.selectedPushTheme) return;
            this.savingThemeCfg = true;
            this.themeSaveStatus = 'saving';
            try {
                await http.put(
                    `/api/dashboard/push/themes/${encodeURIComponent(this.selectedPushTheme.theme_id)}/config`,
                    this.pushThemeForm
                );
                this.themeSaveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
                await this.previewActivePushTheme();
            } catch (err) {
                this.themeSaveStatus = 'error';
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingThemeCfg = false;
            }
        },
        async togglePushThemeEnabled(th) {
            const action = th.enabled ? 'disable' : 'enable';
            try {
                await http.post(`/api/dashboard/push/themes/${encodeURIComponent(th.theme_id)}/${action}`);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchPushThemes();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async setDefaultPushTheme(themeId) {
            try {
                await http.post(`/api/dashboard/push/themes/${encodeURIComponent(themeId)}/default`);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchPushThemes();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        openLogDetail(log) {
            this.detailModal = {
                show: true,
                title: this.t('events.details'),
                message: log.details
            };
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
