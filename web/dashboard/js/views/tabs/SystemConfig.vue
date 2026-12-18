<template>
    <div class="space-y-6">
        <div class="flex flex-wrap justify-between items-center gap-3">
            <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">
                {{ t('menu.system_config') }}
            </h1>
            <n-button secondary size="small" :loading="loading" @click="fetchSystemConfigs">
                <template #icon>
                    <span class="material-icons-outlined text-[16px]">refresh</span>
                </template>
                {{ t('common.refresh') }}
            </n-button>
        </div>

        <n-tabs type="line" :value="currentTab" @update:value="switchTab">
            <n-tab
                v-for="tab in sortedTabs"
                :key="tab"
                :name="tab"
                :tab="t('config.tab.' + tab, tab)"
            />
        </n-tabs>

        <div v-if="loading" class="py-16 flex flex-col items-center justify-center gap-3 text-zinc-500 dark:text-zinc-400">
            <n-spin size="medium" />
            <p class="text-xs">{{ t('common.loading') }}</p>
        </div>

        <div v-else class="space-y-6">
            <n-empty v-if="Object.keys(currentTabGroups).length === 0" :description="t('common.no_data')" class="py-12" />

            <n-card
                v-for="(items, group) in currentTabGroups"
                :key="group"
                :bordered="true"
                class="max-w-4xl"
            >
                <template #header>
                    <span class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                        {{ t('config.group.' + group, group) }}
                    </span>
                </template>
                <template #header-extra>
                    <AutoSaveStatus
                        v-if="canEdit && groupHasEditable(items)"
                        :status="groupSaveState[group] || 'idle'"
                        :t="t"
                    />
                </template>

                <div class="space-y-5">
                    <div
                        v-for="conf in items"
                        :key="conf.key"
                        class="grid grid-cols-1 sm:grid-cols-[190px_minmax(0,440px)] sm:items-center gap-2 sm:gap-6"
                    >
                        <label class="text-sm text-zinc-600 dark:text-zinc-300 font-normal">
                            {{ t(conf.description, conf.key) }}
                        </label>

                        <div class="space-y-2.5">
                            <div class="flex items-center gap-2.5">
                                <div class="flex-1 min-w-0">
                                    <n-select
                                        v-if="conf.type === 'select'"
                                        :value="conf.value"
                                        :filterable="conf.key === 'timezone'"
                                        :consistent-menu-width="false"
                                        @update:value="val => onFieldChange(group, items, conf, val, 150)"
                                        :options="formatOptions(conf.options)"
                                        :disabled="!conf.is_editable || !canEdit"
                                    />

                                    <n-switch
                                        v-else-if="conf.type === 'boolean'"
                                        :value="conf.value === 'true'"
                                        @update:value="val => onFieldChange(group, items, conf, val ? 'true' : 'false', 150)"
                                        :disabled="!conf.is_editable || !canEdit"
                                    />

                                    <n-input-number
                                        v-else-if="conf.type === 'int'"
                                        :value="Number(conf.value || 0)"
                                        @update:value="val => onFieldChange(group, items, conf, String(val ?? 0), 450)"
                                        :disabled="!conf.is_editable || !canEdit"
                                        class="w-full sm:w-44"
                                    />

                                    <n-input
                                        v-else-if="conf.type === 'password' || conf.is_secret"
                                        type="password"
                                        show-password-on="click"
                                        :value="conf.value"
                                        @update:value="val => onFieldChange(group, items, conf, val, 450)"
                                        :disabled="!conf.is_editable || !canEdit"
                                    />

                                    <n-input
                                        v-else
                                        :value="conf.value"
                                        @update:value="val => onFieldChange(group, items, conf, val, 450)"
                                        :disabled="!conf.is_editable || !canEdit"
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

                            <div
                                v-if="conf.key === 'system_version'"
                                class="flex flex-wrap items-center gap-3 text-xs pt-0.5"
                            >
                                <n-button size="small" secondary :loading="checkingUpdate" @click="checkUpdate">
                                    <template #icon>
                                        <span class="material-icons-outlined text-[15px]">system_update_alt</span>
                                    </template>
                                    {{ checkingUpdate ? t('dashboard.checking_update') : t('dashboard.check_update') }}
                                </n-button>
                                <label class="inline-flex items-center gap-1.5 text-zinc-500 dark:text-zinc-400 cursor-pointer select-none">
                                    <n-switch v-model:value="includePrerelease" size="small" />
                                    <span>{{ t('dashboard.include_prerelease') }}</span>
                                </label>
                                <template v-if="updateResult">
                                    <span
                                        v-if="updateResult.has_update"
                                        class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded bg-amber-50 text-amber-700 border border-amber-200 dark:bg-amber-950/40 dark:text-amber-300 dark:border-amber-900 font-medium"
                                    >
                                        <span>{{ t('dashboard.update_available') }}: v{{ updateResult.latest_version }}</span>
                                        <span v-if="updateResult.is_prerelease" class="uppercase text-[10px]">{{ t('dashboard.prerelease_badge') }}</span>
                                    </span>
                                    <span v-else class="text-[#18a058] dark:text-[#63e2b7] font-medium">
                                        {{ t('dashboard.up_to_date') }}
                                    </span>
                                    <a
                                        v-if="updateResult.release_url"
                                        :href="updateResult.release_url"
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        class="text-[#18a058] dark:text-[#63e2b7] hover:underline inline-flex items-center gap-0.5"
                                    >
                                        <span>{{ t('dashboard.view_release') }}</span>
                                        <span class="material-icons-outlined text-[13px]">open_in_new</span>
                                    </a>
                                </template>
                            </div>
                        </div>
                    </div>
                </div>
            </n-card>

            <n-card v-if="currentTab === 'system'" :bordered="true" class="max-w-4xl">
                <template #header>
                    <div class="flex items-center gap-2">
                        <span class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                            {{ t('config.proxy.section_title') }}
                        </span>
                        <n-tooltip trigger="hover" placement="right">
                            <template #trigger>
                                <span class="material-icons-outlined text-zinc-400 hover:text-[#18a058] dark:hover:text-[#63e2b7] text-[16px] cursor-help">info</span>
                            </template>
                            <div class="max-w-xs text-xs">{{ t('config.proxy.section_hint') }}</div>
                        </n-tooltip>
                    </div>
                </template>
                <template #header-extra>
                    <n-button v-if="canEdit" type="primary" size="small" @click="openProxyModal()">
                        <template #icon>
                            <span class="material-icons-outlined text-[16px]">add</span>
                        </template>
                        {{ t('config.proxy.add_btn') }}
                    </n-button>
                </template>

                <div v-if="proxies.length === 0" class="py-6 text-center text-xs text-zinc-400">
                    {{ t('config.proxy.empty') }}
                </div>
                <div v-else class="space-y-2.5">
                    <div
                        v-for="px in proxies"
                        :key="px.id"
                        class="p-3.5 rounded-xl border border-zinc-200 dark:border-white/[0.08] bg-zinc-50/70 dark:bg-[#222227] flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                    >
                        <div class="min-w-0 space-y-1">
                            <div class="flex items-center gap-2 flex-wrap">
                                <span class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">{{ px.name }}</span>
                                <span class="text-[11px] px-1.5 py-0.5 rounded bg-zinc-200/70 dark:bg-[#2c2c34] text-zinc-700 dark:text-zinc-300 font-mono uppercase">
                                    {{ px.protocol }}
                                </span>
                                <span
                                    class="text-[11px] px-2 py-0.5 rounded border font-medium"
                                    :class="px.is_enable
                                        ? 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900'
                                        : 'bg-zinc-100 text-zinc-500 border-zinc-200 dark:bg-[#28282e] dark:text-zinc-400 dark:border-white/[0.1]'"
                                >
                                    {{ px.is_enable ? t('scraper.status.enabled') : t('scraper.status.disabled') }}
                                </span>
                            </div>
                            <div class="text-xs font-mono text-zinc-500 dark:text-zinc-400 break-all">{{ px.proxy_url }}</div>
                            <div v-if="px.description" class="text-xs text-zinc-500 dark:text-zinc-400">{{ px.description }}</div>
                        </div>
                        <div v-if="canEdit" class="flex flex-wrap items-center gap-2 flex-shrink-0">
                            <n-switch
                                :value="px.is_enable"
                                size="small"
                                @update:value="val => toggleProxyEnabled(px, val)"
                            />
                            <n-button size="tiny" secondary :loading="testingProxyId === px.id" @click="testProxyItem(px)">
                                {{ t('config.proxy.test_btn') }}
                            </n-button>
                            <n-button size="tiny" secondary @click="openProxyModal(px)">
                                {{ t('common.edit') }}
                            </n-button>
                            <n-button size="tiny" secondary type="error" @click="requestDeleteProxy(px)">
                                {{ t('common.delete') }}
                            </n-button>
                        </div>
                    </div>
                </div>
            </n-card>

            <n-card v-if="currentTab === 'smtp' && canEdit" :bordered="true" class="max-w-4xl">
                <template #header>
                    <span class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                        {{ t('config.smtp.test_title') }}
                    </span>
                </template>
                <div class="flex flex-col sm:flex-row gap-3 sm:items-center max-w-xl">
                    <n-input
                        v-model:value="testRecipient"
                        type="text"
                        :placeholder="t('config.smtp.test_recipient')"
                        class="flex-1"
                    />
                    <n-button type="primary" :loading="testingSMTP" @click="testSMTP">
                        <template #icon>
                            <span class="material-icons-outlined text-[16px]">mail_outline</span>
                        </template>
                        {{ testingSMTP ? t('common.testing') : t('config.smtp.test_send') }}
                    </n-button>
                </div>
            </n-card>
        </div>

        <n-modal
            :show="proxyModal.show"
            @update:show="proxyModal.show = $event"
            preset="card"
            :title="proxyModal.editing ? t('config.proxy.edit_title') : t('config.proxy.create_title')"
            style="width: 520px; max-width: 94vw"
        >
            <div class="space-y-4">
                <div>
                    <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">{{ t('config.proxy.name') }}</label>
                    <n-input v-model:value="proxyForm.name" />
                </div>
                <div>
                    <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">{{ t('config.proxy.url') }}</label>
                    <n-input v-model:value="proxyForm.proxy_url" placeholder="http://127.0.0.1:7890" class="font-mono" />
                </div>
                <div>
                    <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">{{ t('config.proxy.no_proxy') }}</label>
                    <n-input v-model:value="proxyForm.no_proxy" placeholder="localhost,127.0.0.1,::1" class="font-mono" />
                </div>
                <div>
                    <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-300 mb-1">{{ t('config.proxy.description') }}</label>
                    <n-input v-model:value="proxyForm.description" />
                </div>
                <div class="flex items-center justify-between pt-1">
                    <span class="text-xs font-medium text-zinc-700 dark:text-zinc-300">{{ t('config.proxy.enabled') }}</span>
                    <n-switch v-model:value="proxyForm.is_enable" />
                </div>
            </div>
            <template #footer>
                <div class="flex items-center justify-between gap-2">
                    <n-button secondary :loading="testingModalProxy" @click="testModalProxy">
                        {{ t('config.proxy.test_btn') }}
                    </n-button>
                    <div class="flex items-center gap-2">
                        <n-button @click="proxyModal.show = false">{{ t('common.cancel') }}</n-button>
                        <n-button type="primary" :loading="savingProxy" @click="saveProxy">{{ t('common.save') }}</n-button>
                    </div>
                </div>
            </template>
        </n-modal>

        <ConfirmModal
            :show="proxyDeleteConfirm.show"
            :title="t('common.delete')"
            :message="t('config.proxy.delete_confirm').replace('{name}', proxyDeleteConfirm.proxy?.name || '')"
            :t="t"
            @confirm="confirmDeleteProxy"
            @cancel="proxyDeleteConfirm.show = false"
        />
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import AutoSaveStatus from '../../components/AutoSaveStatus.vue';
import ConfirmModal from '../../components/ConfirmModal.vue';

const TAB_ORDER = ['system', 'security', 'smtp'];

export default {
    components: { AutoSaveStatus, ConfirmModal },
    props: ['t', 'currentUser', 'subtab'],
    emits: ['navigate-tab', 'update:subtab'],
    inject: ['showToast'],
    data() {
        return {
            configs: [],
            originalValues: {},
            loading: false,
            savingGroup: '',
            groupSaveState: {},
            groupTimers: {},
            currentTab: String(this.subtab || 'system').trim() || 'system',
            testRecipient: '',
            testingSMTP: false,
            includePrerelease: false,
            checkingUpdate: false,
            updateResult: null,
            proxies: [],
            proxyModal: { show: false, editing: null },
            proxyForm: { name: '', proxy_url: '', no_proxy: 'localhost,127.0.0.1,::1', description: '', is_enable: true },
            savingProxy: false,
            testingProxyId: 0,
            testingModalProxy: false,
            proxyDeleteConfirm: { show: false, proxy: null }
        };
    },
    watch: {
        subtab(next) {
            const target = String(next || '').trim() || 'system';
            if (target !== this.currentTab && (this.sortedTabs.length === 0 || this.sortedTabs.includes(target))) {
                this.currentTab = target;
            }
        }
    },
    computed: {
        canEdit() {
            const perms = this.currentUser?.permissions || [];
            return this.currentUser?.role_name === 'admin' || perms.includes('system.config.edit');
        },
        sortedTabs() {
            const found = Array.from(new Set(this.configs.map(c => c.tab).filter(t => t && t !== 'classification')));
            return TAB_ORDER.filter(t => found.includes(t)).concat(found.filter(t => !TAB_ORDER.includes(t)));
        },
        currentTabGroups() {
            const groups = {};
            const filtered = this.configs
                .filter(c => c.tab === this.currentTab)
                .slice()
                .sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0));

            filtered.forEach(item => {
                const grp = item.group || 'basic';
                if (!groups[grp]) groups[grp] = [];
                groups[grp].push(item);
            });
            return groups;
        }
    },
    mounted() {
        this.fetchSystemConfigs();
    },
    beforeUnmount() {
        Object.values(this.groupTimers).forEach(tm => clearTimeout(tm));
    },
    methods: {
        onFieldChange(group, items, conf, val, delayMs = 450) {
            conf.value = val;
            if (!this.canEdit || !conf.is_editable) return;
            if (this.groupTimers[group]) {
                clearTimeout(this.groupTimers[group]);
            }
            this.groupSaveState = { ...this.groupSaveState, [group]: 'saving' };
            this.groupTimers[group] = setTimeout(() => {
                delete this.groupTimers[group];
                this.saveGroup(group, items);
            }, delayMs);
        },
        switchTab(tab) {
            this.currentTab = tab;
            this.$emit('update:subtab', tab);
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
        },
        groupHasEditable(items) {
            return Array.isArray(items) && items.some(i => i.is_editable);
        },
        async fetchSystemConfigs() {
            this.loading = true;
            try {
                const [cfgRes, proxyRes] = await Promise.all([
                    http.get('/api/dashboard/system-config'),
                    http.get('/api/dashboard/system-config/proxies').catch(() => ({ data: [] }))
                ]);
                this.proxies = Array.isArray(proxyRes?.data) ? proxyRes.data : [];
                this.configs = (cfgRes.data || [])
                    .filter(item => item.tab !== 'classification')
                    .map(item => ({
                        ...item,
                        value: item.value ?? ''
                    }));
                const snap = {};
                this.configs.forEach(item => {
                    snap[item.key] = item.value;
                });
                this.originalValues = snap;
                if (this.sortedTabs.length > 0 && !this.sortedTabs.includes(this.currentTab)) {
                    this.currentTab = this.sortedTabs[0];
                    this.$emit('update:subtab', { subtab: this.currentTab, replace: true });
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loading = false;
            }
        },
        async saveGroup(group, items) {
            const payload = {};
            (items || []).forEach(conf => {
                if (!conf.is_editable) return;
                const val = String(conf.value ?? '');
                if (conf.is_secret && val === '********') return;
                payload[conf.key] = val;
            });
            this.savingGroup = group;
            try {
                await http.put('/api/dashboard/system-config', { configs: payload });
                Object.keys(payload).forEach(k => {
                    this.originalValues[k] = payload[k];
                });
                if (Object.prototype.hasOwnProperty.call(payload, 'server_name')) {
                    window.dispatchEvent(new CustomEvent('server-name-updated', { detail: payload.server_name }));
                }
                this.groupSaveState = { ...this.groupSaveState, [group]: 'saved' };
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.groupSaveState = { ...this.groupSaveState, [group]: 'error' };
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingGroup = '';
            }
        },
        async testSMTP() {
            this.testingSMTP = true;
            try {
                const smtpVal = key => {
                    const item = this.configs.find(c => c.key === key);
                    return item ? String(item.value ?? '') : '';
                };
                await http.post('/api/dashboard/system-config/smtp/test', {
                    recipient: this.testRecipient.trim(),
                    smtp_host: smtpVal('smtp_host'),
                    smtp_port: smtpVal('smtp_port'),
                    smtp_encryption: smtpVal('smtp_encryption'),
                    smtp_user: smtpVal('smtp_user'),
                    smtp_password: smtpVal('smtp_password'),
                    smtp_from: smtpVal('smtp_from'),
                    smtp_from_name: smtpVal('smtp_from_name')
                });
                this.showToast(this.t('config.smtp.test_success'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.testingSMTP = false;
            }
        },
        async checkUpdate() {
            this.checkingUpdate = true;
            try {
                const res = await http.get('/api/dashboard/system-config/check-update', {
                    params: { include_prerelease: this.includePrerelease ? 'true' : 'false' }
                });
                this.updateResult = res.data || null;
            } catch (err) {
                this.showToast(formatAPIError(err, this.t) || this.t('dashboard.check_update_failed'), 'error');
            } finally {
                this.checkingUpdate = false;
            }
        },
        openProxyModal(px = null) {
            this.proxyModal = { show: true, editing: px };
            if (px) {
                this.proxyForm = {
                    name: px.name || '',
                    proxy_url: px.proxy_url || '',
                    no_proxy: px.no_proxy || 'localhost,127.0.0.1,::1',
                    description: px.description || '',
                    is_enable: Boolean(px.is_enable)
                };
            } else {
                this.proxyForm = {
                    name: '',
                    proxy_url: '',
                    no_proxy: 'localhost,127.0.0.1,::1',
                    description: '',
                    is_enable: true
                };
            }
        },
        async refreshProxyDrivenConfigs() {
            try {
                const cfgRes = await http.get('/api/dashboard/system-config');
                const fresh = (cfgRes.data || []).find(item => item.key === 'global_proxy_id');
                if (!fresh) return;
                this.configs = this.configs.map(item => (
                    item.key === 'global_proxy_id'
                        ? { ...item, options: fresh.options || [], value: fresh.value ?? '0' }
                        : item
                ));
                this.originalValues.global_proxy_id = fresh.value ?? '0';
            } catch (_) {
                // ignore background option sync errors
            }
        },
        async saveProxy() {
            this.savingProxy = true;
            try {
                if (this.proxyModal.editing) {
                    await http.put(`/api/dashboard/system-config/proxies/${this.proxyModal.editing.id}`, this.proxyForm);
                } else {
                    await http.post('/api/dashboard/system-config/proxies', this.proxyForm);
                }
                this.proxyModal.show = false;
                this.showToast(this.t('common.saved_success'), 'success');
                const res = await http.get('/api/dashboard/system-config/proxies');
                this.proxies = Array.isArray(res.data) ? res.data : [];
                await this.refreshProxyDrivenConfigs();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingProxy = false;
            }
        },
        async toggleProxyEnabled(px, val) {
            try {
                await http.put(`/api/dashboard/system-config/proxies/${px.id}`, {
                    name: px.name,
                    proxy_url: px.proxy_url,
                    no_proxy: px.no_proxy,
                    description: px.description,
                    is_enable: Boolean(val)
                });
                px.is_enable = Boolean(val);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.refreshProxyDrivenConfigs();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async testProxyItem(px) {
            this.testingProxyId = px.id;
            try {
                const res = await http.post('/api/dashboard/system-config/proxies/test', { id: px.id });
                if (res.data?.ok) {
                    this.showToast(this.t('config.proxy.test_ok').replace('{ms}', String(res.data.latency_ms || 0)), 'success');
                } else {
                    this.showToast(res.data?.message || this.t('config.proxy.test_failed'), 'error');
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.testingProxyId = 0;
            }
        },
        async testModalProxy() {
            this.testingModalProxy = true;
            try {
                const res = await http.post('/api/dashboard/system-config/proxies/test', {
                    proxy_url: this.proxyForm.proxy_url,
                    no_proxy: this.proxyForm.no_proxy
                });
                if (res.data?.ok) {
                    this.showToast(this.t('config.proxy.test_ok').replace('{ms}', String(res.data.latency_ms || 0)), 'success');
                } else {
                    this.showToast(res.data?.message || this.t('config.proxy.test_failed'), 'error');
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.testingModalProxy = false;
            }
        },
        requestDeleteProxy(px) {
            this.proxyDeleteConfirm = { show: true, proxy: px };
        },
        async confirmDeleteProxy() {
            const px = this.proxyDeleteConfirm.proxy;
            this.proxyDeleteConfirm.show = false;
            if (!px) return;
            try {
                await http.delete(`/api/dashboard/system-config/proxies/${px.id}`);
                this.proxies = this.proxies.filter(item => item.id !== px.id);
                this.showToast(this.t('common.saved_success'), 'success');
                await this.refreshProxyDrivenConfigs();
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        }
    }
};
</script>
