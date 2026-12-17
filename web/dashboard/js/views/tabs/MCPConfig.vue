<template>
    <div class="ui-surface flex flex-col h-full">
        <div class="ui-surface-header flex flex-wrap justify-between items-center gap-3">
            <div class="flex items-center gap-2">
                <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">{{ t('mcp.title') }}</h1>
                <div class="relative group flex items-center">
                    <span class="material-icons text-slate-400 text-[16px] cursor-help hover:text-emerald-500">help_outline</span>
                    <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-72 max-w-[calc(100vw-3rem)] p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 font-normal">
                        {{ t('mcp.subtitle') }}
                    </div>
                </div>
            </div>
            <div class="flex items-center gap-2">
                <span
                    class="px-2.5 py-1 rounded text-xs font-medium border"
                    :class="settings.mcp_enabled
                        ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                        : 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]'"
                >
                    {{ settings.mcp_enabled ? t('mcp.status_active') : t('mcp.status_disabled') }}
                </span>
                <button @click="loadOverview" class="ui-btn-secondary">
                    <span class="material-icons text-[16px]" :class="{ 'animate-spin': loading }">refresh</span>
                    <span>{{ t('common.refresh') }}</span>
                </button>
            </div>
        </div>

        <div class="p-0 sm:p-3 md:p-5 flex-1 overflow-y-auto space-y-5">
            <!-- Card 1: Server Settings & Endpoint -->
            <div class="ui-card">
                <div class="ui-card-header flex-wrap gap-2">
                    <div class="flex items-center gap-2">
                        <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">settings_ethernet</span>
                        <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                            {{ t('config.group.mcp_server') }}
                        </span>
                    </div>
                    <AutoSaveStatus v-if="canEdit" :status="saveStatus" :t="t" />
                </div>

                <div class="p-5 space-y-4">
                    <div class="p-3.5 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-slate-50/70 dark:bg-[#18181c]/80 flex flex-wrap items-center justify-between gap-3">
                        <div class="min-w-0 flex-1">
                            <div class="text-[11px] font-semibold uppercase tracking-wider text-slate-500 dark:text-slate-400 mb-1">
                                {{ t('mcp.endpoint_label') }}
                            </div>
                            <code class="text-xs font-mono text-slate-900 dark:text-slate-100 break-all">{{ fullEndpoint }}</code>
                        </div>
                        <button @click="copyText(fullEndpoint)" class="ui-btn-secondary text-xs py-1.5 px-3">
                            <span class="material-icons text-[15px]">content_copy</span>
                            <span>{{ t('mcp.copy') }}</span>
                        </button>
                    </div>

                    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <label class="flex items-center justify-between p-3.5 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-white dark:bg-[#18181c] cursor-pointer">
                            <div>
                                <div class="text-sm font-medium text-slate-900 dark:text-white">{{ t('config.mcp.enabled.desc') }}</div>
                                <div class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{{ t('config.mcp.enabled.hint') }}</div>
                            </div>
                            <input
                                type="checkbox"
                                v-model="settings.mcp_enabled"
                                :disabled="!canEdit"
                                class="h-4 w-4 rounded border-slate-300 text-[#18a058] focus:ring-emerald-500"
                            >
                        </label>

                        <label class="flex items-center justify-between p-3.5 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-white dark:bg-[#18181c] cursor-pointer">
                            <div>
                                <div class="text-sm font-medium text-slate-900 dark:text-white">{{ t('config.mcp.allow_content.desc') }}</div>
                                <div class="text-xs text-slate-500 dark:text-slate-400 mt-0.5">{{ t('config.mcp.allow_content.hint') }}</div>
                            </div>
                            <input
                                type="checkbox"
                                v-model="settings.mcp_allow_content"
                                :disabled="!canEdit"
                                class="h-4 w-4 rounded border-slate-300 text-[#18a058] focus:ring-emerald-500"
                            >
                        </label>
                    </div>
                </div>
            </div>

            <!-- Card 2: Access Tokens -->
            <div class="ui-card">
                <div class="ui-card-header flex-wrap gap-3">
                    <div class="flex items-center gap-2">
                        <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">vpn_key</span>
                        <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                            {{ t('mcp.tokens_title') }}
                        </span>
                        <div class="relative group flex items-center">
                            <span class="material-icons text-slate-400 text-[15px] cursor-help hover:text-emerald-500">help_outline</span>
                            <div class="absolute left-0 top-full mt-1.5 sm:left-full sm:ml-2 sm:top-1/2 sm:mt-0 sm:-translate-y-1/2 w-64 max-w-[calc(100vw-3rem)] p-2.5 bg-zinc-900 dark:bg-[#222227] text-white text-xs rounded-lg border border-zinc-700 dark:border-white/[0.12] shadow-lg opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-20 font-normal normal-case tracking-normal">
                                {{ t('mcp.tokens_hint') }}
                            </div>
                        </div>
                    </div>

                    <div v-if="canEdit" class="flex flex-wrap items-center gap-2 w-full sm:w-auto">
                        <input
                            v-model.trim="newTokenName"
                            type="text"
                            :placeholder="t('mcp.token_name_placeholder')"
                            @keyup.enter="createToken"
                            class="ui-input text-xs py-1.5 flex-1 sm:w-48 min-w-[140px]"
                        >
                        <button
                            @click="createToken"
                            :disabled="creatingToken"
                            class="ui-btn-primary text-xs py-1.5 px-3 shrink-0"
                        >
                            <span class="material-icons text-[15px]">add</span>
                            <span>{{ t('mcp.create_token') }}</span>
                        </button>
                    </div>
                </div>

                <div class="p-4">
                    <div class="hidden md:block overflow-x-auto border border-slate-200 dark:border-white/[0.09] rounded-lg">
                        <table class="min-w-full divide-y divide-slate-200 dark:divide-white/[0.08] text-sm">
                            <thead class="bg-slate-50 dark:bg-[#18181c]/95 text-[11px] uppercase tracking-wider text-slate-500 dark:text-slate-400">
                                <tr>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('mcp.col_name') }}</th>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('mcp.col_prefix') }}</th>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('common.status') }}</th>
                                    <th class="px-4 py-2.5 text-left font-semibold">{{ t('mcp.col_last_used') }}</th>
                                    <th v-if="canEdit" class="px-4 py-2.5 text-right font-semibold">{{ t('common.actions') }}</th>
                                </tr>
                            </thead>
                            <tbody class="divide-y divide-slate-200 dark:divide-white/[0.08] bg-white dark:bg-[#18181c]">
                                <tr v-if="tokens.length === 0">
                                    <td :colspan="canEdit ? 5 : 4" class="px-4 py-6 text-center text-xs text-slate-400">
                                        {{ t('mcp.tokens_empty') }}
                                    </td>
                                </tr>
                                <tr v-for="tok in tokens" :key="tok.id" class="hover:bg-slate-50/70 dark:hover:bg-[#28282e]/40">
                                    <td class="px-4 py-2.5 text-xs font-medium text-slate-900 dark:text-white">
                                        <div v-if="renamingId === tok.id" class="flex items-center gap-1.5">
                                            <input
                                                v-model.trim="renameDraft"
                                                type="text"
                                                :placeholder="t('mcp.rename_placeholder')"
                                                @keyup.enter="submitRename(tok)"
                                                class="ui-input text-xs py-1 px-2 w-40"
                                            >
                                            <button @click="submitRename(tok)" class="ui-btn-primary text-[11px] py-1 px-2">{{ t('common.save') }}</button>
                                            <button @click="renamingId = 0" class="ui-btn-secondary text-[11px] py-1 px-2">{{ t('common.cancel') }}</button>
                                        </div>
                                        <span v-else>{{ tok.name }}</span>
                                    </td>
                                    <td class="px-4 py-2.5 text-xs font-mono text-slate-600 dark:text-slate-300">
                                        <div class="flex items-center gap-2">
                                            <span class="break-all">{{ revealedIds[tok.id] && tok.raw_token ? tok.raw_token : (tok.token_prefix + '...') }}</span>
                                            <button
                                                v-if="tok.raw_token"
                                                @click="toggleReveal(tok.id)"
                                                class="text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 p-0.5 rounded inline-flex items-center"
                                                :title="revealedIds[tok.id] ? t('mcp.hide_token') : t('mcp.show_token')"
                                            >
                                                <span class="material-icons text-[15px]">{{ revealedIds[tok.id] ? 'visibility_off' : 'visibility' }}</span>
                                            </button>
                                            <button
                                                v-if="tok.raw_token"
                                                @click="copyText(tok.raw_token)"
                                                class="text-slate-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] p-0.5 rounded inline-flex items-center"
                                                :title="t('mcp.copy')"
                                            >
                                                <span class="material-icons text-[15px]">content_copy</span>
                                            </button>
                                        </div>
                                    </td>
                                    <td class="px-4 py-2.5">
                                        <span
                                            class="px-2 py-0.5 text-[11px] font-medium rounded border"
                                            :class="tok.is_enabled
                                                ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                                : 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]'"
                                        >
                                            {{ tok.is_enabled ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                                        </span>
                                    </td>
                                    <td class="px-4 py-2.5 text-xs font-mono text-slate-500 dark:text-slate-400">
                                        {{ tok.last_used_at ? formatDate(tok.last_used_at) : t('mcp.never_used') }}
                                    </td>
                                    <td v-if="canEdit" class="px-4 py-2.5 text-right whitespace-nowrap space-x-2">
                                        <button
                                            @click="startRename(tok)"
                                            class="ui-btn-secondary text-xs py-1 px-2.5"
                                            :title="t('mcp.rename_token')"
                                        >
                                            {{ t('common.edit') }}
                                        </button>
                                        <button
                                            @click="toggleToken(tok)"
                                            class="ui-btn-secondary text-xs py-1 px-2.5"
                                        >
                                            {{ tok.is_enabled ? t('mcp.disable_token') : t('mcp.enable_token') }}
                                        </button>
                                        <button
                                            @click="deleteToken(tok)"
                                            class="text-rose-600 hover:text-rose-700 dark:text-rose-400 p-1 rounded hover:bg-rose-50 dark:hover:bg-rose-950/40 inline-flex items-center"
                                            :title="t('common.delete')"
                                        >
                                            <span class="material-icons text-[16px]">delete_outline</span>
                                        </button>
                                    </td>
                                </tr>
                            </tbody>
                        </table>
                    </div>

                    <div class="md:hidden space-y-2.5">
                        <div v-if="tokens.length === 0" class="py-6 text-center text-xs text-slate-400">
                            {{ t('mcp.tokens_empty') }}
                        </div>
                        <div
                            v-for="tok in tokens"
                            :key="'mt-' + tok.id"
                            class="p-3 rounded-lg border border-slate-200 dark:border-white/[0.09] space-y-2 text-xs"
                        >
                            <div class="flex items-start justify-between gap-2">
                                <div v-if="renamingId === tok.id" class="flex flex-wrap items-center gap-1.5 flex-1">
                                    <input
                                        v-model.trim="renameDraft"
                                        type="text"
                                        :placeholder="t('mcp.rename_placeholder')"
                                        @keyup.enter="submitRename(tok)"
                                        class="ui-input text-xs py-1 px-2 flex-1 min-w-[120px]"
                                    >
                                    <button @click="submitRename(tok)" class="ui-btn-primary text-[11px] py-1 px-2">{{ t('common.save') }}</button>
                                    <button @click="renamingId = 0" class="ui-btn-secondary text-[11px] py-1 px-2">{{ t('common.cancel') }}</button>
                                </div>
                                <span v-else class="font-semibold text-slate-900 dark:text-white break-words">{{ tok.name }}</span>
                                <span
                                    class="px-2 py-0.5 text-[10px] font-medium rounded border shrink-0"
                                    :class="tok.is_enabled
                                        ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                        : 'bg-slate-100 text-slate-500 border-slate-200 dark:bg-[#28282e] dark:text-slate-400 dark:border-white/[0.12]'"
                                >
                                    {{ tok.is_enabled ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                                </span>
                            </div>

                            <div class="flex items-center gap-2 font-mono text-slate-600 dark:text-slate-300">
                                <span class="break-all">{{ revealedIds[tok.id] && tok.raw_token ? tok.raw_token : (tok.token_prefix + '...') }}</span>
                                <button
                                    v-if="tok.raw_token"
                                    @click="toggleReveal(tok.id)"
                                    class="text-slate-400 hover:text-slate-700 dark:hover:text-slate-200 p-0.5"
                                >
                                    <span class="material-icons text-[15px]">{{ revealedIds[tok.id] ? 'visibility_off' : 'visibility' }}</span>
                                </button>
                                <button
                                    v-if="tok.raw_token"
                                    @click="copyText(tok.raw_token)"
                                    class="text-slate-400 hover:text-[#18a058] p-0.5"
                                >
                                    <span class="material-icons text-[15px]">content_copy</span>
                                </button>
                            </div>

                            <div class="flex flex-wrap items-center justify-between gap-2 pt-1.5 border-t border-slate-100 dark:border-white/[0.06]">
                                <span class="text-[11px] font-mono text-slate-400">{{ tok.last_used_at ? formatDate(tok.last_used_at) : t('mcp.never_used') }}</span>
                                <div v-if="canEdit" class="flex items-center gap-1.5">
                                    <button @click="startRename(tok)" class="ui-btn-secondary text-[11px] py-1 px-2">{{ t('common.edit') }}</button>
                                    <button @click="toggleToken(tok)" class="ui-btn-secondary text-[11px] py-1 px-2">
                                        {{ tok.is_enabled ? t('mcp.disable_token') : t('mcp.enable_token') }}
                                    </button>
                                    <button @click="deleteToken(tok)" class="text-rose-600 dark:text-rose-400 p-1">
                                        <span class="material-icons text-[16px]">delete_outline</span>
                                    </button>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Card 3: Client Integration & Exposed Tools -->
            <div class="ui-card">
                <div class="ui-card-header flex-wrap gap-2">
                    <div class="flex items-center gap-2">
                        <span class="material-icons text-slate-500 dark:text-slate-400 text-[18px]">integration_instructions</span>
                        <span class="text-xs font-semibold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                            {{ t('mcp.integration_title') }}
                        </span>
                    </div>
                    <button @click="copyText(clientSnippet)" class="ui-btn-secondary text-xs py-1 px-2.5">
                        <span class="material-icons text-[14px]">content_copy</span>
                        <span>{{ t('mcp.copy_snippet') }}</span>
                    </button>
                </div>

                <div class="p-5 grid grid-cols-1 lg:grid-cols-2 gap-5">
                    <div>
                        <div class="text-xs font-semibold text-slate-700 dark:text-slate-300 mb-2">{{ t('mcp.snippet_label') }}</div>
                        <pre class="p-3.5 rounded-lg bg-slate-950 text-slate-100 text-[11px] font-mono overflow-x-auto border border-slate-800 leading-relaxed">{{ clientSnippet }}</pre>
                    </div>

                    <div>
                        <div class="text-xs font-semibold text-slate-700 dark:text-slate-300 mb-2">{{ t('mcp.tools_label') }}</div>
                        <div class="space-y-2">
                            <div
                                v-for="tool in tools"
                                :key="tool.name"
                                class="p-3 rounded-lg border border-slate-200 dark:border-white/[0.09] bg-slate-50/60 dark:bg-[#18181c]/60"
                            >
                                <div class="text-xs font-mono font-semibold text-[#18a058] dark:text-[#63e2b7]">{{ tool.name }}</div>
                                <div class="text-xs text-slate-600 dark:text-slate-400 mt-1">{{ tool.description }}</div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>

        <!-- One-time Created Token Modal -->
        <transition name="modal-fade">
            <div v-if="createdSecret" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-xs">
                <div class="bg-white dark:bg-[#18181c] border border-slate-200 dark:border-white/[0.09] rounded-xl max-w-lg w-full p-5 shadow-xl space-y-4">
                    <div class="flex items-center justify-between border-b border-slate-200 dark:border-white/[0.09] pb-3">
                        <div class="flex items-center gap-2 text-slate-900 dark:text-white font-semibold text-sm">
                            <span class="material-icons text-emerald-500 text-[20px]">verified_user</span>
                            <span>{{ t('mcp.token_created_title') }}</span>
                        </div>
                        <button @click="createdSecret = ''" class="text-slate-400 hover:text-slate-700 dark:hover:text-slate-200">
                            <span class="material-icons text-[18px]">close</span>
                        </button>
                    </div>
                    <p class="text-xs text-amber-700 dark:text-amber-300 bg-amber-50 dark:bg-amber-950/40 border border-amber-200 dark:border-amber-900 rounded-lg p-3">
                        {{ t('mcp.token_created_warning') }}
                    </p>
                    <div class="flex items-center gap-2">
                        <code class="flex-1 p-2.5 rounded-md bg-slate-100 dark:bg-[#101014] border border-slate-200 dark:border-white/[0.09] text-xs font-mono text-slate-900 dark:text-white break-all">
                            {{ createdSecret }}
                        </code>
                        <button @click="copyText(createdSecret)" class="ui-btn-primary text-xs py-2 px-3">
                            <span class="material-icons text-[15px]">content_copy</span>
                            <span>{{ t('mcp.copy') }}</span>
                        </button>
                    </div>
                </div>
            </div>
        </transition>
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import AutoSaveStatus from '../../components/AutoSaveStatus.vue';

export default {
    components: { AutoSaveStatus },
    props: ['t', 'currentUser'],
    inject: ['showToast'],
    data() {
        return {
            loading: false,
            hydrating: false,
            saving: false,
            saveStatus: 'idle',
            saveTimer: null,
            creatingToken: false,
            newTokenName: '',
            createdSecret: '',
            renamingId: 0,
            renameDraft: '',
            revealedIds: {},
            baseUrl: '',
            endpoint: '/mcp',
            settings: {
                mcp_enabled: true,
                mcp_allow_content: true
            },
            tools: [],
            tokens: []
        };
    },
    computed: {
        canEdit() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('mcp.edit');
        },
        fullEndpoint() {
            const origin = this.baseUrl || (typeof window !== 'undefined' ? window.location.origin : '');
            return origin.replace(/\/+$/, '') + this.endpoint;
        },
        clientSnippet() {
            return JSON.stringify({
                mcpServers: {
                    utopia_daily: {
                        type: 'streamable-http',
                        url: this.fullEndpoint,
                        headers: {
                            Authorization: 'Bearer YOUR_MCP_TOKEN'
                        }
                    }
                }
            }, null, 2);
        }
    },
    watch: {
        settings: {
            deep: true,
            handler() {
                if (this.hydrating || !this.canEdit) return;
                clearTimeout(this.saveTimer);
                this.saveStatus = 'saving';
                this.saveTimer = setTimeout(() => this.saveSettings(), 400);
            }
        }
    },
    mounted() {
        this.loadOverview();
    },
    beforeUnmount() {
        clearTimeout(this.saveTimer);
    },
    methods: {
        async loadOverview() {
            this.loading = true;
            this.hydrating = true;
            try {
                const res = await http.get('/api/dashboard/mcp');
                const data = res.data || {};
                this.endpoint = data.endpoint || '/mcp';
                this.baseUrl = data.base_url || '';
                if (data.settings) {
                    this.settings = { ...this.settings, ...data.settings };
                }
                this.tools = Array.isArray(data.tools) ? data.tools : [];
                this.tokens = Array.isArray(data.tokens) ? data.tokens : [];
            } catch (e) {
                this.showToast(formatAPIError(e, this.t), 'error');
            } finally {
                this.loading = false;
                this.$nextTick(() => { this.hydrating = false; });
            }
        },
        async saveSettings() {
            this.saving = true;
            this.saveStatus = 'saving';
            try {
                await http.post('/api/dashboard/mcp/settings', this.settings);
                this.saveStatus = 'saved';
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (e) {
                this.saveStatus = 'error';
                this.showToast(formatAPIError(e, this.t), 'error');
            } finally {
                this.saving = false;
            }
        },
        async createToken() {
            this.creatingToken = true;
            try {
                const res = await http.post('/api/dashboard/mcp/tokens', { name: this.newTokenName || 'OpenClaw' });
                const data = res.data || {};
                this.newTokenName = '';
                this.createdSecret = data.raw_secret || '';
                await this.loadOverview();
            } catch (e) {
                this.showToast(formatAPIError(e, this.t), 'error');
            } finally {
                this.creatingToken = false;
            }
        },
        async toggleToken(tok) {
            try {
                await http.post(`/api/dashboard/mcp/tokens/${tok.id}/toggle`, { is_enabled: !tok.is_enabled });
                tok.is_enabled = !tok.is_enabled;
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (e) {
                this.showToast(formatAPIError(e, this.t), 'error');
            }
        },
        toggleReveal(id) {
            this.revealedIds = { ...this.revealedIds, [id]: !this.revealedIds[id] };
        },
        startRename(tok) {
            this.renamingId = tok.id;
            this.renameDraft = tok.name || '';
        },
        async submitRename(tok) {
            const clean = (this.renameDraft || '').trim();
            if (!clean) return;
            try {
                await http.put(`/api/dashboard/mcp/tokens/${tok.id}`, { name: clean });
                tok.name = clean;
                this.renamingId = 0;
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (e) {
                this.showToast(formatAPIError(e, this.t), 'error');
            }
        },
        async deleteToken(tok) {
            try {
                await http.delete(`/api/dashboard/mcp/tokens/${tok.id}`);
                this.tokens = this.tokens.filter(x => x.id !== tok.id);
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (e) {
                this.showToast(formatAPIError(e, this.t), 'error');
            }
        },
        async copyText(txt) {
            try {
                await navigator.clipboard.writeText(txt);
                this.showToast(this.t('mcp.copied'), 'success');
            } catch {
                this.showToast(txt, 'info');
            }
        },
        formatDate(v) {
            if (!v) return '';
            const d = new Date(v);
            return Number.isNaN(d.getTime()) ? String(v) : d.toLocaleString();
        }
    }
};
</script>
