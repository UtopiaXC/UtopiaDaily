<template>
    <div class="space-y-6">
        <div class="flex flex-wrap justify-between items-center gap-3">
            <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">{{ t('classification.title') }}</h1>
            <n-button secondary size="small" :loading="loading" @click="refreshCurrent">
                <template #icon>
                    <span class="material-icons-outlined text-[16px]">refresh</span>
                </template>
                {{ t('common.refresh') }}
            </n-button>
        </div>

        <n-tabs type="line" :value="activeSubtab" @update:value="switchSubtab">
            <n-tab name="engine" :tab="t('classification.tab.engine')" />
            <n-tab name="profiles" :tab="t('classification.tab.profiles')" />
            <n-tab name="queue">
                <div class="inline-flex items-center gap-2">
                    <span>{{ t('classification.tab.queue') }}</span>
                    <n-tag v-if="queuePendingTotal > 0" type="success" size="tiny" round :bordered="false">
                        {{ queuePendingTotal }}
                    </n-tag>
                </div>
            </n-tab>
        </n-tabs>

        <div v-if="loading && !initialized" class="py-16 flex flex-col items-center justify-center gap-3 text-zinc-500 dark:text-zinc-400">
            <n-spin size="medium" />
            <p class="text-xs">{{ t('common.loading') }}</p>
        </div>

        <div v-else>
            <ClassificationEnginePanel
                v-if="activeSubtab === 'engine'"
                :overview="overview"
                :engine-configs="engineConfigs"
                :engine-form="engineForm"
                :saving-engine="savingEngine"
                :engine-save-status="engineSaveStatus"
                :starting-onnx-env="startingONNXEnv"
                :can-edit="canEdit"
                :can-edit-system="canEditSystem"
                :onnx-env-jobs="onnxEnvJobs"
                :onnx-download-jobs="onnxDownloadJobs"
                :ollama-pull-jobs="ollamaPullJobs"
                :ollama-models="ollamaModels"
                :llm-profiles="llmProfiles"
                :detecting-ollama="detectingOllama"
                :t="t"
                @save-settings="saveEngineSettings"
                @prepare-onnx-env="prepareONNXEnv"
                @open-onnx-download="openONNXDownloadModal"
                @set-default-onnx="setDefaultONNXModel"
                @delete-onnx="requestDeleteONNXModel"
                @detect-ollama="detectOllamaModels(false)"
                @open-ollama-pull="openOllamaPullWithPreset"
                @cancel-job="cancelModelJob"
                @dismiss-job="dismissModelJob"
                @add-llm-profile="openAddLLMProfile"
                @edit-llm-profile="openEditLLMProfile"
                @delete-llm-profile="requestDeleteLLMProfile"
                @toggle-llm-profile="toggleLLMProfile"
                @move-llm-profile="moveLLMProfile"
            />

            <ClassificationProfilesPanel
                v-else-if="activeSubtab === 'profiles'"
                :profiles="profiles"
                :profile-draft="profileDraft"
                :can-edit="canEdit"
                :saving-profile="savingProfile"
                :loading-template="loadingTemplate"
                :current-locale="currentLocale"
                :t="t"
                @open-create="openCreateProfileModal"
                @select-profile="selectProfile"
                @save-profile="saveActiveProfile"
                @load-template="loadProfileTemplate"
                @request-delete="deleteProfileConfirm = true"
            />

            <ClassificationQueuePanel
                v-else-if="activeSubtab === 'queue'"
                :queue-status="queueStatus"
                :queue-tasks="queueTasks"
                :queue-page="queuePage"
                :queue-page-size="queuePageSize"
                :queue-total="queueTotal"
                :queue-filter="queueFilter"
                :queue-busy="queueBusy"
                :can-edit="canEdit"
                :t="t"
                @enqueue-untagged="enqueueUntagged"
                @toggle-pause="togglePauseQueue"
                @bulk-action="queueBulkAction"
                @change-filter="changeQueueFilter"
                @change-page="changeQueuePage"
                @open-detail="openTaskDetail"
                @cancel-task="cancelTask"
                @retry-task="retryTask"
            />
        </div>

        <OnnxModelModal
            :show="onnxModal.show"
            :submitting="onnxModal.submitting"
            :can-edit="canEdit"
            :presets="overview.onnx_presets || []"
            :active-job="activeONNXModalJob"
            :download-jobs="onnxDownloadJobs"
            :t="t"
            @close="onnxModal.show = false"
            @download="downloadONNXRepo"
            @cancel-job="cancelModelJob"
        />

        <OllamaPullModal
            :show="ollamaPullModal.show"
            :initial-url="ollamaPullModal.url"
            :initial-model="ollamaPullModal.model"
            :submitting="ollamaPullModal.submitting"
            :can-edit="canEdit"
            :presets="overview.llm_presets || []"
            :active-job="activeOllamaModalJob"
            :pull-jobs="ollamaPullJobs"
            :t="t"
            @close="ollamaPullModal.show = false"
            @pull="pullOllamaModel"
            @cancel-job="cancelModelJob"
        />

        <!-- Create Profile Modal -->
        <transition name="modal">
            <div v-if="createProfileModal.show" class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
                <div class="bg-white dark:bg-[#18181c] rounded-lg border border-slate-200 dark:border-white/[0.09] w-full max-w-md p-5 space-y-4">
                    <h3 class="text-sm font-semibold text-slate-900 dark:text-white">{{ t('classification.create_profile') }}</h3>
                    <div>
                        <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                            {{ t('classification.profile_name') }}
                        </label>
                        <input v-model="createProfileModal.name" type="text" class="ui-input">
                    </div>
                    <div>
                        <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">
                            {{ t('classification.profile_desc') }}
                        </label>
                        <input v-model="createProfileModal.description" type="text" class="ui-input">
                    </div>
                    <label class="inline-flex items-center gap-2 cursor-pointer">
                        <input
                            type="checkbox"
                            v-model="createProfileModal.is_default"
                            class="rounded border-slate-300 dark:border-white/[0.12] text-[#18a058] focus:ring-emerald-500 h-4 w-4"
                        >
                        <span class="text-xs text-slate-700 dark:text-slate-300">{{ t('classification.profile_set_default') }}</span>
                    </label>
                    <div class="flex justify-end gap-2 pt-2">
                        <button @click="createProfileModal.show = false" class="ui-btn-secondary text-xs">{{ t('common.cancel') }}</button>
                        <button @click="createProfile" :disabled="creatingProfile" class="ui-btn-primary text-xs">
                            {{ creatingProfile ? t('common.saving') : t('common.create') }}
                        </button>
                    </div>
                </div>
            </div>
        </transition>

        <ConfirmModal
            :show="deleteProfileConfirm"
            :title="t('common.delete')"
            :message="t('classification.profile_delete_confirm')"
            :t="t"
            @confirm="deleteSelectedProfile"
            @cancel="deleteProfileConfirm = false"
        />

        <ConfirmModal
            :show="deleteONNXConfirm.show"
            :title="t('common.delete')"
            :message="deleteONNXConfirm.name"
            :t="t"
            @confirm="performDeleteONNXModel"
            @cancel="deleteONNXConfirm.show = false"
        />

        <TaskDetailModal
            :show="taskDetailModal.show"
            :loading="taskDetailModal.loading"
            :task="taskDetailModal.task"
            :can-edit="canEdit"
            :t="t"
            @close="closeTaskDetail"
            @retry="retryFromDetailModal"
        />

        <LLMModelWizardModal
            v-model:show="llmWizard.show"
            :profile="llmWizard.profile"
            :t="t"
            @saved="fetchLLMProfiles"
        />

        <ConfirmModal
            :show="deleteLLMConfirm.show"
            :title="t('common.delete')"
            :message="deleteLLMConfirm.name"
            :t="t"
            @confirm="performDeleteLLMProfile"
            @cancel="deleteLLMConfirm.show = false"
        />
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import ConfirmModal from '../../components/ConfirmModal.vue';
import ClassificationEnginePanel from './classification/ClassificationEnginePanel.vue';
import ClassificationProfilesPanel from './classification/ClassificationProfilesPanel.vue';
import ClassificationQueuePanel from './classification/ClassificationQueuePanel.vue';
import OnnxModelModal from './classification/OnnxModelModal.vue';
import OllamaPullModal from './classification/OllamaPullModal.vue';
import TaskDetailModal from './classification/TaskDetailModal.vue';
import LLMModelWizardModal from './classification/LLMModelWizardModal.vue';

function cloneProfileForDraft(profile) {
    if (!profile) return null;
    return {
        id: profile.id,
        name: profile.name || '',
        description: profile.description || '',
        is_default: Boolean(profile.is_default),
        groups: (profile.groups || []).map(g => ({
            id: g.id || 0,
            name: g.name || '',
            description: g.description || '',
            selection_mode: g.selection_mode || 'limit',
            max_results: Number(g.max_results) > 0 ? Number(g.max_results) : 1,
            tags: (g.tags || []).map(tag => ({
                id: tag.id || 0,
                name: tag.name || '',
                description: tag.description || '',
                priority: Number(tag.priority) || 0,
                keywordsText: (tag.keywords || [])
                    .map(k => (typeof k === 'string' ? k : k?.keyword || ''))
                    .filter(Boolean)
                    .join(', ')
            }))
        }))
    };
}

function serializeDraftToSaveInput(draft) {
    return {
        name: String(draft.name || '').trim(),
        description: String(draft.description || '').trim(),
        is_default: Boolean(draft.is_default),
        groups: (draft.groups || []).map(g => {
            const mode = ['single', 'limit', 'multi'].includes(g.selection_mode) ? g.selection_mode : 'limit';
            const maxRes = mode === 'single' ? 1 : (Math.max(1, parseInt(g.max_results, 10) || 1));
            return {
                id: g.id || 0,
                name: String(g.name || '').trim(),
                description: String(g.description || '').trim(),
                selection_mode: mode,
                max_results: maxRes,
                tags: (g.tags || []).map(tag => ({
                    id: tag.id || 0,
                    name: String(tag.name || '').trim(),
                    description: String(tag.description || '').trim(),
                    priority: parseInt(tag.priority, 10) || 0,
                    keywords: String(tag.keywordsText || '')
                        .split(/[,，\n]/)
                        .map(s => s.trim())
                        .filter(Boolean)
                }))
            };
        })
    };
}

export default {
    components: {
        ConfirmModal,
        ClassificationEnginePanel,
        ClassificationProfilesPanel,
        ClassificationQueuePanel,
        OnnxModelModal,
        OllamaPullModal,
        TaskDetailModal,
        LLMModelWizardModal
    },
    props: ['t', 'currentUser', 'currentLocale', 'subtab'],
    emits: ['update:subtab'],
    inject: ['showToast'],
    data() {
        const initialSubtab = ['engine', 'profiles', 'queue'].includes(this.subtab) ? this.subtab : 'engine';
        return {
            activeSubtab: initialSubtab,
            loading: false,
            initialized: false,

            overview: {},
            engineConfigs: [],
            engineForm: {},
            savingEngine: false,
            engineSaveStatus: 'idle',
            hydratingEngine: false,
            engineSaveTimer: null,
            startingONNXEnv: false,

            modelJobs: [],
            knownJobStatus: {},
            jobPollTimer: null,
            pollingJobs: false,

            onnxModal: {
                show: false,
                submitting: false,
                activeJobId: ''
            },
            deleteONNXConfirm: {
                show: false,
                name: ''
            },

            ollamaModels: [],
            detectingOllama: false,
            llmProfiles: [],
            llmWizard: {
                show: false,
                profile: null
            },
            deleteLLMConfirm: {
                show: false,
                id: null,
                name: ''
            },
            ollamaPullModal: {
                show: false,
                url: 'http://127.0.0.1:11434',
                model: '',
                submitting: false,
                activeJobId: ''
            },

            profiles: [],
            profileDraft: null,
            savingProfile: false,
            loadingTemplate: false,
            creatingProfile: false,
            deleteProfileConfirm: false,
            createProfileModal: {
                show: false,
                name: '',
                description: '',
                is_default: false
            },

            queueStatus: {
                worker_state: 'idle',
                paused: false,
                current_task_id: 0,
                stats: {}
            },
            queueTasks: [],
            queuePage: 1,
            queuePageSize: 20,
            queueTotal: 0,
            queueFilter: 'all',
            queueBusy: false,
            queueTimer: null,
            taskDetailModal: {
                show: false,
                loading: false,
                task: null
            }
        };
    },
    computed: {
        canEdit() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('classification.edit');
        },
        canViewSystem() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('system.config.view');
        },
        canEditSystem() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('system.config.edit');
        },
        selectedProvider() {
            if (this.engineConfigs.length > 0 && this.engineForm.classification_provider) {
                return String(this.engineForm.classification_provider);
            }
            return String(this.overview.system_provider || 'none');
        },
        onnxEnvJobs() {
            return (this.modelJobs || []).filter(j => j.kind === 'onnx_env');
        },
        onnxDownloadJobs() {
            return (this.modelJobs || []).filter(j => j.kind === 'onnx_download');
        },
        ollamaPullJobs() {
            return (this.modelJobs || []).filter(j => j.kind === 'ollama_pull');
        },
        activeONNXModalJob() {
            if (this.onnxModal.activeJobId) {
                const found = this.onnxDownloadJobs.find(j => j.id === this.onnxModal.activeJobId);
                if (found) return found;
            }
            return this.onnxDownloadJobs.find(j => j.status === 'running') || null;
        },
        activeOllamaModalJob() {
            if (this.ollamaPullModal.activeJobId) {
                const found = this.ollamaPullJobs.find(j => j.id === this.ollamaPullModal.activeJobId);
                if (found) return found;
            }
            const target = String(this.ollamaPullModal.model || '').trim();
            if (target) {
                const byTarget = this.ollamaPullJobs.find(j => j.target === target && j.status === 'running');
                if (byTarget) return byTarget;
            }
            return this.ollamaPullJobs.find(j => j.status === 'running') || null;
        },
        queuePendingTotal() {
            const st = this.queueStatus?.stats || {};
            return (st.pending || 0) + (st.running || 0);
        }
    },
    watch: {
        subtab(next) {
            const target = ['engine', 'profiles', 'queue'].includes(next) ? next : 'engine';
            if (target !== this.activeSubtab) {
                this.applySubtab(target);
            }
        },
        'engineForm': {
            deep: true,
            handler() {
                if (!this.initialized || this.hydratingEngine || !this.canEditSystem) return;
                clearTimeout(this.engineSaveTimer);
                this.engineSaveStatus = 'saving';
                this.engineSaveTimer = setTimeout(() => this.saveEngineSettings(), 400);
            }
        },
        'engineForm.classification_provider'(next) {
            if (this.initialized && next === 'llm' && String(this.engineForm.classification_llm_protocol || 'ollama') !== 'openai') {
                this.detectOllamaModels(true);
            }
        },
        'engineForm.classification_llm_protocol'(next) {
            if (this.initialized && next !== 'openai' && this.selectedProvider === 'llm') {
                this.detectOllamaModels(true);
            }
        }
    },
    async mounted() {
        await this.loadInitialData();
    },
    unmounted() {
        this.stopQueuePolling();
        this.stopJobPolling();
        clearTimeout(this.engineSaveTimer);
    },
    methods: {
        syncJobs(nextJobs, detectTransitions = true) {
            const list = Array.isArray(nextJobs) ? nextJobs : [];
            const nextStatusMap = {};
            let shouldRefreshOverview = false;
            let shouldRefreshOllama = false;

            list.forEach(job => {
                if (!job || !job.id) return;
                nextStatusMap[job.id] = job.status;
                if (!detectTransitions) return;
                const prev = this.knownJobStatus[job.id];
                if (prev === 'running' && job.status !== 'running') {
                    if (job.status === 'completed') {
                        const label = job.target || this.t('classification.job_kind.' + job.kind, job.kind);
                        this.showToast(this.t('classification.job_completed').replace('{target}', label), 'success');
                        shouldRefreshOverview = true;
                        if (job.kind === 'ollama_pull') shouldRefreshOllama = true;
                    } else if (job.status === 'failed') {
                        const fallback = this.t('classification.job_failed').replace('{target}', job.target || job.kind);
                        this.showToast(job.error || fallback, 'error');
                    } else if (job.status === 'cancelled') {
                        const label = job.target || this.t('classification.job_kind.' + job.kind, job.kind);
                        this.showToast(this.t('classification.job_cancelled').replace('{target}', label), 'success');
                    }
                }
            });

            this.knownJobStatus = nextStatusMap;
            this.modelJobs = list;

            if (list.some(j => j.status === 'running')) {
                this.startJobPolling();
            } else {
                this.stopJobPolling();
            }
            if (shouldRefreshOverview) this.fetchEngineData(false, true);
            if (shouldRefreshOllama) this.detectOllamaModels(true);
        },
        upsertJob(job) {
            if (!job || !job.id) return;
            const filtered = (this.modelJobs || []).filter(j => j.id !== job.id);
            const nextList = [job, ...filtered];
            this.knownJobStatus = { ...this.knownJobStatus, [job.id]: job.status };
            this.modelJobs = nextList;
            if (nextList.some(j => j.status === 'running')) {
                this.startJobPolling();
            }
        },
        startJobPolling() {
            if (this.jobPollTimer) return;
            this.jobPollTimer = setInterval(() => this.pollModelJobs(), 700);
        },
        stopJobPolling() {
            if (this.jobPollTimer) {
                clearInterval(this.jobPollTimer);
                this.jobPollTimer = null;
            }
        },
        async pollModelJobs() {
            if (this.pollingJobs) return;
            this.pollingJobs = true;
            try {
                const res = await http.get('/api/dashboard/classification/jobs');
                if (Array.isArray(res.data)) {
                    this.syncJobs(res.data, true);
                }
            } catch (_) {
                // Keep polling silently across transient errors while task is running
            } finally {
                this.pollingJobs = false;
            }
        },
        async cancelModelJob(id) {
            if (!id) return;
            try {
                const res = await http.post(`/api/dashboard/classification/jobs/${encodeURIComponent(id)}/cancel`);
                if (res.data) this.upsertJob(res.data);
                const target = res.data?.target || id;
                this.showToast(this.t('classification.job_cancelled').replace('{target}', target), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async dismissModelJob(id) {
            if (!id) return;
            try {
                await http.delete(`/api/dashboard/classification/jobs/${encodeURIComponent(id)}`);
                this.modelJobs = (this.modelJobs || []).filter(j => j.id !== id);
                const nextMap = { ...this.knownJobStatus };
                delete nextMap[id];
                this.knownJobStatus = nextMap;
                if (this.onnxModal.activeJobId === id) this.onnxModal.activeJobId = '';
                if (this.ollamaPullModal.activeJobId === id) this.ollamaPullModal.activeJobId = '';
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        switchSubtab(tab) {
            const target = ['engine', 'profiles', 'queue'].includes(tab) ? tab : 'engine';
            this.$emit('update:subtab', target);
            this.applySubtab(target);
        },
        applySubtab(tab) {
            this.activeSubtab = tab;
            if (tab === 'queue') {
                this.fetchQueueData();
                this.startQueuePolling();
            } else {
                this.stopQueuePolling();
                if (tab === 'profiles' && this.profiles.length === 0) {
                    this.fetchProfiles();
                } else if (tab === 'engine') {
                    this.fetchEngineData();
                }
            }
        },
        async refreshCurrent() {
            if (this.activeSubtab === 'queue') {
                await this.fetchQueueData();
            } else if (this.activeSubtab === 'profiles') {
                await this.fetchProfiles();
            } else {
                await this.fetchEngineData();
            }
        },
        async loadInitialData() {
            this.loading = true;
            try {
                const tasks = [this.fetchEngineData(false), this.fetchProfiles(false)];
                if (this.activeSubtab === 'queue') {
                    tasks.push(this.fetchQueueData(true));
                }
                await Promise.all(tasks);
                this.initialized = true;
                if (this.activeSubtab === 'queue') {
                    this.startQueuePolling();
                }
            } finally {
                this.loading = false;
            }
        },
        async fetchEngineData(withSpinner = true, preserveForm = false) {
            if (withSpinner) this.loading = true;
            if (!preserveForm) this.hydratingEngine = true;
            try {
                const reqs = [
                    http.get('/api/dashboard/classification/overview'),
                    http.get('/api/dashboard/classification/llm/profiles').catch(() => ({ data: [] }))
                ];
                if (!preserveForm && this.canViewSystem) {
                    reqs.push(http.get('/api/dashboard/system-config').catch(() => ({ data: [] })));
                } else {
                    reqs.push(Promise.resolve({ data: null }));
                }
                const [ovRes, llmRes, sysRes] = await Promise.all(reqs);
                this.overview = ovRes.data || {};
                this.llmProfiles = Array.isArray(llmRes.data) ? llmRes.data : [];
                if (this.overview.queue) this.queueStatus = this.overview.queue;
                if (Array.isArray(this.overview.jobs)) {
                    this.syncJobs(this.overview.jobs, this.initialized);
                }
                if (Array.isArray(sysRes.data)) {
                    const clsFields = sysRes.data
                        .filter(c => c.tab === 'classification')
                        .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0));
                    this.engineConfigs = clsFields;
                    const form = {};
                    clsFields.forEach(c => { form[c.key] = c.value ?? ''; });
                    this.engineForm = form;
                }
                const hasConfiguredOllama = (this.llmProfiles || []).some(
                    p => String(p.protocol || '').toLowerCase() === 'ollama' && String(p.base_url || '').trim() !== ''
                );
                if (this.selectedProvider === 'llm' && hasConfiguredOllama && String(this.engineForm.classification_llm_protocol || 'ollama') !== 'openai') {
                    this.detectOllamaModels(true);
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                if (withSpinner) this.loading = false;
                if (!preserveForm) {
                    this.$nextTick(() => { this.hydratingEngine = false; });
                }
            }
        },
        async fetchLLMProfiles() {
            try {
                const res = await http.get('/api/dashboard/classification/llm/profiles');
                this.llmProfiles = Array.isArray(res.data) ? res.data : [];
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        openAddLLMProfile() {
            this.llmWizard = { show: true, profile: null };
        },
        openEditLLMProfile(profile) {
            this.llmWizard = { show: true, profile: { ...profile } };
        },
        requestDeleteLLMProfile(profile) {
            this.deleteLLMConfirm = {
                show: true,
                id: profile.id,
                name: profile.display_name || profile.model_name
            };
        },
        async performDeleteLLMProfile() {
            const id = this.deleteLLMConfirm.id;
            this.deleteLLMConfirm.show = false;
            if (!id) return;
            try {
                await http.delete(`/api/dashboard/classification/llm/profiles/${id}`);
                this.showToast(this.t('common.deleted_success'), 'success');
                await this.fetchLLMProfiles();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async toggleLLMProfile({ profile, enabled }) {
            try {
                await http.put(`/api/dashboard/classification/llm/profiles/${profile.id}`, {
                    ...profile,
                    enabled
                });
                await this.fetchLLMProfiles();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async moveLLMProfile({ index, delta }) {
            const nextIdx = index + delta;
            if (nextIdx < 0 || nextIdx >= this.llmProfiles.length) return;
            const arr = [...this.llmProfiles];
            const [item] = arr.splice(index, 1);
            arr.splice(nextIdx, 0, item);
            this.llmProfiles = arr;
            try {
                await http.post('/api/dashboard/classification/llm/profiles/reorder', {
                    ids: arr.map(p => p.id)
                });
                await this.fetchLLMProfiles();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async saveEngineSettings() {
            const configs = {};
            this.engineConfigs.forEach(conf => {
                if (!conf.is_editable) return;
                const val = String(this.engineForm[conf.key] ?? '');
                if (conf.is_secret && val === '********') return;
                configs[conf.key] = val;
            });
            this.savingEngine = true;
            this.engineSaveStatus = 'saving';
            try {
                await http.put('/api/dashboard/system-config', { configs });
                this.engineSaveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchEngineData(false, true);
            } catch (err) {
                this.engineSaveStatus = 'error';
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingEngine = false;
            }
        },
        async setDefaultONNXModel(modelName) {
            try {
                await http.put('/api/dashboard/system-config', {
                    configs: { classification_onnx_model: modelName }
                });
                this.engineForm.classification_onnx_model = modelName;
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchEngineData(false, true);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async prepareONNXEnv() {
            this.startingONNXEnv = true;
            try {
                const res = await http.post('/api/dashboard/classification/onnx/prepare-env');
                if (res.data?.job) this.upsertJob(res.data.job);
                this.showToast(this.t('classification.job_started'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.startingONNXEnv = false;
            }
        },
        openONNXDownloadModal() {
            const running = this.onnxDownloadJobs.find(j => j.status === 'running');
            this.onnxModal.activeJobId = running ? running.id : '';
            this.onnxModal.show = true;
        },
        async downloadONNXRepo(repoID) {
            const target = String(repoID || '').trim();
            if (!target) return;
            this.onnxModal.submitting = true;
            try {
                const res = await http.post('/api/dashboard/classification/onnx/models/download', { repo_id: target });
                if (res.data?.job) {
                    this.upsertJob(res.data.job);
                    this.onnxModal.activeJobId = res.data.job.id;
                }
                this.showToast(this.t('classification.job_started'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.onnxModal.submitting = false;
            }
        },
        requestDeleteONNXModel(name) {
            this.deleteONNXConfirm = { show: true, name };
        },
        async performDeleteONNXModel() {
            const name = this.deleteONNXConfirm.name;
            this.deleteONNXConfirm.show = false;
            if (!name) return;
            try {
                await http.delete(`/api/dashboard/classification/onnx/models/${encodeURIComponent(name)}`);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchEngineData(false, true);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        resolveOllamaBaseURL() {
            const configured = (this.llmProfiles || []).find(
                p => String(p.protocol || '').toLowerCase() === 'ollama' && String(p.base_url || '').trim() !== ''
            );
            if (configured) {
                return String(configured.base_url).trim();
            }
            return String(this.engineForm.classification_llm_url || '').trim();
        },
        async detectOllamaModels(silent = false) {
            const configured = (this.llmProfiles || []).find(
                p => String(p.protocol || '').toLowerCase() === 'ollama' && String(p.base_url || '').trim() !== ''
            );
            const url = this.resolveOllamaBaseURL();
            if (silent && (!configured || !url)) {
                return;
            }
            this.detectingOllama = true;
            try {
                const res = await http.get('/api/dashboard/classification/llm/ollama/models', {
                    params: url ? { url } : {}
                });
                this.ollamaModels = Array.isArray(res.data) ? res.data : [];
            } catch (err) {
                if (!silent) this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.detectingOllama = false;
            }
        },
        openOllamaPullWithPreset(modelName) {
            const target = modelName || String(this.engineForm.classification_llm_model || this.overview.llm_presets?.[0] || 'qwen3.5:0.8b');
            const matchRunning = this.ollamaPullJobs.find(j => j.target === target && j.status === 'running');
            this.ollamaPullModal = {
                show: true,
                url: this.resolveOllamaBaseURL() || 'http://127.0.0.1:11434',
                model: target,
                submitting: false,
                activeJobId: matchRunning ? matchRunning.id : ''
            };
        },
        async pullOllamaModel(payload) {
            const model = String(payload?.model || '').trim();
            if (!model) return;
            this.ollamaPullModal.submitting = true;
            try {
                const res = await http.post('/api/dashboard/classification/llm/ollama/pull', {
                    url: String(payload?.url || '').trim(),
                    model
                });
                if (res.data?.job) {
                    this.upsertJob(res.data.job);
                    this.ollamaPullModal.activeJobId = res.data.job.id;
                }
                this.showToast(this.t('classification.job_started'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.ollamaPullModal.submitting = false;
            }
        },
        async fetchProfiles(withSpinner = true) {
            if (withSpinner) this.loading = true;
            try {
                const res = await http.get('/api/dashboard/classification/profiles');
                this.profiles = Array.isArray(res.data) ? res.data : [];
                if (this.profiles.length > 0) {
                    const currentId = this.profileDraft?.id;
                    const found = (currentId && this.profiles.find(p => p.id === currentId)) || this.profiles[0];
                    this.profileDraft = cloneProfileForDraft(found);
                } else {
                    this.profileDraft = null;
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                if (withSpinner) this.loading = false;
            }
        },
        selectProfile(p) {
            this.profileDraft = cloneProfileForDraft(p);
        },
        openCreateProfileModal() {
            this.createProfileModal = { show: true, name: '', description: '', is_default: false };
        },
        async createProfile() {
            const name = String(this.createProfileModal.name || '').trim();
            if (!name) {
                this.showToast(this.t('classification.profile_name_required'), 'warning');
                return;
            }
            this.creatingProfile = true;
            try {
                const res = await http.post('/api/dashboard/classification/profiles', {
                    name,
                    description: String(this.createProfileModal.description || '').trim(),
                    is_default: Boolean(this.createProfileModal.is_default),
                    groups: []
                });
                this.createProfileModal.show = false;
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchProfiles(false);
                if (res.data) this.profileDraft = cloneProfileForDraft(res.data);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.creatingProfile = false;
            }
        },
        async saveActiveProfile() {
            if (!this.profileDraft) return;
            const payload = serializeDraftToSaveInput(this.profileDraft);
            if (!payload.name) {
                this.showToast(this.t('classification.profile_name_required'), 'warning');
                return;
            }
            this.savingProfile = true;
            try {
                const res = await http.put(`/api/dashboard/classification/profiles/${this.profileDraft.id}`, payload);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchProfiles(false);
                if (res.data) this.profileDraft = cloneProfileForDraft(res.data);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingProfile = false;
            }
        },
        async loadProfileTemplate(locale) {
            if (!this.profileDraft) return;
            this.loadingTemplate = true;
            try {
                const targetLocale = String(locale || this.currentLocale || 'zh_CN').trim();
                const res = await http.post(`/api/dashboard/classification/profiles/${this.profileDraft.id}/load-default`, { locale: targetLocale });
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchProfiles(false);
                if (res.data) this.profileDraft = cloneProfileForDraft(res.data);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loadingTemplate = false;
            }
        },
        async deleteSelectedProfile() {
            this.deleteProfileConfirm = false;
            if (!this.profileDraft) return;
            try {
                await http.delete(`/api/dashboard/classification/profiles/${this.profileDraft.id}`);
                this.showToast(this.t('common.saved_success'), 'success');
                this.profileDraft = null;
                await this.fetchProfiles(false);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async fetchQueueData(silent = false) {
            if (!silent && !this.initialized) this.loading = true;
            try {
                const [statusRes, tasksRes] = await Promise.all([
                    http.get('/api/dashboard/classification/queue/status'),
                    http.get('/api/dashboard/classification/queue/tasks', {
                        params: {
                            page: this.queuePage,
                            page_size: this.queuePageSize,
                            status: this.queueFilter
                        }
                    })
                ]);
                if (statusRes.data) this.queueStatus = statusRes.data;
                const data = tasksRes.data || {};
                this.queueTasks = Array.isArray(data.items) ? data.items : [];
                this.queueTotal = Number(data.total) || 0;
            } catch (err) {
                if (!silent) this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                if (!silent && !this.initialized) this.loading = false;
            }
        },
        startQueuePolling() {
            this.stopQueuePolling();
            this.queueTimer = setInterval(() => {
                if (this.activeSubtab === 'queue') this.fetchQueueData(true);
            }, 4000);
        },
        stopQueuePolling() {
            if (this.queueTimer) {
                clearInterval(this.queueTimer);
                this.queueTimer = null;
            }
        },
        changeQueueFilter(filter) {
            this.queueFilter = filter;
            this.queuePage = 1;
            this.fetchQueueData();
        },
        changeQueuePage(page) {
            this.queuePage = page;
            this.fetchQueueData();
        },
        async togglePauseQueue() {
            this.queueBusy = true;
            try {
                const ep = this.queueStatus.paused ? 'resume' : 'pause';
                await http.post(`/api/dashboard/classification/queue/${ep}`);
                await this.fetchQueueData(true);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.queueBusy = false;
            }
        },
        async enqueueUntagged() {
            this.queueBusy = true;
            try {
                const res = await http.post('/api/dashboard/classification/queue/enqueue-untagged', { limit: 500 });
                const added = res.data?.added ?? 0;
                this.showToast(this.t('classification.queue_enqueued').replace('{count}', String(added)), 'success');
                await this.fetchQueueData(true);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.queueBusy = false;
            }
        },
        async queueBulkAction(action) {
            this.queueBusy = true;
            try {
                await http.post(`/api/dashboard/classification/queue/${action}`);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.fetchQueueData(true);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.queueBusy = false;
            }
        },
        async cancelTask(id) {
            try {
                await http.post(`/api/dashboard/classification/queue/tasks/${id}/cancel`);
                await this.fetchQueueData(true);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async retryTask(id) {
            try {
                await http.post(`/api/dashboard/classification/queue/tasks/${id}/retry`);
                await this.fetchQueueData(true);
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async openTaskDetail(id) {
            if (!id) return;
            this.taskDetailModal = { show: true, loading: true, task: null };
            try {
                const res = await http.get(`/api/dashboard/classification/queue/tasks/${id}`);
                this.taskDetailModal.task = res.data || null;
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
                this.taskDetailModal.show = false;
            } finally {
                this.taskDetailModal.loading = false;
            }
        },
        closeTaskDetail() {
            this.taskDetailModal.show = false;
            this.taskDetailModal.task = null;
        },
        async retryFromDetailModal(id) {
            await this.retryTask(id);
            await this.openTaskDetail(id);
        }
    }
};
</script>
