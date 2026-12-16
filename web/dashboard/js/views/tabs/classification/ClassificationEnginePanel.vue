<template>
    <div class="space-y-6">
        <!-- Step 1: Engine Mode Selector Cards -->
        <n-card :bordered="true">
            <template #header>
                <div class="flex items-center gap-2">
                    <span class="material-icons-outlined text-zinc-500 dark:text-zinc-400 text-[18px]">hub</span>
                    <span class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                        {{ t('classification.engine_mode_title') }}
                    </span>
                    <n-tooltip trigger="hover" placement="right">
                        <template #trigger>
                            <span class="material-icons-outlined text-zinc-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] text-[16px] cursor-help transition-colors">info</span>
                        </template>
                        <div class="max-w-xs text-xs">{{ t('config.classification.provider.hint') }}</div>
                    </n-tooltip>
                </div>
            </template>
            <template #header-extra>
                <AutoSaveStatus
                    v-if="canEditSystem && engineConfigs.length > 0"
                    :status="engineSaveStatus"
                    :t="t"
                />
            </template>

            <div class="space-y-6">
                <div class="grid grid-cols-1 md:grid-cols-3 gap-3.5">
                    <button
                        v-for="mode in engineModes"
                        :key="mode.value"
                        type="button"
                        :disabled="!canEditSystem || engineConfigs.length === 0"
                        @click="selectEngineMode(mode.value)"
                        class="text-left p-4 rounded-xl border transition-all flex items-center justify-between gap-3"
                        :class="[
                            selectedProvider === mode.value
                                ? 'bg-[#18a058]/10 border-[#18a058] dark:bg-[#63e2b7]/[0.12] dark:border-[#63e2b7]'
                                : 'bg-zinc-50/70 dark:bg-[#222227] border-zinc-200 dark:border-white/[0.08] hover:border-zinc-300 dark:hover:border-white/[0.18]',
                            (!canEditSystem || engineConfigs.length === 0) ? 'opacity-65 cursor-not-allowed' : 'cursor-pointer'
                        ]"
                    >
                        <div class="flex items-center gap-3 min-w-0">
                            <div
                                class="w-9 h-9 rounded-lg flex items-center justify-center flex-shrink-0"
                                :class="selectedProvider === mode.value
                                    ? 'bg-[#18a058] text-white dark:bg-[#63e2b7] dark:text-[#101014]'
                                    : 'bg-zinc-200/70 dark:bg-[#28282e] text-zinc-600 dark:text-zinc-300'"
                            >
                                <span class="material-icons-outlined text-[19px]">{{ mode.icon }}</span>
                            </div>
                            <div class="min-w-0 flex items-center gap-1.5">
                                <span class="text-sm font-medium text-zinc-900 dark:text-zinc-100 truncate">
                                    {{ t(mode.labelKey) }}
                                </span>
                                <n-tooltip trigger="hover" placement="top">
                                    <template #trigger>
                                        <span @click.stop class="material-icons-outlined text-zinc-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] text-[15px] cursor-help flex-shrink-0">info</span>
                                    </template>
                                    <div class="max-w-xs text-xs">{{ t(mode.hintKey) }}</div>
                                </n-tooltip>
                            </div>
                        </div>
                        <span
                            class="material-icons-outlined text-[19px] flex-shrink-0"
                            :class="selectedProvider === mode.value ? 'text-[#18a058] dark:text-[#63e2b7]' : 'text-zinc-300 dark:text-zinc-600'"
                        >
                            {{ selectedProvider === mode.value ? 'check_circle' : 'radio_button_unchecked' }}
                        </span>
                    </button>
                </div>

                <!-- Step 2: Engine Parameters -->
                <div v-if="selectedProvider !== 'none' && parameterConfigs.length > 0" class="pt-5 border-t border-zinc-200 dark:border-white/[0.08] space-y-4">
                    <div
                        v-for="conf in parameterConfigs"
                        :key="conf.key"
                        class="grid grid-cols-1 sm:grid-cols-[190px_minmax(0,520px)] sm:items-center gap-2 sm:gap-6"
                    >
                        <label class="text-sm text-zinc-600 dark:text-zinc-300 font-normal">
                            {{ t(conf.description, conf.key) }}
                        </label>

                        <div class="flex items-center gap-2.5">
                            <div class="flex-1 min-w-0">
                                <n-select
                                    v-if="conf.type === 'select'"
                                    :value="engineForm[conf.key]"
                                    @update:value="val => engineForm[conf.key] = val"
                                    :disabled="!canEditSystem"
                                    :options="formatOptions(conf.options)"
                                    :consistent-menu-width="false"
                                />
                                <n-switch
                                    v-else-if="conf.type === 'boolean'"
                                    :value="engineForm[conf.key] === 'true'"
                                    @update:value="val => engineForm[conf.key] = val ? 'true' : 'false'"
                                    :disabled="!canEditSystem"
                                />
                                <n-select
                                    v-else-if="conf.key === 'classification_onnx_model'"
                                    :value="engineForm.classification_onnx_model"
                                    @update:value="val => engineForm.classification_onnx_model = val"
                                    :disabled="!canEditSystem"
                                    :options="onnxModelSelectOptions"
                                    :consistent-menu-width="false"
                                />
                                <n-input
                                    v-else-if="conf.key === 'classification_llm_model'"
                                    :value="engineForm.classification_llm_model"
                                    @update:value="val => engineForm.classification_llm_model = val"
                                    :disabled="!canEditSystem"
                                    :placeholder="t('classification.llm_model_placeholder')"
                                    class="font-mono"
                                />
                                <n-input-number
                                    v-else-if="conf.type === 'int'"
                                    :value="Number(engineForm[conf.key] || 0)"
                                    @update:value="val => engineForm[conf.key] = String(val ?? 0)"
                                    :min="conf.key === 'classification_confidence' ? 1 : 0"
                                    :max="conf.key === 'classification_confidence' ? 100 : undefined"
                                    :disabled="!canEditSystem"
                                    class="w-44"
                                />
                                <n-input
                                    v-else-if="conf.key === 'classification_llm_prompt'"
                                    type="textarea"
                                    :rows="2"
                                    :value="engineForm[conf.key]"
                                    @update:value="val => engineForm[conf.key] = val"
                                    :disabled="!canEditSystem"
                                />
                                <n-input
                                    v-else-if="conf.is_secret"
                                    type="password"
                                    show-password-on="click"
                                    :value="engineForm[conf.key]"
                                    @update:value="val => engineForm[conf.key] = val"
                                    :disabled="!canEditSystem"
                                />
                                <n-input
                                    v-else
                                    :value="engineForm[conf.key]"
                                    @update:value="val => engineForm[conf.key] = val"
                                    :disabled="!canEditSystem"
                                    :class="conf.key.includes('url') ? 'font-mono' : ''"
                                />
                            </div>

                            <n-tooltip v-if="conf.hint" trigger="hover" placement="right">
                                <template #trigger>
                                    <span class="material-icons-outlined text-zinc-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] text-[17px] cursor-help flex-shrink-0 transition-colors">
                                        info
                                    </span>
                                </template>
                                <div class="max-w-xs text-xs">{{ t(conf.hint) }}</div>
                            </n-tooltip>
                        </div>
                    </div>
                </div>
            </div>
        </n-card>

        <!-- Step 3A: ONNX Runtime & Local Models Card -->
        <div v-if="selectedProvider === 'onnx'" class="ui-card overflow-hidden">
            <div class="ui-card-header flex-wrap gap-3">
                <div class="flex items-center gap-2.5">
                    <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">inventory_2</span>
                    <span class="font-semibold text-slate-700 dark:text-slate-200 text-xs uppercase tracking-wider">
                        {{ t('classification.onnx_models_title') }}
                    </span>
                    <span
                        class="text-[11px] px-2 py-0.5 rounded border font-medium"
                        :class="overview.onnx_env?.ready
                            ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                            : 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-300 dark:border-amber-900'"
                    >
                        {{ overview.onnx_env?.ready ? t('classification.onnx_env_ready') : t('classification.onnx_env_pending') }}
                    </span>
                    <div class="relative group flex items-center">
                        <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">info_outline</span>
                        <div class="absolute left-0 top-full mt-2 w-80 p-3 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 space-y-1.5 font-normal">
                            <div>{{ t('classification.onnx_env_hint') }}</div>
                            <div class="font-mono text-[11px] text-slate-300 break-all">Runtime: {{ overview.onnx_env?.runtime_dir || '-' }}</div>
                            <div class="font-mono text-[11px] text-slate-300 break-all">Models: {{ overview.onnx_env?.models_dir || '-' }}</div>
                        </div>
                    </div>
                </div>

                <div v-if="canEdit" class="flex flex-wrap items-center gap-2">
                    <button
                        @click="$emit('prepare-onnx-env')"
                        :disabled="startingOnnxEnv || activeOnnxEnvRunning"
                        class="ui-btn-secondary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': startingOnnxEnv || activeOnnxEnvRunning }">
                            {{ (startingOnnxEnv || activeOnnxEnvRunning) ? 'sync' : 'build' }}
                        </span>
                        <span>{{ (startingOnnxEnv || activeOnnxEnvRunning) ? t('classification.onnx_preparing') : t('classification.onnx_prepare_env') }}</span>
                    </button>
                    <button
                        @click="$emit('open-onnx-download')"
                        class="ui-btn-primary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]">download</span>
                        <span>{{ t('classification.onnx_download_btn') }}</span>
                    </button>
                </div>
            </div>

            <!-- Active Background Jobs -->
            <div v-if="onnxActiveJobs.length > 0" class="p-4 border-b border-slate-200 dark:border-white/[0.09] space-y-2.5 bg-slate-50/40 dark:bg-[#18181c]/60">
                <div
                    v-for="job in onnxActiveJobs"
                    :key="job.id"
                    class="p-3 rounded-md border border-slate-200 dark:border-white/[0.09] bg-white dark:bg-[#18181c] space-y-2"
                >
                    <div class="flex flex-wrap items-center justify-between gap-2">
                        <div class="flex items-center gap-2 min-w-0">
                            <span class="text-[11px] px-1.5 py-0.5 rounded border font-medium" :class="jobStageBadgeClass(job)">
                                {{ t('classification.job_stage.' + (job.stage || 'resolving'), job.stage || 'resolving') }}
                            </span>
                            <span class="font-mono text-xs font-semibold text-slate-900 dark:text-white truncate">{{ job.target || job.kind }}</span>
                            <span v-if="job.message" class="text-[11px] font-mono text-slate-500 dark:text-slate-400 truncate max-w-xs">
                                {{ job.message }}
                            </span>
                        </div>
                        <div class="flex items-center gap-2">
                            <span class="text-xs font-mono text-slate-600 dark:text-slate-300">
                                {{ formatJobProgressSummary(job, t) }}
                            </span>
                            <button
                                v-if="canEdit && job.status === 'running'"
                                type="button"
                                @click="$emit('cancel-job', job.id)"
                                class="ui-btn-secondary text-[11px] py-0.5 px-2 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/60"
                            >
                                {{ t('classification.job_cancel') }}
                            </button>
                            <button
                                v-else-if="canEdit"
                                type="button"
                                @click="$emit('dismiss-job', job.id)"
                                :title="t('classification.job_dismiss')"
                                class="p-0.5 text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 rounded"
                            >
                                <span class="material-icons text-[15px]">close</span>
                            </button>
                        </div>
                    </div>
                    <div class="h-1.5 w-full rounded-full bg-slate-200 dark:bg-[#28282e] overflow-hidden">
                        <div
                            v-if="isJobIndeterminate(job)"
                            class="h-full bg-emerald-500 dark:bg-[#63e2b7] dark:bg-emerald-500 rounded-full ui-progress-indeterminate"
                        ></div>
                        <div
                            v-else
                            class="h-full rounded-full transition-all duration-200"
                            :class="jobBarColorClass(job)"
                            :style="{ width: jobBarWidth(job) }"
                        ></div>
                    </div>
                    <div v-if="job.error" class="text-xs font-mono text-rose-600 dark:text-rose-400 whitespace-pre-wrap break-all max-h-24 overflow-y-auto">
                        {{ job.error }}
                    </div>
                </div>
            </div>

            <div class="overflow-x-auto">
                <table class="min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
                    <thead class="bg-slate-50 dark:bg-[#18181c]/95 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                        <tr>
                            <th class="px-4 py-2.5 text-left font-semibold">{{ t('classification.col_model') }}</th>
                            <th class="px-4 py-2.5 text-left font-semibold w-28">{{ t('classification.col_size') }}</th>
                            <th class="px-4 py-2.5 text-left font-semibold w-28">{{ t('common.status') }}</th>
                            <th class="px-4 py-2.5 text-right font-semibold w-52">{{ t('common.actions') }}</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                        <tr v-if="!overview.onnx_local_models || overview.onnx_local_models.length === 0">
                            <td colspan="4" class="px-4 py-8 text-center text-xs text-slate-400">
                                {{ t('classification.onnx_empty') }}
                            </td>
                        </tr>
                        <tr v-for="m in (overview.onnx_local_models || [])" :key="m.value" class="hover:bg-slate-50/70 dark:hover:bg-[#28282e]/40">
                            <td class="px-4 py-3">
                                <div class="font-medium text-slate-900 dark:text-white flex items-center gap-2 flex-wrap">
                                    <span>{{ m.label }}</span>
                                    <span
                                        v-if="activeOnnxModel === m.value"
                                        class="text-[10px] px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200 dark:bg-[#63e2b7]/[0.15] dark:text-emerald-300 dark:border-[#63e2b7]/30 font-semibold"
                                    >
                                        {{ t('classification.onnx_active') }}
                                    </span>
                                </div>
                                <div class="text-[11px] font-mono text-slate-400 mt-0.5">{{ m.hf_repo || m.value }}</div>
                            </td>
                            <td class="px-4 py-3 text-xs font-mono text-slate-600 dark:text-slate-300">
                                {{ formatBytes(m.size_bytes, m.size_about) }}
                            </td>
                            <td class="px-4 py-3">
                                <span
                                    class="text-[11px] px-2 py-0.5 rounded border font-medium"
                                    :class="m.ready
                                        ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                        : 'bg-amber-50 text-amber-700 border-amber-200 dark:bg-amber-950/40 dark:text-amber-300 dark:border-amber-900'"
                                >
                                    {{ m.ready ? t('classification.onnx_env_ready') : t('classification.onnx_env_pending') }}
                                </span>
                            </td>
                            <td class="px-4 py-3 text-right">
                                <div class="inline-flex items-center gap-2">
                                    <button
                                        v-if="canEditSystem && m.ready && activeOnnxModel !== m.value"
                                        @click="$emit('set-default-onnx', m.value)"
                                        class="ui-btn-secondary text-xs py-1 px-2.5 text-[#18a058] dark:text-[#63e2b7] border-emerald-200 dark:border-[#63e2b7]/25"
                                    >
                                        {{ t('classification.onnx_use_model') }}
                                    </button>
                                    <button
                                        v-if="canEdit"
                                        @click="$emit('delete-onnx', m.value)"
                                        class="ui-btn-secondary text-xs py-1 px-2.5 text-rose-600 dark:text-rose-400 border-rose-200 dark:border-rose-900/60"
                                    >
                                        {{ t('common.delete') }}
                                    </button>
                                </div>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>

        <!-- Step 2B: Active LLM Model Fallback Chain -->
        <n-card v-if="selectedProvider === 'llm'" :bordered="true">
            <template #header>
                <div class="flex items-center gap-2">
                    <span class="material-icons-outlined text-[#18a058] dark:text-[#63e2b7] text-[18px]">layers</span>
                    <span class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                        {{ t('classification.llm_chain.title') }}
                    </span>
                    <n-tooltip trigger="hover" placement="right">
                        <template #trigger>
                            <span class="material-icons-outlined text-zinc-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] text-[16px] cursor-help">info</span>
                        </template>
                        <div class="max-w-xs text-xs">{{ t('classification.llm_chain.hint') }}</div>
                    </n-tooltip>
                </div>
            </template>
            <template #header-extra>
                <n-button
                    v-if="canEditSystem"
                    type="primary"
                    size="small"
                    @click="$emit('add-llm-profile')"
                >
                    <template #icon>
                        <span class="material-icons-outlined text-[16px]">add</span>
                    </template>
                    {{ t('classification.llm_chain.add_btn') }}
                </n-button>
            </template>

            <div v-if="!llmProfiles || llmProfiles.length === 0" class="py-8 text-center text-xs text-zinc-400">
                {{ t('classification.llm_chain.empty') }}
            </div>
            <div v-else class="space-y-2.5">
                <div
                    v-for="(p, idx) in llmProfiles"
                    :key="p.id"
                    class="p-3.5 rounded-xl border transition-colors flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                    :class="p.enabled
                        ? 'bg-zinc-50/70 dark:bg-[#222227] border-zinc-200 dark:border-white/[0.08]'
                        : 'bg-zinc-50/30 dark:bg-[#18181c] border-zinc-200/60 dark:border-white/[0.05] opacity-65'"
                >
                    <div class="min-w-0 space-y-1">
                        <div class="flex items-center gap-2 flex-wrap">
                            <span
                                class="text-[11px] px-2 py-0.5 rounded font-semibold"
                                :class="idx === 0 && p.enabled
                                    ? 'bg-[#18a058]/15 text-[#18a058] dark:bg-[#63e2b7]/15 dark:text-[#63e2b7]'
                                    : 'bg-zinc-200/80 text-zinc-600 dark:bg-[#2c2c34] dark:text-zinc-300'"
                            >
                                #{{ idx + 1 }} {{ idx === 0 ? t('classification.llm_chain.primary') : t('classification.llm_chain.fallback') }}
                            </span>
                            <span class="text-[11px] px-2 py-0.5 rounded bg-zinc-200/70 dark:bg-[#2c2c34] text-zinc-700 dark:text-zinc-300 font-mono uppercase">
                                {{ p.protocol }}
                            </span>
                            <span class="text-sm font-semibold text-zinc-900 dark:text-zinc-100 truncate">
                                {{ p.display_name || p.model_name }}
                            </span>
                            <span class="text-xs font-mono text-zinc-500 dark:text-zinc-400 truncate">
                                {{ p.model_name }}
                            </span>
                        </div>
                        <div class="flex items-center gap-3 flex-wrap text-[11px] text-zinc-500 dark:text-zinc-400">
                            <span class="font-mono truncate max-w-[300px]">{{ p.base_url }}</span>
                            <span>{{ t('classification.llm_wizard.confidence') }}: {{ p.confidence }}%</span>
                            <span>{{ t('classification.llm_wizard.max_retries') }}: {{ p.max_retries }}</span>
                            <span v-if="p.translate_enabled" class="text-[#18a058] dark:text-[#63e2b7]">
                                {{ t('classification.llm_wizard.translate_enabled') }}: {{ t(`config.classification.translate_target.${p.translate_target}`, p.translate_target) }}
                            </span>
                            <span
                                v-if="p.batch_enabled"
                                class="px-1.5 py-0.5 rounded bg-indigo-50 text-indigo-700 dark:bg-indigo-950/40 dark:text-indigo-300 border border-indigo-200/80 dark:border-indigo-900 font-medium"
                            >
                                {{ t('classification.llm_chain.batch_badge', { size: p.batch_size || 5 }) }}
                            </span>
                        </div>
                    </div>

                    <div v-if="canEditSystem" class="flex items-center gap-1.5 flex-shrink-0">
                        <n-button
                            size="tiny"
                            quaternary
                            :disabled="idx === 0"
                            @click="$emit('move-llm-profile', { index: idx, delta: -1 })"
                        >
                            <span class="material-icons-outlined text-[16px]">arrow_upward</span>
                        </n-button>
                        <n-button
                            size="tiny"
                            quaternary
                            :disabled="idx === llmProfiles.length - 1"
                            @click="$emit('move-llm-profile', { index: idx, delta: 1 })"
                        >
                            <span class="material-icons-outlined text-[16px]">arrow_downward</span>
                        </n-button>
                        <n-switch
                            :value="p.enabled"
                            size="small"
                            @update:value="val => $emit('toggle-llm-profile', { profile: p, enabled: val })"
                        />
                        <n-button size="tiny" secondary @click="$emit('edit-llm-profile', p)">
                            {{ t('common.edit') }}
                        </n-button>
                        <n-button size="tiny" secondary type="error" @click="$emit('delete-llm-profile', p)">
                            {{ t('common.delete') }}
                        </n-button>
                    </div>
                </div>
            </div>
        </n-card>
    </div>
</template>

<script>
import CustomSelect from '../../../components/CustomSelect.vue';
import AutoSaveStatus from '../../../components/AutoSaveStatus.vue';
import {
    formatBytes,
    isJobIndeterminate,
    jobBarWidth,
    jobBarColorClass,
    jobStageBadgeClass,
    formatJobProgressSummary
} from './jobUtils.js';

export default {
    components: { CustomSelect, AutoSaveStatus },
    props: {
        overview: { type: Object, default: () => ({}) },
        engineConfigs: { type: Array, default: () => [] },
        engineForm: { type: Object, default: () => ({}) },
        savingEngine: Boolean,
        engineSaveStatus: { type: String, default: 'idle' },
        startingOnnxEnv: Boolean,
        canEdit: Boolean,
        canEditSystem: Boolean,
        onnxEnvJobs: { type: Array, default: () => [] },
        onnxDownloadJobs: { type: Array, default: () => [] },
        ollamaPullJobs: { type: Array, default: () => [] },
        ollamaModels: { type: Array, default: () => [] },
        llmProfiles: { type: Array, default: () => [] },
        detectingOllama: Boolean,
        t: { type: Function, required: true }
    },
    emits: [
        'save-settings',
        'prepare-onnx-env',
        'open-onnx-download',
        'set-default-onnx',
        'delete-onnx',
        'detect-ollama',
        'open-ollama-pull',
        'cancel-job',
        'dismiss-job',
        'add-llm-profile',
        'edit-llm-profile',
        'delete-llm-profile',
        'toggle-llm-profile',
        'move-llm-profile'
    ],
    computed: {
        engineModes() {
            return [
                {
                    value: 'none',
                    icon: 'block',
                    labelKey: 'config.classification.provider.none',
                    hintKey: 'classification.mode_hint.none'
                },
                {
                    value: 'onnx',
                    icon: 'memory',
                    labelKey: 'config.classification.provider.onnx',
                    hintKey: 'classification.mode_hint.onnx'
                },
                {
                    value: 'llm',
                    icon: 'smart_toy',
                    labelKey: 'config.classification.provider.llm',
                    hintKey: 'classification.mode_hint.llm'
                }
            ];
        },
        selectedProvider() {
            if (this.engineConfigs.length > 0 && this.engineForm.classification_provider) {
                return String(this.engineForm.classification_provider);
            }
            return String(this.overview.system_provider || 'none');
        },
        parameterConfigs() {
            const provider = this.selectedProvider;
            return (this.engineConfigs || []).filter(conf => {
                if (conf.key === 'classification_provider' || provider !== 'onnx') return false;
                if (
                    conf.key === 'classification_confidence' ||
                    conf.key === 'classification_max_input_chars' ||
                    conf.key === 'classification_truncate_strategy' ||
                    conf.key === 'classification_onnx_model'
                ) {
                    return true;
                }
                return false;
            });
        },
        onnxModelSelectOptions() {
            const opts = [{ value: '', label: this.t('classification.select_onnx_placeholder') }];
            const seen = new Set();
            (this.overview.onnx_local_models || []).forEach(m => {
                if (!m?.value || seen.has(m.value)) return;
                seen.add(m.value);
                const label = m.ready ? m.label : `${m.label} · ${this.t('classification.onnx_env_pending')}`;
                opts.push({ value: m.value, label });
            });
            const cur = String(this.engineForm.classification_onnx_model || '').trim();
            if (cur && !seen.has(cur)) {
                opts.push({ value: cur, label: cur });
            }
            return opts;
        },
        activeOnnxModel() {
            return String(this.engineForm.classification_onnx_model || '').trim();
        },
        activeOnnxEnvRunning() {
            return (this.onnxEnvJobs || []).some(j => j.status === 'running');
        },
        onnxActiveJobs() {
            return [...(this.onnxEnvJobs || []), ...(this.onnxDownloadJobs || [])];
        }
    },
    methods: {
        formatBytes,
        isJobIndeterminate,
        jobBarWidth,
        jobBarColorClass,
        jobStageBadgeClass,
        formatJobProgressSummary,
        selectEngineMode(mode) {
            if (!this.canEditSystem || this.engineConfigs.length === 0) return;
            this.engineForm.classification_provider = mode;
        },
        selectOllamaModel(name) {
            if (this.canEditSystem && this.engineConfigs.length > 0) {
                this.engineForm.classification_llm_model = name;
            }
        },
        formatOptions(options) {
            return (options || []).map(opt => {
                if (typeof opt === 'object' && opt !== null) {
                    return {
                        value: opt.value,
                        label: opt.label_key ? this.t(opt.label_key, opt.label || opt.value) : (opt.label || opt.value)
                    };
                }
                return { value: opt, label: String(opt) };
            });
        }
    }
};
</script>
