<template>
  <div v-if="themes.length > 1" ref="root" class="ud-locale-wrap" :class="'variant-' + variant">
    <button
      type="button"
      class="ud-locale-trigger"
      :aria-expanded="open ? 'true' : 'false'"
      aria-haspopup="listbox"
      @click.stop="toggle"
    >
      <svg class="ud-locale-globe" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
        <path d="M12 3a9 9 0 0 0 0 18c1.1 0 2-.9 2-2 0-.5-.2-1-.5-1.3-.3-.3-.5-.8-.5-1.3 0-1.1.9-2 2-2h2.4c2 0 3.6-1.6 3.6-3.6C21 6.7 17 3 12 3z" />
        <circle cx="8.5" cy="10.5" r="1" fill="currentColor" />
        <circle cx="12" cy="7.5" r="1" fill="currentColor" />
        <circle cx="15.5" cy="10.5" r="1" fill="currentColor" />
      </svg>
      <span class="ud-locale-label">{{ activeLabel }}</span>
      <svg class="ud-locale-chev" :class="{ open }" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
        <path fill-rule="evenodd" d="M5.23 7.21a.75.75 0 0 1 1.06.02L10 11.168l3.71-3.938a.75.75 0 1 1 1.08 1.04l-4.25 4.5a.75.75 0 0 1-1.08 0l-4.25-4.5a.75.75 0 0 1 .02-1.06z" clip-rule="evenodd" />
      </svg>
    </button>

    <div v-if="open" class="ud-locale-menu" role="listbox">
      <button
        v-for="th in themes"
        :key="th.theme_id"
        type="button"
        role="option"
        :aria-selected="th.theme_id === activeTheme ? 'true' : 'false'"
        class="ud-locale-item"
        :class="{ active: th.theme_id === activeTheme }"
        @click="choose(th.theme_id)"
      >
        <span>{{ t(th.name, th.theme_id) }}</span>
        <span v-if="th.theme_id === activeTheme" class="ud-locale-dot"></span>
      </button>
    </div>
  </div>
</template>

<script>
export default {
  name: 'ThemeDropdown',
  props: {
    themes: { type: Array, default: () => [] },
    activeTheme: { type: String, default: '' },
    variant: { type: String, default: 'classic' },
    t: { type: Function, required: true }
  },
  emits: ['change'],
  data() {
    return {
      open: false
    }
  },
  computed: {
    activeLabel() {
      const found = (this.themes || []).find((th) => th.theme_id === this.activeTheme)
      return found ? this.t(found.name, found.theme_id) : (this.activeTheme || this.t('newspaper.theme_label', 'Theme'))
    }
  },
  mounted() {
    this._onDocClick = (e) => {
      if (this.open && this.$refs.root && !this.$refs.root.contains(e.target)) {
        this.open = false
      }
    }
    document.addEventListener('click', this._onDocClick)
  },
  unmounted() {
    if (this._onDocClick) {
      document.removeEventListener('click', this._onDocClick)
    }
  },
  methods: {
    toggle() {
      this.open = !this.open
    },
    choose(themeId) {
      this.open = false
      if (themeId !== this.activeTheme) {
        this.$emit('change', themeId)
      }
    }
  }
}
</script>
