<template>
    <n-config-provider
        :theme="isDarkMode ? darkTheme : null"
        :locale="naiveLocale"
        :date-locale="naiveDateLocale"
        :theme-overrides="naiveThemeOverrides"
    >
        <n-global-style />
        <n-message-provider>
            <div class="font-sans antialiased text-zinc-800 dark:text-zinc-100">
                <ToastContainer ref="toast" />
                <div v-if="isInitializing" class="fixed inset-0 flex items-center justify-center bg-[#f8fafc] dark:bg-[#101014] z-50">
                    <div class="flex flex-col items-center gap-3">
                        <n-spin size="large" />
                        <p class="text-zinc-500 dark:text-zinc-400 text-xs font-medium tracking-wide uppercase">{{ t('common.loading') }}</p>
                    </div>
                </div>

                <template v-else>
                    <Login
                        v-if="!isLoggedIn"
                        :server-name="serverName"
                        :system-info="systemInfo"
                        :is-dark-mode="isDarkMode"
                        :current-locale="currentLocale"
                        :ui-locale-options="uiLocaleOptions"
                        :t="t"
                        @toggle-dark-mode="toggleDarkMode"
                        @update:locale="changeLocale"
                        @login-success="handleLoginSuccess"
                        @setup-completed="fetchSystemInfo"
                    />

                    <Dashboard
                        v-else
                        :server-name="serverName"
                        :user="user"
                        :menu="menu"
                        :is-dark-mode="isDarkMode"
                        :current-locale="currentLocale"
                        :ui-locale-options="uiLocaleOptions"
                        :all-locales="allLocales"
                        :t="t"
                        @logout="logout"
                        @toggle-dark-mode="toggleDarkMode"
                        @update:locale="changeLocale"
                        @user-updated="handleUserUpdated"
                    />
                </template>
            </div>
        </n-message-provider>
    </n-config-provider>
</template>

<script>
import {
    darkTheme,
    zhCN, dateZhCN,
    zhTW, dateZhTW,
    enUS, dateEnUS,
    jaJP, dateJaJP,
    koKR, dateKoKR,
    frFR, dateFrFR,
    deDE, dateDeDE,
    ruRU, dateRuRU,
    itIT, dateItIT,
    esES, dateEsES,
    ptPT, datePtPT,
    ptBR, datePtBR
} from 'naive-ui';
import ToastContainer from './components/Toast.vue';
import Login from './views/Login.vue';
import Dashboard from './views/Dashboard.vue';
import http, {
    getAccessToken,
    getRefreshToken,
    getStoredUser,
    saveAuthState,
    updateStoredUser,
    clearAuthState
} from './utils/http.js';

const NAIVE_LOCALE_MAP = {
    zh_CN: zhCN,
    zh_TW: zhTW,
    en_US: enUS,
    ja_JP: jaJP,
    ko_KR: koKR,
    fr_FR: frFR,
    de_DE: deDE,
    ru_RU: ruRU,
    it_IT: itIT,
    es_ES: esES,
    pt_PT: ptPT,
    pt_BR: ptBR
};

const NAIVE_DATE_LOCALE_MAP = {
    zh_CN: dateZhCN,
    zh_TW: dateZhTW,
    en_US: dateEnUS,
    ja_JP: dateJaJP,
    ko_KR: dateKoKR,
    fr_FR: dateFrFR,
    de_DE: dateDeDE,
    ru_RU: dateRuRU,
    it_IT: dateItIT,
    es_ES: dateEsES,
    pt_PT: datePtPT,
    pt_BR: datePtBR
};

export default {
    components: { ToastContainer, Login, Dashboard },
    provide() {
        return {
            showToast: this.showToast,
            reloadI18n: this.loadMessages,
            getActiveLocale: () => (this.currentLocale === 'auto' ? this.detectBrowserLocale() : this.currentLocale)
        };
    },
    data() {
        return {
            isInitializing: true,
            serverName: 'Utopia Daily',
            systemInfo: {
                name: 'Utopia Daily',
                version: __APP_VERSION__,
                default_locale: 'en_US',
                allow_registration: false,
                setup_required: false
            },
            isDarkMode: false,
            systemMediaQuery: null,

            user: null,
            hasSession: false,
            menu: [],

            currentLocale: 'en_US',
            allLocales: [],
            messages: {}
        };
    },
    computed: {
        isLoggedIn() {
            return this.hasSession && !!this.user;
        },
        uiLocaleOptions() {
            return this.allLocales.filter(l => l.value !== 'auto');
        },
        darkTheme() {
            return darkTheme;
        },
        naiveLocale() {
            const loc = this.currentLocale === 'auto' ? this.detectBrowserLocale() : this.currentLocale;
            return NAIVE_LOCALE_MAP[loc] || enUS;
        },
        naiveDateLocale() {
            const loc = this.currentLocale === 'auto' ? this.detectBrowserLocale() : this.currentLocale;
            return NAIVE_DATE_LOCALE_MAP[loc] || dateEnUS;
        },
        naiveThemeOverrides() {
            if (this.isDarkMode) {
                return {
                    common: {
                        borderRadius: '8px',
                        primaryColor: '#63e2b7',
                        primaryColorHover: '#7fe7c4',
                        primaryColorPressed: '#5acea7',
                        primaryColorSuppl: '#63e2b7',
                        bodyColor: '#101014',
                        cardColor: '#18181c',
                        modalColor: '#18181c',
                        popoverColor: '#222227',
                        inputColor: '#28282e',
                        inputColorDisabled: '#222227'
                    },
                    Card: {
                        borderRadius: '12px',
                        borderColor: 'rgba(255, 255, 255, 0.09)'
                    },
                    Tabs: {
                        tabTextColorLine: 'rgba(255, 255, 255, 0.65)',
                        tabTextColorActiveLine: '#63e2b7',
                        tabTextColorHoverLine: '#63e2b7',
                        barColor: '#63e2b7'
                    }
                };
            }
            return {
                common: {
                    borderRadius: '8px',
                    primaryColor: '#18a058',
                    primaryColorHover: '#36ad6a',
                    primaryColorPressed: '#0c7a43',
                    primaryColorSuppl: '#18a058',
                    bodyColor: '#f8fafc',
                    cardColor: '#ffffff'
                },
                Card: {
                    borderRadius: '12px'
                },
                Tabs: {
                    tabTextColorActiveLine: '#18a058',
                    tabTextColorHoverLine: '#18a058',
                    barColor: '#18a058'
                }
            };
        }
    },
    watch: {
        isDarkMode(newVal) {
            if (newVal) {
                document.documentElement.classList.add('dark');
            } else {
                document.documentElement.classList.remove('dark');
            }
        }
    },
    async created() {
        try {
            window.addEventListener('auth-logout', this.handleForceLogout);
            window.addEventListener('server-name-updated', this.onServerNameUpdated);

            this.initTheme();
            await Promise.all([this.fetchSystemInfo(), this.fetchLocales()]);

            const storedLocale = localStorage.getItem('locale');
            if (storedLocale && storedLocale !== 'auto') {
                this.currentLocale = storedLocale;
            } else {
                this.currentLocale = this.detectBrowserLocale();
            }
            await this.loadMessages();

            const token = getAccessToken();
            const storedUser = getStoredUser();
            if (token) {
                this.hasSession = true;
                if (storedUser) {
                    this.user = storedUser;
                }
                try {
                    await this.fetchCurrentUser();
                    await this.fetchMenu();
                } catch {
                    clearAuthState();
                    this.hasSession = false;
                    this.user = null;
                }
            }
        } finally {
            this.isInitializing = false;
            document.title = this.serverName;
        }
    },
    beforeUnmount() {
        if (this.systemMediaQuery) {
            this.systemMediaQuery.removeEventListener('change', this.onSystemThemeChange);
        }
        window.removeEventListener('auth-logout', this.handleForceLogout);
        window.removeEventListener('server-name-updated', this.onServerNameUpdated);
    },
    methods: {
        initTheme() {
            this.systemMediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
            this.systemMediaQuery.addEventListener('change', this.onSystemThemeChange);

            const systemIsDark = this.systemMediaQuery.matches;
            const systemThemeStr = systemIsDark ? 'dark' : 'light';
            const storedTheme = localStorage.getItem('theme');
            const storedSnapshot = localStorage.getItem('theme_snapshot');

            if (storedTheme) {
                if (storedSnapshot && storedSnapshot !== systemThemeStr) {
                    this.isDarkMode = systemIsDark;
                    localStorage.removeItem('theme');
                    localStorage.removeItem('theme_snapshot');
                } else {
                    this.isDarkMode = storedTheme === 'dark';
                }
            } else {
                this.isDarkMode = systemIsDark;
            }

            if (this.isDarkMode) {
                document.documentElement.classList.add('dark');
            } else {
                document.documentElement.classList.remove('dark');
            }
        },
        onSystemThemeChange(e) {
            this.isDarkMode = e.matches;
            localStorage.removeItem('theme');
            localStorage.removeItem('theme_snapshot');
        },
        onServerNameUpdated(e) {
            this.serverName = e.detail || 'Utopia Daily';
            document.title = this.serverName;
        },
        t(key, defaultValOrParams, maybeParams) {
            let params = null;
            let defaultVal = '';
            if (defaultValOrParams && typeof defaultValOrParams === 'object' && !Array.isArray(defaultValOrParams)) {
                params = defaultValOrParams;
            } else {
                defaultVal = defaultValOrParams || '';
                if (maybeParams && typeof maybeParams === 'object' && !Array.isArray(maybeParams)) {
                    params = maybeParams;
                }
            }
            let str = this.messages[key] || defaultVal || key;
            if (params && typeof str === 'string') {
                Object.keys(params).forEach(k => {
                    str = str.replace(new RegExp(`\\{${k}\\}`, 'g'), String(params[k] ?? ''));
                });
            }
            return str;
        },
        showToast(msg, type = 'success') {
            if (this.$refs.toast) {
                this.$refs.toast.add(msg, type);
            }
        },
        toggleDarkMode() {
            this.isDarkMode = !this.isDarkMode;
            localStorage.setItem('theme', this.isDarkMode ? 'dark' : 'light');
            if (this.systemMediaQuery) {
                localStorage.setItem('theme_snapshot', this.systemMediaQuery.matches ? 'dark' : 'light');
            }
        },
        detectBrowserLocale() {
            const lang = (navigator.language || '').toLowerCase().replace('_', '-');
            if (lang.startsWith('zh-tw') || lang.startsWith('zh-hk') || lang.startsWith('zh-mo') || lang.includes('hant')) return 'zh_TW';
            if (lang.startsWith('zh')) return 'zh_CN';
            if (lang.startsWith('ja')) return 'ja_JP';
            if (lang.startsWith('ko')) return 'ko_KR';
            if (lang.startsWith('fr')) return 'fr_FR';
            if (lang.startsWith('de')) return 'de_DE';
            if (lang.startsWith('ru')) return 'ru_RU';
            if (lang.startsWith('it')) return 'it_IT';
            if (lang.startsWith('es')) return 'es_ES';
            if (lang.startsWith('pt-br')) return 'pt_BR';
            if (lang.startsWith('pt')) return 'pt_PT';
            if (lang.startsWith('en')) return 'en_US';
            return this.systemInfo.default_locale || 'en_US';
        },
        async fetchSystemInfo() {
            try {
                const res = await http.get('/api/common/system-info');
                this.systemInfo = res.data;
                if (res.data.name) {
                    this.serverName = res.data.name;
                    document.title = this.serverName;
                }
            } catch {
                // fallback to defaults
            }
        },
        async fetchLocales() {
            try {
                const res = await http.get('/api/common/locales');
                const rawLangs = Array.isArray(res.data) ? res.data : (res.data?.languages || []);
                if (res.data?.default_locale && !this.systemInfo.default_locale) {
                    this.systemInfo.default_locale = res.data.default_locale;
                }
                const mapped = rawLangs.map(item => ({
                    label: item.name,
                    value: item.code
                }));
                if (mapped.length > 0) {
                    this.allLocales = [{ label: 'Auto', value: 'auto' }, ...mapped];
                    return;
                }
            } catch {
                // fallback below
            }
            this.allLocales = [
                { label: 'Auto', value: 'auto' },
                { label: 'English', value: 'en_US' },
                { label: '中文', value: 'zh_CN' }
            ];
        },
        async loadMessages() {
            let targetLocale = this.currentLocale;
            if (targetLocale === 'auto') {
                targetLocale = this.detectBrowserLocale();
            }
            document.documentElement.lang = targetLocale.replace('_', '-');
            try {
                const res = await http.get(`/api/common/i18n/${encodeURIComponent(targetLocale)}`);
                this.messages = res.data || {};
            } catch {
                // ignore offline failure
            }
        },
        async changeLocale(newVal) {
            this.currentLocale = newVal;
            localStorage.setItem('locale', newVal);
            await this.loadMessages();
        },
        async fetchMenu() {
            const res = await http.get('/api/dashboard/layout/menu');
            this.menu = res.data.menu || [];
        },
        async fetchCurrentUser() {
            const res = await http.get('/api/auth/me');
            this.user = res.data;
            updateStoredUser(res.data);
        },
        async handleLoginSuccess({ auth, rememberMe }) {
            saveAuthState(auth, rememberMe);
            this.user = auth.user;
            this.hasSession = true;
            try {
                const params = new URLSearchParams(window.location.search);
                const redirect = (params.get('redirect') || '').trim();
                if (redirect && redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.startsWith('/dashboard')) {
                    window.location.assign(redirect);
                    return;
                }
            } catch {
                // ignore malformed URL
            }
            await this.fetchMenu();
        },
        handleUserUpdated(updated) {
            this.user = updated;
            updateStoredUser(updated);
        },
        handleForceLogout() {
            clearAuthState();
            this.hasSession = false;
            this.user = null;
            this.menu = [];
        },
        async logout() {
            const refresh = getRefreshToken();
            try {
                await http.post('/api/auth/logout', { refresh_token: refresh });
            } catch {
                // ignore network failure during logout
            }
            this.handleForceLogout();
        }
    }
}
</script>
