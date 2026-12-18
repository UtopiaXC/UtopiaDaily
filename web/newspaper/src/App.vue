<template>
  <div v-if="forbidden" class="forbidden-shell">
    <div class="forbidden-card">
      <div class="forbidden-code">403</div>
      <h1 class="forbidden-title">{{ t('newspaper.forbidden_title', 'Newspaper Access Denied') }}</h1>
      <p class="forbidden-desc">{{ forbiddenMessage || t('newspaper.forbidden_desc', 'Access restricted') }}</p>
      <div class="forbidden-actions">
        <a href="/dashboard" class="forbidden-btn primary">
          {{ t('newspaper.go_dashboard', 'Open Dashboard') }}
        </a>
        <button type="button" class="forbidden-btn" @click="signOutAndRedirect">
          {{ t('newspaper.sign_out', 'Sign Out') }}
        </button>
      </div>
    </div>
  </div>

  <div v-else-if="isExternalActiveTheme" class="external-theme-shell">
    <iframe
      ref="themeFrame"
      class="external-theme-frame"
      sandbox="allow-scripts allow-popups"
      :src="externalThemeUrl"
      @load="onExternalFrameLoad"
    ></iframe>

    <div v-if="showHostDock" class="host-theme-dock">
      <select
        class="host-theme-select"
        :value="activeTheme"
        @change="switchTheme($event.target.value)"
      >
        <option v-for="th in availableThemes" :key="th.theme_id" :value="th.theme_id">
          {{ t(th.name, th.theme_id) }}
        </option>
      </select>
      <a href="/dashboard" class="host-dash-link">{{ t('newspaper.dashboard_link', 'Dashboard') }}</a>
    </div>
  </div>

  <div v-else class="newspaper-shell" :class="'theme-' + activeTheme">
    <component
      :is="activeThemeComponent"
      :masthead-title="mastheadTitle"
      :masthead-subtitle="mastheadSubtitle"
      :footer-publisher="footerPublisher"
      :formatted-current-date="formattedCurrentDate"
      :last-updated-text="lastUpdatedText"
      :news-list="filteredNewsList"
      :grouped-news="groupedNews"
      :sources="topSourceLabels"
      :source-filters="topSources"
      :selected-source="selectedSource"
      :authors="availableAuthors"
      :selected-author="selectedAuthor"
      :config="newsConfig"
      :languages="languages"
      :current-locale="currentLocale"
      :active-theme="activeTheme"
      :available-themes="availableThemes"
      :theme-config="activeThemeConfig"
      :loading="loading"
      :error="error"
      :browser-locale-tag="browserLocaleTag"
      :t="t"
      @select-source="selectSource"
      @select-author="selectAuthor"
      @change-locale="changeLocale"
      @switch-theme="switchTheme"
      @retry="fetchNews"
    />
  </div>
</template>

<script>
import ThemeClassic from './themes/ThemeClassic.vue'

const ACCESS_KEY = 'utd_access_token'
const REFRESH_KEY = 'utd_refresh_token'
const USER_KEY = 'utd_user'
const THEME_STORAGE_KEY = 'utd_newspaper_theme'
const BUILTIN_THEMES = new Set(['classic'])

function getStoredToken(key) {
  return localStorage.getItem(key) || sessionStorage.getItem(key) || ''
}

function saveRefreshedTokens(data) {
  const store = localStorage.getItem(REFRESH_KEY) ? localStorage : sessionStorage
  if (data.token) store.setItem(ACCESS_KEY, data.token)
  if (data.refresh_token) store.setItem(REFRESH_KEY, data.refresh_token)
  if (data.user) store.setItem(USER_KEY, JSON.stringify(data.user))
}

function clearStoredAuth() {
  ;[localStorage, sessionStorage].forEach((store) => {
    store.removeItem(ACCESS_KEY)
    store.removeItem(REFRESH_KEY)
    store.removeItem(USER_KEY)
  })
}

export default {
  name: 'NewspaperApp',
  components: { ThemeClassic },
  data() {
    return {
      loading: true,
      error: '',
      forbidden: false,
      forbiddenMessage: '',
      siteInfo: {
        site_name: 'Utopia Daily',
        description: '',
        version: __APP_VERSION__,
        default_locale: 'en_US',
        newspaper_title: 'Utopia Daily',
        newspaper_subtitle: 'Daily News Digest'
      },
      newsConfig: {
        title: '',
        subtitle: '',
        lookback_days: 3,
        max_items: 100,
        theme: 'classic',
        sort: 'newest',
        show_tags: true,
        show_summary: false,
        show_author: true,
        show_source_filter: true,
        allow_theme_switch: true
      },
      availableThemes: [
        { theme_id: 'classic', source: 'builtin', name: 'newspaper.theme.classic' }
      ],
      themeConfigs: {},
      previewThemeParam: typeof window !== 'undefined' ? (new URLSearchParams(window.location.search).get('preview_theme') || '').trim() : '',
      previewConfigOverrides: {},
      controlsMounted: false,
      themeOverride: '',
      languages: [],
      currentLocale: 'en_US',
      messages: {},
      sources: [],
      sourceModules: [],
      selectedSource: '',
      selectedAuthor: '',
      newsList: [],
      lastFetchedAt: null
    }
  },
  computed: {
    validThemeSet() {
      return new Set((this.availableThemes || []).map((th) => th.theme_id))
    },
    isPreviewMode() {
      return Boolean(this.previewThemeParam)
    },
    activeTheme() {
      if (this.previewThemeParam && (this.validThemeSet.has(this.previewThemeParam) || BUILTIN_THEMES.has(this.previewThemeParam))) {
        return this.previewThemeParam
      }
      if (this.newsConfig.allow_theme_switch && this.themeOverride && this.validThemeSet.has(this.themeOverride)) {
        return this.themeOverride
      }
      if (this.newsConfig.theme && this.validThemeSet.has(this.newsConfig.theme)) {
        return this.newsConfig.theme
      }
      return 'classic'
    },
    activeThemeConfig() {
      return {
        ...(this.themeConfigs[this.activeTheme] || {}),
        ...(this.previewConfigOverrides[this.activeTheme] || {})
      }
    },
    showHostDock() {
      if (this.isPreviewMode || this.controlsMounted || this.activeThemeDescriptor?.owns_controls) {
        return false
      }
      return Boolean(this.newsConfig.allow_theme_switch && this.availableThemes.length > 1)
    },
    activeThemeDescriptor() {
      return (this.availableThemes || []).find((th) => th.theme_id === this.activeTheme) || null
    },
    isExternalActiveTheme() {
      const desc = this.activeThemeDescriptor
      return Boolean(desc && desc.source === 'external' && !BUILTIN_THEMES.has(desc.theme_id))
    },
    externalThemeUrl() {
      if (!this.isExternalActiveTheme) return ''
      const entry = (this.activeThemeDescriptor?.entry || 'index.html').replace(/^\/+/, '')
      return `/themes/newspaper/${encodeURIComponent(this.activeTheme)}/${entry}`
    },
    activeThemeComponent() {
      return 'ThemeClassic'
    },
    mastheadTitle() {
      return (
        this.newsConfig.title ||
        this.siteInfo.newspaper_title ||
        this.siteInfo.site_name ||
        'Utopia Daily'
      )
    },
    mastheadSubtitle() {
      return (
        this.newsConfig.subtitle ||
        this.siteInfo.newspaper_subtitle ||
        this.siteInfo.description ||
        ''
      )
    },
    footerPublisher() {
      return this.siteInfo.site_name || this.mastheadTitle || 'Utopia Daily'
    },
    browserLocaleTag() {
      return (this.currentLocale || 'en_US').replace('_', '-')
    },
    formattedCurrentDate() {
      try {
        return new Date().toLocaleDateString(this.browserLocaleTag, {
          year: 'numeric',
          month: 'long',
          day: 'numeric'
        })
      } catch {
        return new Date().toISOString().slice(0, 10)
      }
    },
    lastUpdatedText() {
      if (!this.lastFetchedAt) return ''
      try {
        return this.lastFetchedAt.toLocaleTimeString(this.browserLocaleTag, {
          hour: '2-digit',
          minute: '2-digit',
          hour12: false
        })
      } catch {
        return ''
      }
    },
    topSources() {
      const list = Array.isArray(this.sourceModules) && this.sourceModules.length > 0
        ? this.sourceModules.map((sm) => ({
            id: String(sm.id || ''),
            label: this.t(sm.name, sm.id || '')
          }))
        : (this.sources || []).map((src) => ({ id: src, label: src }))
      return list
        .filter((s) => s.id)
        .sort((a, b) => a.label.localeCompare(b.label, this.browserLocaleTag))
    },
    topSourceLabels() {
      return this.topSources.map((s) => s.label)
    },
    selectedSourceLabel() {
      if (!this.selectedSource) return ''
      const found = this.topSources.find((s) => s.id === this.selectedSource)
      return found ? found.label : this.selectedSource
    },
    availableAuthors() {
      if (!this.selectedSource) return []
      const modLabel = this.selectedSourceLabel
      const seen = new Set()
      for (const item of this.newsList) {
        const key = this.resolveArticleAuthorLabel(item, modLabel)
        if (key) seen.add(key)
      }
      if (seen.size <= 1) return []
      return Array.from(seen).sort((a, b) => a.localeCompare(b, this.browserLocaleTag))
    },
    filteredNewsList() {
      if (!this.selectedSource || !this.selectedAuthor) {
        return this.newsList
      }
      const modLabel = this.selectedSourceLabel
      return this.newsList.filter((item) => this.resolveArticleAuthorLabel(item, modLabel) === this.selectedAuthor)
    },
    groupedNews() {
      const groups = {}
      for (const item of this.filteredNewsList) {
        const key = this.resolveTopSourceLabel(item)
        if (!groups[key]) {
          groups[key] = []
        }
        groups[key].push(item)
      }
      return groups
    }
  },
  watch: {
    mastheadTitle(newVal) {
      if (newVal) {
        document.title = newVal
      }
    }
  },
  async created() {
    window.addEventListener('message', this.onThemeMessage)
    const savedTheme = (localStorage.getItem(THEME_STORAGE_KEY) || '').toLowerCase()
    if (savedTheme) {
      this.themeOverride = savedTheme
    }
    await Promise.all([this.fetchSiteInfo(), this.fetchLocales(), this.fetchThemes()])
    this.resolveInitialLocale()
    await Promise.all([this.loadMessages(this.currentLocale), this.fetchNews()])
  },
  unmounted() {
    window.removeEventListener('message', this.onThemeMessage)
  },
  watch: {
    activeTheme() {
      this.controlsMounted = false
    }
  },
  methods: {
    t(key, fallback) {
      return this.messages[key] || fallback || key
    },
    resolveTopSourceLabel(item) {
      if (item?.module_name) {
        return this.t(item.module_name, item.module_id || item.source || 'Unknown')
      }
      return item?.source || item?.module_id || 'Unknown'
    },
    resolveArticleAuthorLabel(item, modLabelOverride) {
      const author = String(item?.author || '').trim()
      if (author) return author
      const modLabel = modLabelOverride || this.resolveTopSourceLabel(item)
      const src = String(item?.source || '').trim()
      if (src && src !== modLabel && src !== item?.module_id) return src
      return ''
    },
    buildBridgePayload() {
      return {
        mastheadTitle: this.mastheadTitle,
        mastheadSubtitle: this.mastheadSubtitle,
        footerPublisher: this.footerPublisher,
        formattedCurrentDate: this.formattedCurrentDate,
        lastUpdatedText: this.lastUpdatedText,
        news: this.filteredNewsList,
        groupedNews: this.groupedNews,
        sources: this.topSourceLabels,
        sourceFilters: this.topSources,
        selectedSource: this.selectedSource,
        authors: this.availableAuthors,
        selectedAuthor: this.selectedAuthor,
        config: this.newsConfig,
        themeConfig: this.activeThemeConfig,
        themes: this.availableThemes,
        availableThemes: this.availableThemes,
        dashboardUrl: '/dashboard',
        isPreviewMode: this.isPreviewMode,
        activeTheme: this.activeTheme,
        languages: this.languages,
        currentLocale: this.currentLocale,
        messages: this.messages,
        siteInfo: this.siteInfo,
        loading: this.loading,
        error: this.error
      }
    },
    postToThemeFrame(type) {
      const frame = this.$refs.themeFrame
      if (!frame || !frame.contentWindow) return
      const safePayload = JSON.parse(JSON.stringify(this.buildBridgePayload()))
      frame.contentWindow.postMessage({ type, payload: safePayload }, '*')
    },
    onExternalFrameLoad() {
      this.postToThemeFrame('utopia:init')
    },
    onThemeMessage(event) {
      const msg = event.data
      if (!msg || typeof msg !== 'object') return
      if (msg.type === 'utopia:preview-config') {
        const targetId = String(msg.theme_id || this.activeTheme || '').trim()
        if (targetId && msg.config && typeof msg.config === 'object') {
          this.previewConfigOverrides = {
            ...this.previewConfigOverrides,
            [targetId]: { ...msg.config }
          }
          this.postToThemeFrame('utopia:update')
        }
        return
      }
      const frame = this.$refs.themeFrame
      if (!frame || event.source !== frame.contentWindow) return
      switch (msg.type) {
        case 'utopia:ready':
          this.postToThemeFrame('utopia:init')
          break
        case 'utopia:controls-mounted':
          this.controlsMounted = msg.payload !== false
          break
        case 'utopia:open-dashboard':
          if (!this.isPreviewMode) {
            window.location.href = '/dashboard'
          }
          break
        case 'utopia:select-source':
          this.selectSource(String(msg.payload || ''))
          break
        case 'utopia:select-author':
          this.selectAuthor(String(msg.payload || ''))
          break
        case 'utopia:change-locale':
          this.changeLocale(String(msg.payload || 'en_US'))
          break
        case 'utopia:switch-theme':
          this.switchTheme(String(msg.payload || 'classic'))
          break
        case 'utopia:retry':
          this.fetchNews()
          break
      }
    },
    async fetchWithAuthRefresh(url) {
      const doReq = () => {
        const headers = {}
        const token = getStoredToken(ACCESS_KEY)
        if (token) headers.Authorization = `Bearer ${token}`
        return fetch(url, { headers })
      }
      let res = await doReq()
      if (res.status === 401) {
        const refreshed = await this.tryRefreshAccessToken()
        if (refreshed) {
          res = await doReq()
        }
      }
      return res
    },
    async fetchThemes() {
      try {
        const url = this.isPreviewMode ? '/api/newspaper/themes?include_disabled=1' : '/api/newspaper/themes'
        const res = await this.fetchWithAuthRefresh(url)
        if (res.ok) {
          const data = await res.json()
          if (Array.isArray(data.themes) && data.themes.length > 0) {
            this.availableThemes = data.themes
          }
          if (data.theme_configs && typeof data.theme_configs === 'object') {
            this.themeConfigs = data.theme_configs
          }
        }
      } catch {
        // fallback to builtin themes
      }
    },
    async fetchSiteInfo() {
      try {
        const res = await fetch('/api/common/site')
        if (res.ok) {
          this.siteInfo = { ...this.siteInfo, ...(await res.json()) }
          document.title = this.mastheadTitle
        }
      } catch {
        // retain defaults
      }
    },
    async fetchLocales() {
      try {
        const res = await fetch('/api/common/locales')
        if (res.ok) {
          const data = await res.json()
          this.languages = Array.isArray(data.languages) ? data.languages : []
          if (data.default_locale && !this.siteInfo.default_locale) {
            this.siteInfo.default_locale = data.default_locale
          }
          return
        }
      } catch {
        // fallback below
      }
      this.languages = [
        { code: 'en_US', name: 'English' },
        { code: 'zh_CN', name: '简体中文' },
        { code: 'zh_TW', name: '繁體中文' },
        { code: 'ja_JP', name: '日本語' },
        { code: 'ko_KR', name: '한국어' },
        { code: 'fr_FR', name: 'Français' },
        { code: 'de_DE', name: 'Deutsch' },
        { code: 'ru_RU', name: 'Русский' },
        { code: 'it_IT', name: 'Italiano' },
        { code: 'es_ES', name: 'Español' },
        { code: 'pt_PT', name: 'Português Europeu' },
        { code: 'pt_BR', name: 'Português do Brasil' }
      ]
    },
    resolveInitialLocale() {
      const available = new Set(this.languages.map((l) => l.code))
      const stored = localStorage.getItem('locale')
      if (stored && stored !== 'auto' && (available.size === 0 || available.has(stored))) {
        this.currentLocale = stored
        return
      }
      const nav = (navigator.language || '').toLowerCase().replace('_', '-')
      let guessed = this.siteInfo.default_locale || 'en_US'
      if (nav.startsWith('zh-tw') || nav.startsWith('zh-hk') || nav.startsWith('zh-mo') || nav.includes('hant')) guessed = 'zh_TW'
      else if (nav.startsWith('zh')) guessed = 'zh_CN'
      else if (nav.startsWith('ja')) guessed = 'ja_JP'
      else if (nav.startsWith('ko')) guessed = 'ko_KR'
      else if (nav.startsWith('fr')) guessed = 'fr_FR'
      else if (nav.startsWith('de')) guessed = 'de_DE'
      else if (nav.startsWith('ru')) guessed = 'ru_RU'
      else if (nav.startsWith('it')) guessed = 'it_IT'
      else if (nav.startsWith('es')) guessed = 'es_ES'
      else if (nav.startsWith('pt-br')) guessed = 'pt_BR'
      else if (nav.startsWith('pt')) guessed = 'pt_PT'
      else if (nav.startsWith('en')) guessed = 'en_US'
      if (available.size === 0 || available.has(guessed)) {
        this.currentLocale = guessed
        return
      }
      this.currentLocale = this.languages[0]?.code || 'en_US'
    },
    async loadMessages(locale) {
      const target = locale || 'en_US'
      document.documentElement.lang = target.replace('_', '-')
      try {
        const res = await fetch(`/api/common/i18n/${encodeURIComponent(target)}`)
        if (res.ok) {
          this.messages = await res.json()
          this.postToThemeFrame('utopia:update')
        }
      } catch {
        // keep current messages
      }
    },
    async changeLocale(locale) {
      this.currentLocale = locale
      localStorage.setItem('locale', locale)
      await this.loadMessages(locale)
    },
    switchTheme(mode) {
      if (!this.validThemeSet.has(mode)) return
      this.themeOverride = mode
      localStorage.setItem(THEME_STORAGE_KEY, mode)
      this.postToThemeFrame('utopia:update')
    },
    async selectSource(source) {
      let target = String(source || '').trim()
      if (target) {
        const matched = this.topSources.find((s) => s.id === target || s.label === target)
        if (matched) target = matched.id
      }
      if (this.selectedSource === target && !this.error) {
        if (this.selectedAuthor) {
          this.selectedAuthor = ''
          this.postToThemeFrame('utopia:update')
        }
        return
      }
      this.selectedSource = target
      this.selectedAuthor = ''
      await this.fetchNews()
    },
    selectAuthor(author) {
      const next = String(author || '').trim()
      if (this.selectedAuthor === next) return
      this.selectedAuthor = next
      this.postToThemeFrame('utopia:update')
    },
    async tryRefreshAccessToken() {
      const refreshToken = getStoredToken(REFRESH_KEY)
      if (!refreshToken) return false
      try {
        const res = await fetch('/api/auth/refresh', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ refresh_token: refreshToken })
        })
        if (!res.ok) return false
        const data = await res.json()
        if (!data || !data.token) return false
        saveRefreshedTokens(data)
        return true
      } catch {
        return false
      }
    },
    async fetchNews() {
      this.loading = true
      this.error = ''
      this.forbidden = false
      this.forbiddenMessage = ''

      try {
        const query = this.selectedSource
          ? `?source=${encodeURIComponent(this.selectedSource)}`
          : ''

        const res = await this.fetchWithAuthRefresh(`/api/newspaper/latest${query}`)
        if (res.status === 401) {
          clearStoredAuth()
          window.location.replace('/dashboard?redirect=/')
          return
        }

        if (res.status === 403) {
          this.forbidden = true
          try {
            const payload = await res.json()
            if (payload && payload.code) {
              this.forbiddenMessage = this.t(`error.${payload.code}`, this.t('newspaper.forbidden_desc', 'Access denied'))
            }
          } catch {
            // keep default forbidden description
          }
          return
        }

        if (!res.ok) {
          let errText = `HTTP ${res.status}`
          try {
            const payload = await res.json()
            if (payload && payload.code) {
              errText = this.t(`error.${payload.code}`, payload.code)
            }
          } catch {
            // keep status text
          }
          throw new Error(errText)
        }

        const data = await res.json()
        if (data.config) {
          this.newsConfig = { ...this.newsConfig, ...data.config }
        }
        if (Array.isArray(data.sources)) {
          this.sources = data.sources
        }
        if (Array.isArray(data.source_modules)) {
          this.sourceModules = data.source_modules
        } else {
          this.sourceModules = []
        }
        this.newsList = Array.isArray(data.news) ? data.news : []
        if (this.selectedAuthor && !this.availableAuthors.includes(this.selectedAuthor)) {
          this.selectedAuthor = ''
        }
        this.lastFetchedAt = new Date()
      } catch (err) {
        this.error = err?.message || this.t('newspaper.load_error', 'Failed to load articles')
      } finally {
        this.loading = false
        this.postToThemeFrame('utopia:update')
      }
    },
    async signOutAndRedirect() {
      const refreshToken = getStoredToken(REFRESH_KEY)
      const accessToken = getStoredToken(ACCESS_KEY)
      if (refreshToken) {
        try {
          const headers = { 'Content-Type': 'application/json' }
          if (accessToken) headers.Authorization = `Bearer ${accessToken}`
          await fetch('/api/auth/logout', {
            method: 'POST',
            headers,
            body: JSON.stringify({ refresh_token: refreshToken })
          })
        } catch {
          // ignore logout error
        }
      }
      clearStoredAuth()
      window.location.replace('/dashboard?redirect=/')
    }
  }
}
</script>
