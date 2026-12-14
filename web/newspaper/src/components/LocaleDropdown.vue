<template>
  <div v-if="languages.length > 0" ref="root" class="ud-locale-wrap" :class="'variant-' + variant">
    <button
      type="button"
      class="ud-locale-trigger"
      :aria-expanded="open ? 'true' : 'false'"
      aria-haspopup="listbox"
      @click.stop="toggle"
    >
      <svg class="ud-locale-globe" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
        <circle cx="12" cy="12" r="9" />
        <path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18" />
      </svg>
      <span class="ud-locale-label">{{ activeLabel }}</span>
      <svg class="ud-locale-chev" :class="{ open }" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
        <path fill-rule="evenodd" d="M5.23 7.21a.75.75 0 0 1 1.06.02L10 11.168l3.71-3.938a.75.75 0 1 1 1.08 1.04l-4.25 4.5a.75.75 0 0 1-1.08 0l-4.25-4.5a.75.75 0 0 1 .02-1.06z" clip-rule="evenodd" />
      </svg>
    </button>

    <div v-if="open" class="ud-locale-menu" role="listbox">
      <button
        v-for="lang in languages"
        :key="lang.code"
        type="button"
        role="option"
        :aria-selected="lang.code === currentLocale ? 'true' : 'false'"
        class="ud-locale-item"
        :class="{ active: lang.code === currentLocale }"
        @click="choose(lang.code)"
      >
        <span>{{ lang.name }}</span>
        <span v-if="lang.code === currentLocale" class="ud-locale-dot"></span>
      </button>
    </div>
  </div>
</template>

<script>
export default {
  name: 'LocaleDropdown',
  props: {
    languages: { type: Array, default: () => [] },
    currentLocale: { type: String, default: '' },
    variant: { type: String, default: 'modern' }
  },
  emits: ['change'],
  data() {
    return {
      open: false
    }
  },
  computed: {
    activeLabel() {
      const found = (this.languages || []).find((l) => l.code === this.currentLocale)
      return found ? found.name : (this.currentLocale || 'Language')
    }
  },
  mounted() {
    document.addEventListener('click', this.onDocClick)
    document.addEventListener('keydown', this.onKeyDown)
  },
  unmounted() {
    document.removeEventListener('click', this.onDocClick)
    document.removeEventListener('keydown', this.onKeyDown)
  },
  methods: {
    toggle() {
      this.open = !this.open
    },
    choose(code) {
      this.open = false
      if (code !== this.currentLocale) {
        this.$emit('change', code)
      }
    },
    onDocClick(e) {
      const root = this.$refs.root
      if (root && !root.contains(e.target)) {
        this.open = false
      }
    },
    onKeyDown(e) {
      if (e.key === 'Escape') {
        this.open = false
      }
    }
  }
}
</script>
