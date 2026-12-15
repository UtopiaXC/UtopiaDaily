<template>
    <div class="space-y-5">
        <!-- Step 1: Engine Mode Selector Cards -->
        <div class="ui-card">
            <div class="ui-card-header">
                <div class="flex items-center gap-2">
                    <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">hub</span>
                    <span class="font-semibold text-slate-700 dark:text-slate-200 text-xs uppercase tracking-wider">
                        {{ t('classification.engine_mode_title') }}
                    </span>
                    <div class="relative group flex items-center">
                        <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-blue-500">help_outline</span>
                        <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-64 p-2.5 bg-slate-900 text-white text-xs rounded-md border border-slate-700 opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 font-normal normal-case tracking-normal">
                            {{ t('config.classification.provider.hint') }}
                        </div>
                    </div>
                </div>
                <button
                    v-if="canEditSystem && engineConfigs.length > 0"
                    @click="$emit('save-settings')"
                    :disabled="savingEngine"
                    class="ui-btn-primary text-xs py-1.5 px-3"
                >
                    <span class="material-icons text-[15px]" :class="{ 'animate-spin': savingEngine }">
                        {{ savingEngine ? 'sync' : 'save' }}
                    </span>
                    <span>{{ savingEngine ? t('common.saving') : t('classification.save_settings') }}</span>
                </button>
            </div>

            <div class="p-4 space-y-4">
                <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
                    <button
                        v-for="mode in engineModes"
                        :key="mode.value"
                        type="button"
                        :disabled="!canEditSystem || engineConfigs.length === 0"
                        @click="selectEngineMode(mode.value)"
                        class="text-left p-3.5 rounded-lg border transition-all flex items-center justify-between gap-3"
                        :class="[
                            selectedProvider === mode.value
                                ? 'bg-blue-50/70 border-blue-500 ring-1 ring-blue-500/30 dark:bg-blue-950/30 dark:border-blue-500'
                                : 'bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 hover:border-slate-300 dark:hover:border-slate-700',
                            (!canEditSystem || engineConfigs.length === 0) ? 'opacity-70 cursor-not-allowed' : 'cursor-pointer'
                        ]"
                    >
                        <div class="flex items-center gap-3 min-w-0">
                            <div
                                class="w-9 h-9 rounded-md flex items-center justify-center flex-shrink-0 border"
                                :class="selectedProvider === mode.value
                                    ? 'bg-blue-600 text-white border-blue-600'
                                    : 'bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700'"
                            >
                                <span class="material-icons text-[18px]">{{ mode.icon }}</span>
                            </div>
                            <div class="min-w-0">
                                <div class="flex items-center gap-1.5">
                                    <span class="text-sm font-semibold text-slate-900 dark:text-white truncate">
                                        {{ t(mode.labelKey) }}
                                    </span>
                                    <div class="relative group flex items-center" @click.stop>
                                        <span class="material-icons text-slate-400 text-[14px] cursor-help hover:text-blue-500">help_outline</span>
                                        <div class="absolute left-0 top-full mt-1.5 w-56 p-2 bg-slate-900 text-white text-xs rounded-md border border-slate-700 opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 font-normal">
                                            {{ t(mode.hintKey) }}
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                        <span
                            class="material-icons text-[18px] flex-shrink-0"
                            :class="selectedProvider === mode.value ? 'text-blue-600 dark:text-blue-400' : 'text-slate-300 dark:text-slate-700'"
                        >
                            {{ selectedProvider === mode.value ? 'check_circle' : 'radio_button_unchecked' }}
                        </span>
                    </button>
                </div>

                <!-- Step 2: Engine Parameters (hidden when provider is none) -->
                <div v-if="selectedProvider !== 'none' && parameterConfigs.length > 0" class="pt-4 border-t border-slate-200 dark:border-slate-800 grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div
                        v-for="conf in parameterConfigs"
                        :key="conf.key"
                        :class="conf.key === 'classification_llm_prompt' ? 'md:col-span-2 flex flex-col gap-1.5' : 'flex flex-col gap-1.5'"
                    >
                        <div class="flex items-center gap-1.5">
                            <label class="text-xs font-semibold text-slate-700 dark:text-slate-300">
                                {{ t(conf.description, conf.key) }}
                            </label>
                            <div v-if="conf.hint" class="relative group flex items-center">
                                <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-blue-500">help_outline</span>
                                <div class="absolute left-full ml-2 top-1/2 -translate-y-1/2 w-64 p-2.5 bg-slate-900 text-white text-xs rounded-md border border-slate-700 opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20">
                                    {{ t(conf.hint) }}
                                </div>
                            </div>
                        </div>

                        <CustomSelect
                            v-if="conf.type === 'select'"
                            v-model="engineForm[conf.key]"
                            :disabled="!canEditSystem"
                            :options="formatOptions(conf.options)"
                        />
                        <CustomSelect
                            v-else-if="conf.type === 'boolean'"
                            v-model="engineForm[conf.key]"
                            :disabled="!canEditSystem"
                            :options="[
                                { label: t('common.true'), value: 'true' },
                                { label: t('common.false'), value: 'false' }
                            ]"
                        />
                        <CustomSelect
                            v-else-if="conf.key === 'classification_onnx_model'"
                            v-model="engineForm.classification_onnx_model"
                            :disabled="!canEditSystem"
                            :options="onnxModelSelectOptions"
                        />
                        <input
                            v-else-if="conf.key === 'classification_llm_model'"
                            v-model="engineForm.classification_llm_model"
                            type="text"
                            :disabled="!canEditSystem"
                            :placeholder="t('classification.llm_model_placeholder')"
                            class="ui-input font-mono text-xs"
                        >
                        <input
                            v-else-if="conf.type === 'int'"
                            v-model="engineForm[conf.key]"
                            type="number"
                            :min="conf.key === 'classification_confidence' ? 1 : 0"
                            :max="conf.key === 'classification_confidence' ? 100 : null"
                            :disabled="!canEditSystem"
                            class="ui-input"
                        >
                        <textarea
                            v-else-if="conf.key === 'classification_llm_prompt'"
                            v-model="engineForm[conf.key]"
                            rows="2"
                            :disabled="!canEditSystem"
                            class="ui-input"
                        ></textarea>
                        <input
                            v-else
                            v-model="engineForm[conf.key]"
                            :type="conf.is_secret ? 'password' : 'text'"
                            :disabled="!canEditSystem"
                            class="ui-input"
                            :class="conf.key.includes('url') ? 'font-mono text-xs' : ''"
                        >
                    </div>
                </div>
            </div>
        </div>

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
                        <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-blue-500">info_outline</span>
                        <div class="absolute left-0 top-full mt-2 w-80 p-3 bg-slate-900 text-white text-xs rounded-md border border-slate-700 opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 space-y-1.5 font-normal">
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
            <div v-if="onnxActiveJobs.length > 0" class="p-4 border-b border-slate-200 dark:border-slate-800 space-y-2.5 bg-slate-50/40 dark:bg-slate-950/30">
                <div
                    v-for="job in onnxActiveJobs"
                    :key="job.id"
                    class="p-3 rounded-md border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 space-y-2"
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
                    <div class="h-1.5 w-full rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
                        <div
                            v-if="isJobIndeterminate(job)"
                            class="h-full bg-blue-600 dark:bg-blue-500 rounded-full ui-progress-indeterminate"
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
                <table class="min-w-full divide-y divide-slate-200 dark:divide-slate-800 text-sm">
                    <thead class="bg-slate-50 dark:bg-slate-900/80 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                        <tr>
                            <th class="px-4 py-2.5 text-left font-semibold">{{ t('classification.col_model') }}</th>
                            <th class="px-4 py-2.5 text-left font-semibold w-28">{{ t('classification.col_size') }}</th>
                            <th class="px-4 py-2.5 text-left font-semibold w-28">{{ t('common.status') }}</th>
                            <th class="px-4 py-2.5 text-right font-semibold w-52">{{ t('common.actions') }}</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-slate-200 dark:divide-slate-800 bg-white dark:bg-slate-900">
                        <tr v-if="!overview.onnx_local_models || overview.onnx_local_models.length === 0">
                            <td colspan="4" class="px-4 py-8 text-center text-xs text-slate-400">
                                {{ t('classification.onnx_empty') }}
                            </td>
                        </tr>
                        <tr v-for="m in (overview.onnx_local_models || [])" :key="m.value" class="hover:bg-slate-50/70 dark:hover:bg-slate-800/40">
                            <td class="px-4 py-3">
                                <div class="font-medium text-slate-900 dark:text-white flex items-center gap-2 flex-wrap">
                                    <span>{{ m.label }}</span>
                                    <span
                                        v-if="activeOnnxModel === m.value"
                                        class="text-[10px] px-1.5 py-0.5 rounded bg-blue-50 text-blue-700 border border-blue-200 dark:bg-blue-950/40 dark:text-blue-300 dark:border-blue-900 font-semibold"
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
                                        class="ui-btn-secondary text-xs py-1 px-2.5 text-blue-600 dark:text-blue-400 border-blue-200 dark:border-blue-900/60"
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

        <!-- Step 3B: LLM & Ollama Models Card -->
        <div v-else-if="selectedProvider === 'llm'" class="ui-card overflow-hidden">
            <div class="ui-card-header flex-wrap gap-3">
                <div class="flex items-center gap-2">
                    <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">smart_toy</span>
                    <span class="font-semibold text-slate-700 dark:text-slate-200 text-xs uppercase tracking-wider">
                        {{ t('classification.llm_title') }}
                    </span>
                </div>
                <div class="flex items-center gap-2">
                    <button
                        @click="$emit('detect-ollama')"
                        :disabled="detectingOllama"
                        class="ui-btn-secondary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]" :class="{ 'animate-spin': detectingOllama }">
                            {{ detectingOllama ? 'sync' : 'search' }}
                        </span>
                        <span>{{ t('classification.llm_refresh_ollama') }}</span>
                    </button>
                    <button
                        v-if="canEdit"
                        @click="$emit('open-ollama-pull', '')"
                        class="ui-btn-primary text-xs py-1.5 px-3"
                    >
                        <span class="material-icons text-[15px]">cloud_download</span>
                        <span>{{ t('classification.llm_pull_btn') }}</span>
                    </button>
                </div>
            </div>

            <div class="p-4 space-y-4">
                <div v-if="ollamaPullJobs.length > 0" class="space-y-2.5">
                    <div
                        v-for="job in ollamaPullJobs"
                        :key="job.id"
                        class="p-3 rounded-md border border-slate-200 dark:border-slate-800 bg-slate-50/70 dark:bg-slate-950/40 space-y-2"
                    >
                        <div class="flex flex-wrap items-center justify-between gap-2">
                            <div class="flex items-center gap-2 min-w-0">
                                <span class="text-[11px] px-1.5 py-0.5 rounded border font-medium" :class="jobStageBadgeClass(job)">
                                    {{ t('classification.job_stage.' + (job.stage || 'resolving'), job.stage || 'resolving') }}
                                </span>
                                <span class="font-mono text-xs font-semibold text-slate-900 dark:text-white truncate">{{ job.target }}</span>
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
                        <div class="h-1.5 w-full rounded-full bg-slate-200 dark:bg-slate-800 overflow-hidden">
                            <div
                                v-if="isJobIndeterminate(job)"
                                class="h-full bg-blue-600 dark:bg-blue-500 rounded-full ui-progress-indeterminate"
                            ></div>
                            <div
                                v-else
                                class="h-full rounded-full transition-all duration-200"
                                :class="jobBarColorClass(job)"
                                :style="{ width: jobBarWidth(job) }"
                            ></div>
                        </div>
                        <div v-if="job.error" class="text-xs font-mono text-rose-600 dark:text-rose-400 break-all">
                            {{ job.error }}
                        </div>
                    </div>
                </div>

                <div>
                    <div class="text-xs font-semibold text-slate-700 dark:text-slate-300 mb-2">
                        {{ t('classification.llm_installed') }}
                    </div>
                    <div v-if="ollamaModels.length === 0" class="text-xs text-slate-400 py-2">
                        {{ t('common.no_data') }}
                    </div>
                    <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2.5">
                        <button
                            v-for="m in ollamaModels"
                            :key="m.name"
                            type="button"
                            @click="selectOllamaModel(m.name)"
                            class="text-left p-2.5 rounded-md border transition-colors"
                            :class="engineForm.classification_llm_model === m.name
                                ? 'bg-blue-50/70 border-blue-400 dark:bg-blue-950/30 dark:border-blue-700'
                                : 'bg-slate-50/60 border-slate-200 hover:bg-slate-100/70 dark:bg-slate-950/40 dark:border-slate-800 dark:hover:bg-slate-800/60'"
                        >
                            <div class="flex items-center justify-between gap-2">
                                <span class="font-mono text-xs font-semibold text-slate-900 dark:text-white truncate">{{ m.name }}</span>
                                <span v-if="engineForm.classification_llm_model === m.name" class="material-icons text-blue-600 text-[15px]">check_circle</span>
                            </div>
                            <div class="text-[11px] text-slate-500 dark:text-slate-400 mt-0.5 flex items-center gap-2">
                                <span v-if="m.parameter_size">{{ m.parameter_size }}</span>
                                <span v-if="m.quantization_level">{{ m.quantization_level }}</span>
                                <span v-if="m.size">{{ formatBytes(m.size) }}</span>
                            </div>
                        </button>
                    </div>
                </div>

                <div v-if="(overview.llm_presets || []).length > 0" class="pt-3 border-t border-slate-200 dark:border-slate-800">
                    <div class="text-xs font-semibold text-slate-700 dark:text-slate-300 mb-2">
                        {{ t('classification.llm_presets') }}
                    </div>
                    <div class="flex flex-wrap gap-1.5">
                        <button
                            v-for="preset in overview.llm_presets"
                            :key="preset"
                            type="button"
                            @click="$emit('open-ollama-pull', preset)"
                            class="px-2.5 py-1 rounded text-xs font-mono border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-200 hover:border-blue-400 hover:text-blue-600 dark:hover:text-blue-400 transition-colors"
                        >
                            {{ preset }}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<script>
import CustomSelect from '../../../components/CustomSelect.vue';
import {
    formatBytes,
    isJobIndeterminate,
    jobBarWidth,
    jobBarColorClass,
    jobStageBadgeClass,
    formatJobProgressSummary
} from './jobUtils.js';

export default {
    components: { CustomSelect },
    props: {
        overview: { type: Object, default: () => ({}) },
        engineConfigs: { type: Array, default: () => [] },
        engineForm: { type: Object, default: () => ({}) },
        savingEngine: Boolean,
        startingOnnxEnv: Boolean,
        canEdit: Boolean,
        canEditSystem: Boolean,
        onnxEnvJobs: { type: Array, default: () => [] },
        onnxDownloadJobs: { type: Array, default: () => [] },
        ollamaPullJobs: { type: Array, default: () => [] },
        ollamaModels: { type: Array, default: () => [] },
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
        'dismiss-job'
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
                if (conf.key === 'classification_provider' || provider === 'none') return false;
                if (
                    conf.key === 'classification_confidence' ||
                    conf.key === 'classification_max_input_chars' ||
                    conf.key === 'classification_truncate_strategy'
                ) {
                    return true;
                }
                if (provider === 'onnx') {
                    return conf.key === 'classification_onnx_model';
                }
                if (provider === 'llm') {
                    if (conf.key.startsWith('classification_llm_')) return true;
                    if (conf.key === 'classification_translate_enabled') return true;
                    if (conf.key.startsWith('classification_translate_')) {
                        return String(this.engineForm.classification_translate_enabled) === 'true';
                    }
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
