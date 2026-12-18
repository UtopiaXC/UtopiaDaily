<template>
  <div class="paper-container" :style="controlsStyle">
    <header class="paper-header">
      <div class="classic-edition-bar">
        <span class="classic-edition-date">{{ formattedCurrentDate }}</span>
        <div class="top-actions">
          <ThemeDropdown
            v-if="config.allow_theme_switch && themeOptions.length > 1"
            :themes="themeOptions"
            :active-theme="activeTheme"
            variant="classic"
            :t="t"
            @change="$emit('switch-theme', $event)"
          />

          <LocaleDropdown
            :languages="languages"
            :current-locale="currentLocale"
            variant="classic"
            @change="$emit('change-locale', $event)"
          />

          <a v-if="showDashboardLink" href="/dashboard" class="dashboard-btn">
            <svg class="icon-svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <path d="M3 13h8V3H3v10zm0 8h8v-6H3v6zm10 0h8V11h-8v10zm0-18v6h8V3h-8z" />
            </svg>
            <span>{{ t('newspaper.dashboard_link', 'Dashboard') }}</span>
          </a>
        </div>
      </div>

      <h1 class="masthead-title">{{ mastheadTitle }}</h1>

      <div class="date-bar">
        <span v-if="mastheadSubtitle">{{ mastheadSubtitle }}</span>
        <span v-if="mastheadSubtitle && lastUpdatedText">&middot;</span>
        <span v-if="lastUpdatedText">{{ t('newspaper.updated_at', 'Updated') }} {{ lastUpdatedText }}</span>
      </div>
    </header>

    <div
      v-if="config.show_source_filter !== false && (normalizedSourceFilters.length > 1 || selectedSource !== '')"
      class="source-filter-container"
    >
      <nav class="source-filter-bar" aria-label="Sources">
        <button
          type="button"
          class="filter-pill"
          :class="{ active: selectedSource === '' }"
          @click="$emit('select-source', '')"
        >
          {{ t('newspaper.filter_all', 'All Sources') }}
        </button>
        <button
          v-for="src in normalizedSourceFilters"
          :key="src.id"
          type="button"
          class="filter-pill"
          :class="{ active: selectedSource === src.id }"
          @click="$emit('select-source', src.id)"
        >
          {{ src.label }}
        </button>
      </nav>

      <nav
        v-if="selectedSource !== '' && authors.length > 1"
        class="author-filter-bar"
        aria-label="Authors"
      >
        <span class="author-filter-label">{{ t('newspaper.author_filter_label', 'Author') }}:</span>
        <button
          type="button"
          class="filter-pill filter-pill-sub"
          :class="{ active: selectedAuthor === '' }"
          @click="$emit('select-author', '')"
        >
          {{ t('newspaper.filter_all_authors', 'All Authors') }}
        </button>
        <button
          v-for="au in authors"
          :key="au"
          type="button"
          class="filter-pill filter-pill-sub"
          :class="{ active: selectedAuthor === au }"
          @click="$emit('select-author', au)"
        >
          {{ au }}
        </button>
      </nav>
    </div>

    <div v-if="loading" class="state-box">
      {{ t('newspaper.loading', 'Loading articles...') }}
    </div>

    <div v-else-if="error" class="state-box error">
      <p>{{ error }}</p>
      <button type="button" class="retry-btn" @click="$emit('retry')">
        {{ t('newspaper.retry', 'Retry') }}
      </button>
    </div>

    <div v-else-if="newsList.length === 0" class="state-box">
      {{ t('newspaper.empty', 'No recent articles found') }}
    </div>

    <main v-else>
      <template v-if="config.sort === 'source'">
        <section v-for="(items, source) in groupedNews" :key="source" class="source-section">
          <h2 class="channel-title">
            <span>{{ t('newspaper.source_prefix', 'Source') }}: {{ source }}</span>
            <span class="channel-count">{{ items.length }}</span>
          </h2>

          <article v-for="(item, idx) in items" :key="item.id || idx" class="article-entry">
            <h3 class="news-title">{{ plainText(item.title) }}</h3>

            <div v-if="showTags(item) && item.tags && item.tags.length > 0" class="tags-container">
              <span
                v-for="(badge, idx) in flattenArticleTags(item.tags)"
                :key="idx"
                class="tag-badge"
                :style="badge.isSub ? 'opacity: 0.85; font-weight: 400;' : ''"
              >
                #{{ badge.text }}
              </span>
            </div>

            <p class="article-meta">
              <span>{{ formatTime(item.datetime_released) }}</span>
              <span v-if="showAuthor(item) && item.author && item.author !== source">
                &middot; {{ t('newspaper.author_prefix', 'By') }} {{ item.author }}
              </span>
            </p>

            <div v-if="showAISummaryBanner(item)" class="article-ai-summary">
              <span class="ai-summary-badge">{{ t('newspaper.ai_summary_badge', 'AI Summary') }}</span>
              <p class="ai-summary-text">{{ plainText(item.summary) }}</p>
            </div>
            <p v-else-if="showSummary(item)" class="article-summary">{{ plainText(item.summary) }}</p>

            <blockquote v-if="item.quotation && item.quotation.content" class="article-quote">
              <p>
                <strong>{{ t('newspaper.quote', 'Quote') }} {{ item.quotation.from || source }}:</strong>
                {{ item.quotation.content }}
              </p>
            </blockquote>

            <template v-if="shouldHideBody(item, source + ':' + idx)">
              <p v-if="collapseInfo(item).preview" class="article-collapsed-preview">{{ collapseInfo(item).preview }}</p>
              <div class="article-collapse-bar">
                <button
                  type="button"
                  class="article-collapse-btn"
                  @click="toggleExpand(item, source + ':' + idx)"
                >
                  {{ t('newspaper.expand_content', 'Expand') }}
                </button>
                <span class="article-collapse-meta">{{ collapsedHintText(collapseInfo(item)) }}</span>
              </div>
            </template>
            <template v-else>
              <div
                v-if="isHtml(item)"
                class="article-body"
                v-html="cleanHtml(item.content)"
              ></div>
              <div
                v-else
                class="article-body"
                v-html="mdHtml(item.content || item.summary || '')"
              ></div>

              <div v-if="!isHtml(item) && attachments(item).length > 0" class="article-attachments">
                <img
                  v-for="(att, aIdx) in attachments(item)"
                  :key="aIdx"
                  :src="att.url"
                  loading="lazy"
                  :alt="plainText(item.title)"
                />
              </div>

              <div v-if="collapseInfo(item).shouldCollapse" class="article-collapse-bar">
                <button
                  type="button"
                  class="article-collapse-btn"
                  @click="toggleExpand(item, source + ':' + idx)"
                >
                  {{ t('newspaper.collapse_content', 'Collapse') }}
                </button>
              </div>
            </template>

            <p v-if="safeUrl(item.from_url)" class="original-link-wrap">
              <a
                :href="safeUrl(item.from_url)"
                target="_blank"
                rel="noopener noreferrer"
                class="original-link"
              >
                <svg class="icon-svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                  <path d="M19 19H5V5h7V3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7h-2v7zM14 3v2h3.59l-9.83 9.83 1.41 1.41L19 6.41V10h2V3h-7z" />
                </svg>
                <span>{{ t('newspaper.original_link', 'Source Link') }}</span>
              </a>
            </p>

            <hr class="article-divider" />
          </article>
        </section>
      </template>

      <template v-else>
        <article v-for="(item, idx) in newsList" :key="item.id || idx" class="article-entry">
          <div v-if="item.source" class="article-source-kicker">{{ item.source }}</div>
          <h3 class="news-title">{{ plainText(item.title) }}</h3>

          <div v-if="showTags(item) && item.tags && item.tags.length > 0" class="tags-container">
            <span
              v-for="(badge, idx) in flattenArticleTags(item.tags)"
              :key="idx"
              class="tag-badge"
              :style="badge.isSub ? 'opacity: 0.85; font-weight: 400;' : ''"
            >
              #{{ badge.text }}
            </span>
          </div>

          <p class="article-meta">
            <span>{{ formatTime(item.datetime_released) }}</span>
            <span v-if="showAuthor(item) && item.author && item.author !== item.source">
              &middot; {{ t('newspaper.author_prefix', 'By') }} {{ item.author }}
            </span>
          </p>

          <div v-if="showAISummaryBanner(item)" class="article-ai-summary">
            <span class="ai-summary-badge">{{ t('newspaper.ai_summary_badge', 'AI Summary') }}</span>
            <p class="ai-summary-text">{{ plainText(item.summary) }}</p>
          </div>
          <p v-else-if="showSummary(item)" class="article-summary">{{ plainText(item.summary) }}</p>

          <blockquote v-if="item.quotation && item.quotation.content" class="article-quote">
            <p>
              <strong>{{ t('newspaper.quote', 'Quote') }} {{ item.quotation.from || item.source }}:</strong>
              {{ item.quotation.content }}
            </p>
          </blockquote>

          <template v-if="shouldHideBody(item, 'list:' + idx)">
            <p v-if="collapseInfo(item).preview" class="article-collapsed-preview">{{ collapseInfo(item).preview }}</p>
            <div class="article-collapse-bar">
              <button
                type="button"
                class="article-collapse-btn"
                @click="toggleExpand(item, 'list:' + idx)"
              >
                {{ t('newspaper.expand_content', 'Expand') }}
              </button>
              <span class="article-collapse-meta">{{ collapsedHintText(collapseInfo(item)) }}</span>
            </div>
          </template>
          <template v-else>
            <div
              v-if="isHtml(item)"
              class="article-body"
              v-html="cleanHtml(item.content)"
            ></div>
            <div
              v-else
              class="article-body"
              v-html="mdHtml(item.content || item.summary || '')"
            ></div>

            <div v-if="!isHtml(item) && attachments(item).length > 0" class="article-attachments">
              <img
                v-for="(att, aIdx) in attachments(item)"
                :key="aIdx"
                :src="att.url"
                loading="lazy"
                :alt="plainText(item.title)"
              />
            </div>

            <div v-if="collapseInfo(item).shouldCollapse" class="article-collapse-bar">
              <button
                type="button"
                class="article-collapse-btn"
                @click="toggleExpand(item, 'list:' + idx)"
              >
                {{ t('newspaper.collapse_content', 'Collapse') }}
              </button>
            </div>
          </template>

          <p v-if="safeUrl(item.from_url)" class="original-link-wrap">
            <a
              :href="safeUrl(item.from_url)"
              target="_blank"
              rel="noopener noreferrer"
              class="original-link"
            >
              <svg class="icon-svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                <path d="M19 19H5V5h7V3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7h-2v7zM14 3v2h3.59l-9.83 9.83 1.41 1.41L19 6.41V10h2V3h-7z" />
              </svg>
              <span>{{ t('newspaper.original_link', 'Source Link') }}</span>
            </a>
          </p>

          <hr class="article-divider" />
        </article>
      </template>
    </main>

    <footer class="paper-footer">
      {{ t('newspaper.generated_by', 'Published by') }} {{ footerPublisher }} &middot; {{ formattedCurrentDate }}
    </footer>
  </div>
</template>

<script>
import LocaleDropdown from '../components/LocaleDropdown.vue'
import ThemeDropdown from '../components/ThemeDropdown.vue'
import {
  sanitizeHttpUrl,
  renderMarkdown,
  stripMarkdownPlain,
  sanitizeRichHtml,
  isHtmlArticle,
  imageAttachments,
  shouldShowSummary,
  formatDateTime,
  normalizeThemeOptions,
  buildThemeControlVars,
  shouldShowDashboardLink,
  articleCollapseMeta
} from '../utils/render.js'

export default {
  name: 'ThemeClassic',
  components: { LocaleDropdown, ThemeDropdown },
  props: {
    mastheadTitle: String,
    mastheadSubtitle: String,
    footerPublisher: String,
    formattedCurrentDate: String,
    lastUpdatedText: String,
    newsList: Array,
    groupedNews: Object,
    sources: Array,
    sourceFilters: { type: Array, default: () => [] },
    selectedSource: String,
    authors: { type: Array, default: () => [] },
    selectedAuthor: { type: String, default: '' },
    config: Object,
    languages: Array,
    currentLocale: String,
    activeTheme: String,
    availableThemes: { type: Array, default: () => [] },
    themeConfig: { type: Object, default: () => ({}) },
    loading: Boolean,
    error: String,
    browserLocaleTag: String,
    t: Function
  },
  emits: ['select-source', 'select-author', 'change-locale', 'switch-theme', 'retry'],
  data() {
    return {
      expandedMap: {}
    }
  },
  computed: {
    themeOptions() {
      return normalizeThemeOptions(this.availableThemes)
    },
    normalizedSourceFilters() {
      if (Array.isArray(this.sourceFilters) && this.sourceFilters.length > 0) {
        return this.sourceFilters
      }
      return (this.sources || []).map((s) => ({ id: s, label: s }))
    },
    controlsStyle() {
      return buildThemeControlVars(this.themeConfig, {
        accent: '#111827',
        controlsBg: '#ffffff',
        controlsText: '#111827'
      })
    },
    showDashboardLink() {
      return shouldShowDashboardLink(this.themeConfig)
    }
  },
  methods: {
    isHtml: isHtmlArticle,
    attachments: imageAttachments,
    cleanHtml: sanitizeRichHtml,
    mdHtml: renderMarkdown,
    plainText: stripMarkdownPlain,
    safeUrl: sanitizeHttpUrl,
    showAISummaryBanner(item) {
      return Boolean(item && item.show_summary_before_content && item.summary);
    },
    showTags(item) {
      return typeof item?.show_tags === 'boolean' ? item.show_tags : this.config?.show_tags !== false;
    },
    showAuthor(item) {
      return typeof item?.show_author === 'boolean' ? item.show_author : this.config?.show_author !== false;
    },
    showSummary(item) {
      return shouldShowSummary(item, this.config)
    },
    flattenArticleTags(tags) {
      if (!Array.isArray(tags) || tags.length === 0) return [];
      const seen = new Set();
      const out = [];
      const push = (val, isSub) => {
        const t = String(val || '').trim();
        if (!t || seen.has(t)) return;
        seen.add(t);
        out.push({ text: t, isSub });
      };
      for (const tg of tags) {
        if (tg && tg.tag) push(tg.tag, false);
        if (tg && Array.isArray(tg.keywords)) {
          for (const kw of tg.keywords) push(kw, true);
        }
      }
      return out;
    },
    formatTime(iso) {
      return formatDateTime(iso, this.browserLocaleTag)
    },
    expandKey(item, fallbackKey) {
      return String(item?.id || fallbackKey || '')
    },
    collapseInfo(item) {
      return articleCollapseMeta(item, this.config)
    },
    shouldHideBody(item, fallbackKey) {
      const info = this.collapseInfo(item)
      return info.shouldCollapse && !this.expandedMap[this.expandKey(item, fallbackKey)]
    },
    toggleExpand(item, fallbackKey) {
      const k = this.expandKey(item, fallbackKey)
      this.expandedMap = { ...this.expandedMap, [k]: !this.expandedMap[k] }
    },
    collapsedHintText(info) {
      return this.t('newspaper.collapsed_hint', '{chars} chars · {images} images')
        .replace('{chars}', String(info.textLen || 0))
        .replace('{images}', String(info.imgCount || 0))
    }
  }
}
</script>

