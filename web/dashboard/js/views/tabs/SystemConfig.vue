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

                        <div class="flex items-center gap-2.5">
                            <div class="flex-1 min-w-0">
                                <n-select
                                    v-if="conf.type === 'select'"
                                    :value="conf.value"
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
                                    class="w-44"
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
    </div>
</template>

<script>
import http, { formatAPIError } from '../../utils/http.js';
import AutoSaveStatus from '../../components/AutoSaveStatus.vue';

const TAB_ORDER = ['system', 'security', 'smtp'];

export default {
    components: { AutoSaveStatus },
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
            testingSMTP: false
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
                const cfgRes = await http.get('/api/dashboard/system-config');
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
        }
    }
};
</script>
