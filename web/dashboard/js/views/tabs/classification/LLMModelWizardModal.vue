<template>
    <n-modal
        :show="show"
        @update:show="$emit('update:show', $event)"
        preset="card"
        :title="isEdit ? t('classification.llm_wizard.edit_title') : t('classification.llm_wizard.add_title')"
        style="width: 680px; max-width: 95vw"
        :mask-closable="false"
    >
        <!-- Step indicator in Add mode -->
        <div v-if="!isEdit" class="mb-5">
            <div class="grid grid-cols-4 gap-2">
                <div
                    v-for="s in wizardSteps"
                    :key="s.step"
                    class="flex items-center gap-2 px-2.5 py-2 rounded-lg border text-xs transition-colors"
                    :class="currentStep === s.step
                        ? 'bg-[#18a058]/10 border-[#18a058] text-[#18a058] dark:bg-[#63e2b7]/[0.12] dark:border-[#63e2b7] dark:text-[#63e2b7] font-semibold'
                        : currentStep > s.step
                            ? 'bg-zinc-100 dark:bg-[#222227] border-zinc-200 dark:border-white/[0.1] text-zinc-700 dark:text-zinc-300'
                            : 'bg-zinc-50/50 dark:bg-[#18181c] border-zinc-200/70 dark:border-white/[0.06] text-zinc-400'"
                >
                    <span class="material-icons-outlined text-[15px]">
                        {{ currentStep > s.step ? 'check_circle' : s.icon }}
                    </span>
                    <span class="truncate">{{ t(s.labelKey) }}</span>
                </div>
            </div>
        </div>

        <div class="space-y-5 max-h-[65vh] overflow-y-auto pr-1">
            <!-- Section 1: Protocol -->
            <div v-if="isEdit || currentStep === 1" class="space-y-3">
                <div class="flex items-center gap-2 text-sm font-semibold text-zinc-800 dark:text-zinc-100">
                    <span class="material-icons-outlined text-[17px] text-[#18a058] dark:text-[#63e2b7]">api</span>
                    <span>{{ t('classification.llm_wizard.step_protocol') }}</span>
                </div>
                <n-select
                    :value="form.protocol"
                    :options="protocolOptions"
                    :consistent-menu-width="false"
                    @update:value="selectProtocol"
                />
            </div>

            <!-- Section 2: Endpoint & Key & Zero-token Probe -->
            <div v-if="isEdit || currentStep === 2" class="space-y-4">
                <div class="flex items-center gap-2 text-sm font-semibold text-zinc-800 dark:text-zinc-100">
                    <span class="material-icons-outlined text-[17px] text-[#18a058] dark:text-[#63e2b7]">link</span>
                    <span>{{ t('classification.llm_wizard.step_endpoint') }}</span>
                </div>
                <div class="space-y-3">
                    <div>
                        <div class="flex items-center gap-1.5 mb-1">
                            <label class="text-xs font-medium text-zinc-600 dark:text-zinc-300">
                                {{ t('classification.llm_wizard.base_url') }}
                            </label>
                            <n-tooltip trigger="hover" placement="top">
                                <template #trigger>
                                    <span class="material-icons-outlined text-zinc-400 text-[14px] cursor-help">info</span>
                                </template>
                                <div class="max-w-xs text-xs">{{ t('classification.llm_wizard.base_url_hint') }}</div>
                            </n-tooltip>
                        </div>
                        <n-input
                            v-model:value="form.base_url"
                            :placeholder="defaultBaseUrl(form.protocol)"
                            class="font-mono"
                        />
                    </div>
                    <div>
                        <div class="flex items-center gap-1.5 mb-1">
                            <label class="text-xs font-medium text-zinc-600 dark:text-zinc-300">
                                {{ t('classification.llm_wizard.api_key') }}
                            </label>
                            <n-tooltip trigger="hover" placement="top">
                                <template #trigger>
                                    <span class="material-icons-outlined text-zinc-400 text-[14px] cursor-help">info</span>
                                </template>
                                <div class="max-w-xs text-xs">{{ t('classification.llm_wizard.api_key_hint') }}</div>
                            </n-tooltip>
                        </div>
                        <n-input
                            v-model:value="form.api_key"
                            type="password"
                            show-password-on="click"
                            :placeholder="t('classification.llm_wizard.api_key_placeholder')"
                            class="font-mono"
                        />
                    </div>
                    <div class="flex items-center gap-3 pt-1">
                        <n-button size="small" secondary :loading="probing" @click="probeEndpoint(false)">
                            <template #icon>
                                <span class="material-icons-outlined text-[15px]">wifi_tethering</span>
                            </template>
                            {{ t('classification.llm_wizard.probe_btn') }}
                        </n-button>
                        <span v-if="probeStatus === 'ok'" class="text-xs text-[#18a058] dark:text-[#63e2b7] flex items-center gap-1">
                            <span class="material-icons-outlined text-[15px]">check_circle</span>
                            {{ t('classification.llm_wizard.probe_ok', { count: discoveredModels.length }) }}
                        </span>
                        <span v-else-if="probeStatus === 'error'" class="text-xs text-rose-500 flex items-center gap-1 break-all">
                            <span class="material-icons-outlined text-[15px]">error</span>
                            {{ probeError }}
                        </span>
                    </div>
                </div>
            </div>

            <!-- Section 3: Model & Display Name & Reliability -->
            <div v-if="isEdit || currentStep === 3" class="space-y-4">
                <div class="flex items-center gap-2 text-sm font-semibold text-zinc-800 dark:text-zinc-100">
                    <span class="material-icons-outlined text-[17px] text-[#18a058] dark:text-[#63e2b7]">smart_toy</span>
                    <span>{{ t('classification.llm_wizard.step_model') }}</span>
                </div>
                <div class="space-y-3">
                    <div>
                        <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                            {{ t('classification.llm_wizard.model_name') }}
                        </label>
                        <n-select
                            v-if="discoveredModels.length > 0"
                            :value="form.model_name"
                            filterable
                            tag
                            :options="modelSelectOptions"
                            :consistent-menu-width="false"
                            :placeholder="t('classification.llm_wizard.model_placeholder')"
                            @update:value="onModelSelected"
                        />
                        <n-input
                            v-else
                            :value="form.model_name"
                            :placeholder="t('classification.llm_wizard.model_placeholder')"
                            class="font-mono"
                            @update:value="onModelSelected"
                        />
                    </div>
                    <div>
                        <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                            {{ t('classification.llm_wizard.display_name') }}
                        </label>
                        <n-input
                            v-model:value="form.display_name"
                            :placeholder="t('classification.llm_wizard.display_name_placeholder')"
                        />
                    </div>
                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-1">
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.timeout_seconds') }}
                            </label>
                            <n-input-number v-model:value="form.timeout_seconds" :min="15" :max="600" style="width: 100%" />
                        </div>
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.max_retries') }}
                            </label>
                            <n-input-number v-model:value="form.max_retries" :min="0" :max="3" style="width: 100%" />
                        </div>
                        <div class="flex flex-col justify-end pb-1">
                            <div class="flex items-center justify-between px-3 py-1.5 rounded-lg border border-zinc-200 dark:border-white/[0.08]">
                                <span class="text-xs text-zinc-700 dark:text-zinc-300">{{ t('classification.llm_wizard.enabled') }}</span>
                                <n-switch v-model:value="form.enabled" size="small" />
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Section 4: Translation, Limits, Prompt, Truncation, Confidence -->
            <div v-if="isEdit || currentStep === 4" class="space-y-4">
                <div class="flex items-center gap-2 text-sm font-semibold text-zinc-800 dark:text-zinc-100">
                    <span class="material-icons-outlined text-[17px] text-[#18a058] dark:text-[#63e2b7]">tune</span>
                    <span>{{ t('classification.llm_wizard.step_policy') }}</span>
                </div>
                <div class="space-y-3">
                    <div class="flex items-center justify-between p-3 rounded-lg border border-zinc-200 dark:border-white/[0.08] bg-zinc-50/50 dark:bg-[#222227]/60">
                        <div class="flex items-center gap-1.5">
                            <span class="text-xs font-medium text-zinc-700 dark:text-zinc-200">
                                {{ t('classification.llm_wizard.translate_enabled') }}
                            </span>
                            <n-tooltip trigger="hover" placement="top">
                                <template #trigger>
                                    <span class="material-icons-outlined text-zinc-400 text-[14px] cursor-help">info</span>
                                </template>
                                <div class="max-w-xs text-xs">{{ t('classification.llm_wizard.translate_hint') }}</div>
                            </n-tooltip>
                        </div>
                        <n-switch v-model:value="form.translate_enabled" size="small" />
                    </div>

                    <div v-if="form.translate_enabled" class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.translate_target') }}
                            </label>
                            <n-select
                                v-model:value="form.translate_target"
                                :options="translateTargetOptions"
                                :consistent-menu-width="false"
                            />
                        </div>
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.translate_title_max') }}
                            </label>
                            <n-input-number v-model:value="form.translate_title_max_len" :min="8" :max="120" style="width: 100%" />
                        </div>
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.translate_summary_max') }}
                            </label>
                            <n-input-number v-model:value="form.translate_summary_max_len" :min="30" :max="500" style="width: 100%" />
                        </div>
                    </div>

                    <div>
                        <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                            {{ t('classification.llm_wizard.custom_prompt') }}
                        </label>
                        <n-input
                            v-model:value="form.custom_prompt"
                            type="textarea"
                            :autosize="{ minRows: 2, maxRows: 4 }"
                            :placeholder="t('classification.llm_wizard.custom_prompt_placeholder')"
                        />
                    </div>

                    <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.truncate_strategy') }}
                            </label>
                            <n-select v-model:value="form.truncate_strategy" :options="truncateOptions" :consistent-menu-width="false" />
                        </div>
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.max_input_chars') }}
                            </label>
                            <n-input-number v-model:value="form.max_input_chars" :min="0" :max="64000" :step="500" style="width: 100%" />
                        </div>
                        <div>
                            <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                {{ t('classification.llm_wizard.confidence') }}
                            </label>
                            <n-input-number v-model:value="form.confidence" :min="10" :max="100" style="width: 100%" />
                        </div>
                    </div>

                    <div class="p-3 rounded-lg border border-zinc-200 dark:border-white/[0.08] bg-zinc-50/50 dark:bg-[#222227]/60 space-y-3">
                        <div class="flex items-center justify-between">
                            <div class="flex items-center gap-1.5">
                                <span class="text-xs font-medium text-zinc-700 dark:text-zinc-200">
                                    {{ t('classification.llm_wizard.batch_enabled') }}
                                </span>
                                <n-tooltip trigger="hover" placement="top">
                                    <template #trigger>
                                        <span class="material-icons-outlined text-zinc-400 text-[14px] cursor-help">info</span>
                                    </template>
                                    <div class="max-w-xs text-xs">{{ t('classification.llm_wizard.batch_hint') }}</div>
                                </n-tooltip>
                            </div>
                            <n-switch v-model:value="form.batch_enabled" size="small" />
                        </div>

                        <div v-if="form.batch_enabled" class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
                            <div>
                                <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                    {{ t('classification.llm_wizard.batch_size') }}
                                </label>
                                <n-input-number v-model:value="form.batch_size" :min="2" :max="50" style="width: 100%" />
                            </div>
                            <div>
                                <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                    {{ t('classification.llm_wizard.batch_wait_mode') }}
                                </label>
                                <n-select v-model:value="form.batch_wait_mode" :options="batchWaitModeOptions" :consistent-menu-width="false" />
                            </div>
                            <div v-if="form.batch_wait_mode === 'fixed_delay'" class="sm:col-span-2 grid grid-cols-1 sm:grid-cols-2 gap-3">
                                <div>
                                    <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                        {{ t('classification.llm_wizard.batch_wait_seconds') }}
                                    </label>
                                    <n-select
                                        :value="batchDelayPresetValue"
                                        :options="batchDelayPresetOptions"
                                        :consistent-menu-width="false"
                                        @update:value="onBatchDelayPresetChange"
                                    />
                                </div>
                                <div v-if="batchDelayPresetValue === 'custom'">
                                    <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">
                                        {{ t('classification.llm_wizard.batch_wait_preset_custom') }}
                                    </label>
                                    <n-input-number v-model:value="form.batch_wait_seconds" :min="1" :max="3600" style="width: 100%" />
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <template #footer>
            <div class="flex items-center justify-between gap-3">
                <n-button @click="$emit('update:show', false)">{{ t('common.cancel') }}</n-button>
                <div class="flex items-center gap-2">
                    <n-button v-if="!isEdit && currentStep > 1" @click="currentStep--">
                        {{ t('classification.llm_wizard.prev') }}
                    </n-button>
                    <n-button
                        v-if="!isEdit && currentStep === 1"
                        type="primary"
                        @click="currentStep = 2"
                    >
                        {{ t('classification.llm_wizard.next') }}
                    </n-button>
                    <n-button
                        v-else-if="!isEdit && currentStep === 2"
                        type="primary"
                        :loading="probing"
                        @click="probeEndpoint(true)"
                    >
                        {{ t('classification.llm_wizard.probe_and_next') }}
                    </n-button>
                    <n-button
                        v-else-if="!isEdit && currentStep === 3"
                        type="primary"
                        :disabled="!form.model_name.trim()"
                        @click="currentStep = 4"
                    >
                        {{ t('classification.llm_wizard.next') }}
                    </n-button>
                    <n-button
                        v-else
                        type="primary"
                        :loading="saving"
                        :disabled="!form.model_name.trim()"
                        @click="submit"
                    >
                        {{ isEdit ? t('common.save') : t('classification.llm_wizard.finish') }}
                    </n-button>
                </div>
            </div>
        </template>
    </n-modal>
</template>

<script>
import http, { formatAPIError } from '../../../utils/http.js';

const DEFAULT_BASE_URLS = {
    ollama: 'http://localhost:11434',
    openai: 'https://api.openai.com/v1',
    gemini: 'https://generativelanguage.googleapis.com',
    claude: 'https://api.anthropic.com'
};

function createEmptyForm() {
    return {
        id: null,
        display_name: '',
        protocol: 'ollama',
        base_url: DEFAULT_BASE_URLS.ollama,
        api_key: '',
        model_name: '',
        enabled: true,
        priority: 0,
        confidence: 60,
        max_input_chars: 4000,
        truncate_strategy: 'title_head_tail',
        custom_prompt: '',
        translate_enabled: false,
        translate_target: 'zh_CN',
        translate_title_max_len: 25,
        translate_summary_max_len: 120,
        timeout_seconds: 90,
        max_retries: 1,
        batch_enabled: false,
        batch_size: 5,
        batch_wait_mode: 'immediate',
        batch_wait_seconds: 10
    };
}

export default {
    props: {
        show: Boolean,
        profile: { type: Object, default: null },
        t: { type: Function, required: true }
    },
    emits: ['update:show', 'saved'],
    inject: ['showToast'],
    data() {
        return {
            currentStep: 1,
            form: createEmptyForm(),
            probing: false,
            probeStatus: '',
            probeError: '',
            discoveredModels: [],
            lastAutoDisplayName: '',
            saving: false
        };
    },
    computed: {
        isEdit() {
            return Boolean(this.profile && this.profile.id);
        },
        wizardSteps() {
            return [
                { step: 1, icon: 'api', labelKey: 'classification.llm_wizard.step_protocol' },
                { step: 2, icon: 'link', labelKey: 'classification.llm_wizard.step_endpoint' },
                { step: 3, icon: 'smart_toy', labelKey: 'classification.llm_wizard.step_model' },
                { step: 4, icon: 'tune', labelKey: 'classification.llm_wizard.step_policy' }
            ];
        },
        protocolOptions() {
            return [
                { value: 'ollama', label: this.t('classification.llm_wizard.proto_ollama') },
                { value: 'openai', label: this.t('classification.llm_wizard.proto_openai') },
                { value: 'gemini', label: this.t('classification.llm_wizard.proto_gemini') },
                { value: 'claude', label: this.t('classification.llm_wizard.proto_claude') }
            ];
        },
        modelSelectOptions() {
            const opts = (this.discoveredModels || []).map(m => ({
                value: m.id,
                label: m.name && m.name !== m.id ? `${m.name} · ${m.id}` : m.id
            }));
            const cur = String(this.form.model_name || '').trim();
            if (cur && !opts.some(o => o.value === cur)) {
                opts.unshift({ value: cur, label: cur });
            }
            return opts;
        },
        translateTargetOptions() {
            return [
                { value: 'zh_CN', label: this.t('config.classification.translate_target.zh_CN') },
                { value: 'zh_TW', label: this.t('config.classification.translate_target.zh_TW') },
                { value: 'en_US', label: this.t('config.classification.translate_target.en_US') },
                { value: 'ja_JP', label: this.t('config.classification.translate_target.ja_JP') },
                { value: 'ko_KR', label: this.t('config.classification.translate_target.ko_KR') },
                { value: 'fr_FR', label: this.t('config.classification.translate_target.fr_FR') },
                { value: 'de_DE', label: this.t('config.classification.translate_target.de_DE') },
                { value: 'ru_RU', label: this.t('config.classification.translate_target.ru_RU') },
                { value: 'it_IT', label: this.t('config.classification.translate_target.it_IT') },
                { value: 'es_ES', label: this.t('config.classification.translate_target.es_ES') },
                { value: 'pt_PT', label: this.t('config.classification.translate_target.pt_PT') },
                { value: 'pt_BR', label: this.t('config.classification.translate_target.pt_BR') }
            ];
        },
        truncateOptions() {
            return [
                { value: 'title_head_tail', label: this.t('config.classification.truncate_strategy.title_head_tail') },
                { value: 'head', label: this.t('config.classification.truncate_strategy.head') },
                { value: 'tail', label: this.t('config.classification.truncate_strategy.tail') }
            ];
        },
        batchWaitModeOptions() {
            return [
                { value: 'immediate', label: this.t('classification.llm_wizard.batch_wait_immediate') },
                { value: 'fixed_delay', label: this.t('classification.llm_wizard.batch_wait_fixed_delay') },
                { value: 'wait_full', label: this.t('classification.llm_wizard.batch_wait_full') }
            ];
        },
        batchDelayPresetValue() {
            const sec = Number(this.form.batch_wait_seconds || 10);
            if ([5, 10, 30, 60].includes(sec)) return String(sec);
            return 'custom';
        },
        batchDelayPresetOptions() {
            return [
                { value: '5', label: '5s' },
                { value: '10', label: '10s' },
                { value: '30', label: '30s' },
                { value: '60', label: '60s' },
                { value: 'custom', label: this.t('classification.llm_wizard.batch_wait_preset_custom') }
            ];
        }
    },
    watch: {
        show(val) {
            if (val) {
                this.resetModal();
            }
        }
    },
    methods: {
        defaultBaseUrl(proto) {
            return DEFAULT_BASE_URLS[proto] || '';
        },
        resetModal() {
            this.currentStep = 1;
            this.probing = false;
            this.probeStatus = '';
            this.probeError = '';
            this.discoveredModels = [];
            if (this.profile && this.profile.id) {
                this.form = { ...createEmptyForm(), ...this.profile };
                this.lastAutoDisplayName = this.form.display_name || this.form.model_name || '';
            } else {
                this.form = createEmptyForm();
                this.lastAutoDisplayName = '';
            }
        },
        selectProtocol(proto) {
            const prevDefault = DEFAULT_BASE_URLS[this.form.protocol] || '';
            this.form.protocol = proto;
            if (!this.form.base_url || this.form.base_url === prevDefault) {
                this.form.base_url = DEFAULT_BASE_URLS[proto] || '';
            }
            this.probeStatus = '';
            this.probeError = '';
            this.discoveredModels = [];
        },
        onBatchDelayPresetChange(val) {
            if (val !== 'custom') {
                this.form.batch_wait_seconds = Number(val);
            } else if ([5, 10, 30, 60].includes(Number(this.form.batch_wait_seconds))) {
                this.form.batch_wait_seconds = 15;
            }
        },
        onModelSelected(val) {
            const nextVal = val || '';
            this.form.model_name = nextVal;
            if (!this.form.display_name || this.form.display_name === this.lastAutoDisplayName) {
                this.form.display_name = nextVal;
                this.lastAutoDisplayName = nextVal;
            }
        },
        async probeEndpoint(advanceOnSuccess) {
            this.probing = true;
            this.probeStatus = '';
            this.probeError = '';
            try {
                const res = await http.post('/api/dashboard/classification/llm/probe', {
                    protocol: this.form.protocol,
                    base_url: this.form.base_url || this.defaultBaseUrl(this.form.protocol),
                    api_key: this.form.api_key
                });
                const models = res.data?.models || [];
                this.discoveredModels = models;
                this.probeStatus = 'ok';
                if (!this.form.model_name && models.length > 0) {
                    this.form.model_name = models[0].id;
                    if (!this.form.display_name || this.form.display_name === this.lastAutoDisplayName) {
                        this.form.display_name = models[0].name || models[0].id;
                        this.lastAutoDisplayName = this.form.display_name;
                    }
                }
                if (advanceOnSuccess) {
                    this.currentStep = 3;
                }
            } catch (e) {
                this.probeStatus = 'error';
                this.probeError = formatAPIError(e, this.t);
            } finally {
                this.probing = false;
            }
        },
        async submit() {
            if (!this.form.model_name.trim()) return;
            this.saving = true;
            try {
                const payload = { ...this.form };
                if (!payload.display_name.trim()) {
                    payload.display_name = payload.model_name.trim();
                }
                if (this.isEdit) {
                    await http.put(`/api/dashboard/classification/llm/profiles/${this.form.id}`, payload);
                } else {
                    await http.post('/api/dashboard/classification/llm/profiles', payload);
                }
                this.showToast(this.t('common.saved_success'), 'success');
                this.$emit('saved');
                this.$emit('update:show', false);
            } catch (e) {
                this.showToast(formatAPIError(e, this.t), 'error');
            } finally {
                this.saving = false;
            }
        }
    }
};
</script>
