<template>
    <div class="space-y-6">
        <div class="flex flex-wrap justify-between items-center gap-3">
            <h1 class="text-2xl font-bold text-zinc-900 dark:text-zinc-100 tracking-tight">
                {{ t('menu.user_settings') }}
            </h1>
        </div>

        <n-tabs type="line" :value="currentSubtab" @update:value="switchSubtab">
            <n-tab name="profile" :tab="t('user_settings.tab.profile')" />
            <n-tab name="security">
                <div class="inline-flex items-center gap-2">
                    <span>{{ t('user_settings.tab.security') }}</span>
                    <span v-if="currentUser?.force_2fa_setup" class="w-2 h-2 rounded-full bg-amber-400"></span>
                </div>
            </n-tab>
        </n-tabs>

        <div class="max-w-3xl space-y-6">
            <n-alert v-if="currentUser?.force_2fa_setup" type="warning" show-icon>
                {{ t('user_settings.security.force_banner') }}
            </n-alert>

            <n-card v-if="currentSubtab === 'profile'" :bordered="true">
                <div class="space-y-6">
                    <form @submit.prevent="saveProfile" class="space-y-4">
                        <div class="grid grid-cols-1 sm:grid-cols-[140px_minmax(0,1fr)] sm:items-center gap-2 sm:gap-5">
                            <label class="text-sm text-zinc-600 dark:text-zinc-300">
                                {{ t('auth.profile.username') }}
                            </label>
                            <n-input :value="currentUser?.username || ''" disabled />
                        </div>

                        <div class="grid grid-cols-1 sm:grid-cols-[140px_minmax(0,1fr)] sm:items-center gap-2 sm:gap-5">
                            <label class="text-sm text-zinc-600 dark:text-zinc-300">
                                {{ t('auth.profile.role') }}
                            </label>
                            <n-input :value="currentUser?.role_name || ''" disabled />
                        </div>

                        <div class="grid grid-cols-1 sm:grid-cols-[140px_minmax(0,1fr)] sm:items-center gap-2 sm:gap-5">
                            <label class="text-sm text-zinc-600 dark:text-zinc-300">
                                {{ t('auth.profile.nickname') }}
                            </label>
                            <n-input v-model:value="profileForm.nickname" />
                        </div>

                        <div class="grid grid-cols-1 sm:grid-cols-[140px_minmax(0,1fr)] sm:items-center gap-2 sm:gap-5">
                            <label class="text-sm text-zinc-600 dark:text-zinc-300">
                                {{ t('auth.profile.email') }}
                            </label>
                            <n-input v-model:value="profileForm.email" />
                        </div>

                        <div class="flex justify-end pt-1">
                            <n-button type="primary" attr-type="submit" :loading="savingProfile">
                                {{ t('auth.profile.save') }}
                            </n-button>
                        </div>
                    </form>

                    <n-divider />

                    <div>
                        <h3 class="text-base font-semibold text-zinc-900 dark:text-zinc-100 mb-4">
                            {{ t('auth.profile.password_section') }}
                        </h3>
                        <form @submit.prevent="changePassword" class="space-y-4">
                            <div class="grid grid-cols-1 sm:grid-cols-[140px_minmax(0,1fr)] sm:items-center gap-2 sm:gap-5">
                                <label class="text-sm text-zinc-600 dark:text-zinc-300">
                                    {{ t('auth.profile.old_password') }}
                                </label>
                                <n-input
                                    v-model:value="pwdForm.old_password"
                                    type="password"
                                    show-password-on="click"
                                />
                            </div>

                            <div class="grid grid-cols-1 sm:grid-cols-[140px_minmax(0,1fr)] sm:items-center gap-2 sm:gap-5">
                                <label class="text-sm text-zinc-600 dark:text-zinc-300">
                                    {{ t('auth.profile.new_password') }}
                                </label>
                                <n-input
                                    v-model:value="pwdForm.new_password"
                                    type="password"
                                    show-password-on="click"
                                />
                            </div>

                            <div class="grid grid-cols-1 sm:grid-cols-[140px_minmax(0,1fr)] sm:items-center gap-2 sm:gap-5">
                                <label class="text-sm text-zinc-600 dark:text-zinc-300">
                                    {{ t('auth.profile.confirm_password') }}
                                </label>
                                <n-input
                                    v-model:value="pwdForm.confirm_password"
                                    type="password"
                                    show-password-on="click"
                                />
                            </div>

                            <div class="flex justify-between items-center pt-1">
                                <n-button quaternary type="error" size="small" :loading="revoking" @click="logoutAll">
                                    {{ t('auth.profile.logout_all') }}
                                </n-button>
                                <n-button type="primary" attr-type="submit" :loading="savingPwd">
                                    {{ t('auth.profile.change_password') }}
                                </n-button>
                            </div>
                        </form>
                    </div>
                </div>
            </n-card>

            <n-card v-else :bordered="true">
                <template #header>
                    <div class="flex items-center gap-2">
                        <span class="material-icons-outlined text-[18px] text-[#18a058] dark:text-[#63e2b7]">verified_user</span>
                        <span class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                            {{ t('user_settings.security.totp_title') }}
                        </span>
                    </div>
                </template>
                <template #header-extra>
                    <n-tag :type="currentUser?.totp_enabled ? 'success' : 'default'" size="small" :bordered="false">
                        {{ currentUser?.totp_enabled ? t('user_settings.security.status_enabled') : t('user_settings.security.status_disabled') }}
                    </n-tag>
                </template>

                <div class="space-y-5">
                    <p class="text-sm text-zinc-600 dark:text-zinc-400 leading-relaxed">
                        {{ t('user_settings.security.totp_desc') }}
                    </p>

                    <div v-if="!currentUser?.totp_enabled" class="space-y-4">
                        <div v-if="!setupState.secret">
                            <n-button type="primary" :loading="twoFALoading" @click="begin2FASetup">
                                <template #icon>
                                    <span class="material-icons-outlined text-[16px]">qr_code_2</span>
                                </template>
                                {{ t('user_settings.security.setup_btn') }}
                            </n-button>
                        </div>

                        <div v-else class="space-y-4 pt-4 border-t border-zinc-200 dark:border-white/[0.09]">
                            <div class="flex flex-col sm:flex-row gap-6 items-start">
                                <div class="p-3 bg-white rounded-xl border border-zinc-200 dark:border-white/[0.12] flex-shrink-0">
                                    <canvas ref="totpQrCanvas" class="w-40 h-40 block"></canvas>
                                </div>

                                <div class="flex-1 space-y-4 min-w-0 w-full">
                                    <div>
                                        <label class="block text-xs font-medium text-zinc-500 dark:text-zinc-400 mb-1.5">
                                            {{ t('user_settings.security.secret_label') }}
                                        </label>
                                        <div class="flex items-center gap-2">
                                            <n-input :value="setupState.secret" readonly class="font-mono" />
                                            <n-button secondary @click="copySecret">
                                                <template #icon>
                                                    <span class="material-icons-outlined text-[15px]">content_copy</span>
                                                </template>
                                                {{ t('common.copy') }}
                                            </n-button>
                                        </div>
                                    </div>

                                    <div>
                                        <label class="block text-xs font-medium text-zinc-500 dark:text-zinc-400 mb-1.5">
                                            {{ t('user_settings.security.verify_code_label') }}
                                        </label>
                                        <div class="flex items-center gap-2">
                                            <n-input
                                                v-model:value="enableCode"
                                                maxlength="6"
                                                :placeholder="t('user_settings.security.code_placeholder')"
                                                class="font-mono max-w-[180px]"
                                            />
                                            <n-button
                                                type="primary"
                                                :loading="twoFALoading"
                                                :disabled="enableCode.trim().length < 6"
                                                @click="confirm2FAEnable"
                                            >
                                                {{ t('user_settings.security.enable_btn') }}
                                            </n-button>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>

                    <div v-else class="space-y-4">
                        <n-alert type="success" show-icon>
                            {{ t('user_settings.security.enabled_notice') }}
                        </n-alert>

                        <n-divider />

                        <form @submit.prevent="confirm2FADisable" class="space-y-4">
                            <h4 class="text-sm font-semibold text-zinc-700 dark:text-zinc-200">
                                {{ t('user_settings.security.disable_title') }}
                            </h4>
                            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                                <n-input
                                    v-model:value="disableForm.password"
                                    type="password"
                                    show-password-on="click"
                                    :placeholder="t('auth.profile.old_password')"
                                />
                                <n-input
                                    v-model:value="disableForm.code"
                                    maxlength="6"
                                    :placeholder="t('user_settings.security.code_placeholder')"
                                    class="font-mono"
                                />
                            </div>
                            <div class="flex justify-end">
                                <n-button type="error" attr-type="submit" :loading="twoFALoading">
                                    {{ t('user_settings.security.disable_btn') }}
                                </n-button>
                            </div>
                        </form>
                    </div>
                </div>
            </n-card>

            <n-card v-if="currentSubtab === 'security'" :bordered="true">
                <template #header>
                    <div class="flex items-center gap-2">
                        <span class="material-icons-outlined text-[18px] text-[#18a058] dark:text-[#63e2b7]">fingerprint</span>
                        <span class="text-base font-semibold text-zinc-900 dark:text-zinc-100">
                            {{ t('user_settings.passkey.title') }}
                        </span>
                    </div>
                </template>
                <template #header-extra>
                    <n-tag type="default" size="small" :bordered="false">
                        {{ passkeys.length }}
                    </n-tag>
                </template>

                <div class="space-y-5">
                    <p class="text-sm text-zinc-600 dark:text-zinc-400 leading-relaxed">
                        {{ t('user_settings.passkey.desc') }}
                    </p>

                    <n-alert v-if="!passkeySupported" type="warning" show-icon>
                        {{ t('user_settings.passkey.unsupported') }}
                    </n-alert>

                    <div v-else class="flex flex-col sm:flex-row gap-3 sm:items-center">
                        <n-input
                            v-model:value="newPasskeyName"
                            :placeholder="t('user_settings.passkey.name_placeholder')"
                            class="max-w-xs"
                        />
                        <n-button type="primary" :loading="passkeyLoading" @click="registerPasskey">
                            <template #icon>
                                <span class="material-icons-outlined text-[16px]">add_circle_outline</span>
                            </template>
                            {{ t('user_settings.passkey.add_btn') }}
                        </n-button>
                    </div>

                    <div v-if="loadingPasskeys" class="py-6 flex justify-center">
                        <n-spin size="small" />
                    </div>

                    <n-empty v-else-if="passkeys.length === 0" :description="t('user_settings.passkey.empty')" class="py-4" />

                    <div v-else class="divide-y divide-zinc-200 dark:divide-white/[0.08] border border-zinc-200 dark:border-white/[0.08] rounded-lg">
                        <div
                            v-for="pk in passkeys"
                            :key="pk.id"
                            class="px-4 py-3 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
                        >
                            <div class="flex items-center gap-3 min-w-0">
                                <div class="w-9 h-9 rounded-lg bg-zinc-100 dark:bg-[#28282e] flex items-center justify-center text-[#18a058] dark:text-[#63e2b7] flex-shrink-0">
                                    <span class="material-icons-outlined text-[18px]">key</span>
                                </div>
                                <div class="min-w-0">
                                    <div v-if="editingPasskeyId === pk.id" class="flex items-center gap-2">
                                        <n-input v-model:value="editingPasskeyName" size="small" class="w-44" />
                                        <n-button type="primary" size="tiny" @click="submitRenamePasskey(pk.id)">{{ t('common.save') }}</n-button>
                                        <n-button size="tiny" @click="editingPasskeyId = 0">{{ t('common.cancel') }}</n-button>
                                    </div>
                                    <p v-else class="text-sm font-medium text-zinc-900 dark:text-zinc-100 truncate">
                                        {{ pk.name }}
                                    </p>
                                    <p class="text-xs text-zinc-500 dark:text-zinc-400 mt-0.5">
                                        {{ t('user_settings.passkey.created_at') }}: {{ formatDate(pk.created_at) }}
                                        <span v-if="pk.last_used_at" class="ml-3">
                                            {{ t('user_settings.passkey.last_used') }}: {{ formatDate(pk.last_used_at) }}
                                        </span>
                                    </p>
                                </div>
                            </div>

                            <div class="flex items-center gap-1.5 flex-shrink-0">
                                <n-button quaternary size="small" @click="startRenamePasskey(pk)">
                                    <template #icon>
                                        <span class="material-icons-outlined text-[16px]">edit</span>
                                    </template>
                                    {{ t('common.edit') }}
                                </n-button>
                                <n-button quaternary type="error" size="small" :loading="deletingPasskeyId === pk.id" @click="removePasskey(pk.id)">
                                    <template #icon>
                                        <span class="material-icons-outlined text-[16px]">delete_outline</span>
                                    </template>
                                    {{ t('common.delete') }}
                                </n-button>
                            </div>
                        </div>
                    </div>
                </div>
            </n-card>
        </div>
    </div>
</template>

<script>
import QRCode from 'qrcode';
import http, { formatAPIError } from '../../utils/http.js';
import { isPasskeySupported, startPasskeyRegistration } from '../../utils/webauthn.js';

export default {
    props: {
        t: Function,
        currentUser: Object,
        subtab: String
    },
    emits: ['user-updated', 'force-logout', 'update:subtab'],
    inject: ['showToast'],
    data() {
        return {
            currentSubtab: this.subtab === 'security' ? 'security' : 'profile',
            profileForm: {
                nickname: '',
                email: ''
            },
            pwdForm: {
                old_password: '',
                new_password: '',
                confirm_password: ''
            },
            savingProfile: false,
            savingPwd: false,
            revoking: false,

            twoFALoading: false,
            setupState: {
                secret: '',
                otpauth_url: ''
            },
            enableCode: '',
            disableForm: {
                password: '',
                code: ''
            },

            passkeys: [],
            loadingPasskeys: false,
            passkeyLoading: false,
            newPasskeyName: '',
            editingPasskeyId: 0,
            editingPasskeyName: '',
            deletingPasskeyId: 0
        };
    },
    computed: {
        passkeySupported() {
            return isPasskeySupported();
        }
    },
    watch: {
        subtab: {
            immediate: true,
            handler(next) {
                this.currentSubtab = next === 'security' ? 'security' : 'profile';
                if (this.currentSubtab === 'security') {
                    this.fetchPasskeys();
                }
            }
        },
        currentUser: {
            immediate: true,
            handler(u) {
                if (u) {
                    this.profileForm.nickname = u.nickname || '';
                    this.profileForm.email = u.email || '';
                    if (u.force_2fa_setup && this.currentSubtab !== 'security') {
                        this.switchSubtab('security');
                    }
                }
            }
        }
    },
    methods: {
        switchSubtab(tab) {
            if (this.currentUser?.force_2fa_setup && tab !== 'security') {
                this.showToast(this.t('user_settings.security.force_banner'), 'error');
                return;
            }
            this.currentSubtab = tab;
            this.$emit('update:subtab', tab);
            if (tab === 'security') {
                this.fetchPasskeys();
            }
        },
        formatDate(val) {
            if (!val) return '-';
            try {
                return new Date(val).toLocaleString();
            } catch {
                return String(val);
            }
        },
        async fetchPasskeys() {
            this.loadingPasskeys = true;
            try {
                const res = await http.get('/api/auth/me/passkeys');
                this.passkeys = res.data?.items || [];
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.loadingPasskeys = false;
            }
        },
        async registerPasskey() {
            if (!this.passkeySupported) {
                this.showToast(this.t('user_settings.passkey.unsupported'), 'error');
                return;
            }
            this.passkeyLoading = true;
            try {
                const beginRes = await http.post('/api/auth/me/passkeys/register/begin');
                const { session_id, options } = beginRes.data || {};
                const attestation = await startPasskeyRegistration(options);
                const finishRes = await http.post(
                    '/api/auth/me/passkeys/register/finish',
                    attestation,
                    {
                        params: {
                            session_id,
                            name: this.newPasskeyName.trim()
                        }
                    }
                );
                this.newPasskeyName = '';
                await this.fetchPasskeys();
                if (finishRes.data?.user) {
                    this.$emit('user-updated', finishRes.data.user);
                }
                this.showToast(this.t('user_settings.passkey.added_success'), 'success');
            } catch (err) {
                if (err?.name === 'NotAllowedError' || err?.message === 'WEBAUTHN_CANCELLED') {
                    this.showToast(this.t('user_settings.passkey.cancelled'), 'error');
                } else {
                    this.showToast(formatAPIError(err, this.t), 'error');
                }
            } finally {
                this.passkeyLoading = false;
            }
        },
        startRenamePasskey(pk) {
            this.editingPasskeyId = pk.id;
            this.editingPasskeyName = pk.name;
        },
        async submitRenamePasskey(id) {
            const clean = String(this.editingPasskeyName || '').trim();
            if (!clean) return;
            try {
                await http.patch(`/api/auth/me/passkeys/${id}`, { name: clean });
                this.editingPasskeyId = 0;
                await this.fetchPasskeys();
                this.showToast(this.t('common.saved_success'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            }
        },
        async removePasskey(id) {
            this.deletingPasskeyId = id;
            try {
                const res = await http.delete(`/api/auth/me/passkeys/${id}`);
                await this.fetchPasskeys();
                if (res.data?.user) {
                    this.$emit('user-updated', res.data.user);
                }
                this.showToast(this.t('user_settings.passkey.deleted_success'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.deletingPasskeyId = 0;
            }
        },
        async saveProfile() {
            this.savingProfile = true;
            try {
                const res = await http.patch('/api/auth/me', this.profileForm);
                this.$emit('user-updated', res.data);
                this.showToast(this.t('auth.profile.updated'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingProfile = false;
            }
        },
        async changePassword() {
            if (this.pwdForm.new_password.length < 8) {
                this.showToast(this.t('error.AUTH_PASSWORD_TOO_SHORT'), 'error');
                return;
            }
            if (this.pwdForm.new_password !== this.pwdForm.confirm_password) {
                this.showToast(this.t('error.AUTH_PASSWORD_MISMATCH'), 'error');
                return;
            }
            this.savingPwd = true;
            try {
                await http.post('/api/auth/me/password', {
                    old_password: this.pwdForm.old_password,
                    new_password: this.pwdForm.new_password
                });
                this.showToast(this.t('auth.profile.password_changed'), 'success');
                this.$emit('force-logout');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.savingPwd = false;
            }
        },
        async logoutAll() {
            this.revoking = true;
            try {
                await http.post('/api/auth/me/logout-all');
                this.showToast(this.t('auth.profile.sessions_revoked'), 'success');
                this.$emit('force-logout');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.revoking = false;
            }
        },
        async begin2FASetup() {
            this.twoFALoading = true;
            try {
                const res = await http.post('/api/auth/me/2fa/setup');
                this.setupState = {
                    secret: res.data?.secret || '',
                    otpauth_url: res.data?.otpauth_url || ''
                };
                this.enableCode = '';
                await this.$nextTick();
                if (this.$refs.totpQrCanvas && this.setupState.otpauth_url) {
                    await QRCode.toCanvas(this.$refs.totpQrCanvas, this.setupState.otpauth_url, { width: 160, margin: 1 });
                }
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.twoFALoading = false;
            }
        },
        async copySecret() {
            if (!this.setupState.secret) return;
            try {
                await navigator.clipboard.writeText(this.setupState.secret);
                this.showToast(this.t('common.copied'), 'success');
            } catch {
                // fallback silently
            }
        },
        async confirm2FAEnable() {
            this.twoFALoading = true;
            try {
                const res = await http.post('/api/auth/me/2fa/enable', { code: this.enableCode.trim() });
                this.setupState = { secret: '', otpauth_url: '' };
                this.enableCode = '';
                this.$emit('user-updated', res.data);
                this.showToast(this.t('user_settings.security.enabled_success'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.twoFALoading = false;
            }
        },
        async confirm2FADisable() {
            if (!this.disableForm.password || !this.disableForm.code.trim()) {
                this.showToast(this.t('auth.login.input_required'), 'error');
                return;
            }
            this.twoFALoading = true;
            try {
                const res = await http.post('/api/auth/me/2fa/disable', {
                    password: this.disableForm.password,
                    code: this.disableForm.code.trim()
                });
                this.disableForm = { password: '', code: '' };
                this.$emit('user-updated', res.data);
                this.showToast(this.t('user_settings.security.disabled_success'), 'success');
            } catch (err) {
                this.showToast(formatAPIError(err, this.t), 'error');
            } finally {
                this.twoFALoading = false;
            }
        }
    }
};
</script>
