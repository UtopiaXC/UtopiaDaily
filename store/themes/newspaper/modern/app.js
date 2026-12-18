(function () {
  var state = null;
  var localeMenuOpen = false;
  var themeMenuOpen = false;
  var expandedMap = {};

  if (typeof document !== 'undefined') {
    var preventPinch = function (e) { e.preventDefault(); };
    document.addEventListener('gesturestart', preventPinch, { passive: false });
    document.addEventListener('gesturechange', preventPinch, { passive: false });
    document.addEventListener('gestureend', preventPinch, { passive: false });
    document.addEventListener('touchmove', function (e) {
      if (e.touches && e.touches.length > 1) e.preventDefault();
    }, { passive: false });
  }

  function esc(raw) {
    return String(raw || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function safeUrl(raw) {
    var v = String(raw || '').trim();
    return v.indexOf('https://') === 0 || v.indexOf('http://') === 0 ? v : '';
  }

  function t(key, fallback) {
    if (state && state.messages && state.messages[key]) return state.messages[key];
    return fallback || key;
  }

  function sanitizeHtml(raw) {
    return String(raw || '')
      .replace(/<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>/gi, '')
      .replace(/\son[a-z]+\s*=\s*(['"]).*?\1/gi, '')
      .replace(/javascript:/gi, '');
  }

  function renderMd(raw) {
    var txt = esc(String(raw || '').replace(/\r\n/g, '\n'));
    txt = txt.replace(/!\[([^\]]*)\]\((https?:\/\/[^\s)]+)\)/g, function (_, alt, u) {
      return '<img src="' + esc(u) + '" alt="' + alt + '" loading="lazy" />';
    });
    txt = txt.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, function (_, label, u) {
      return '<a href="' + esc(u) + '" target="_blank" rel="noopener noreferrer">' + label + '</a>';
    });
    txt = txt.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
    txt = txt.replace(/`([^`]+)`/g, '<code>$1</code>');
    var paras = txt.split(/\n{2,}/);
    return paras.map(function (p) {
      return '<p>' + p.replace(/\n/g, '<br/>') + '</p>';
    }).join('');
  }

  function plainText(raw) {
    return String(raw || '')
      .replace(/!\[([^\]]*)\]\([^)]+\)/g, '$1')
      .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
      .replace(/[*_`>#]/g, '')
      .trim();
  }

  function formatTime(iso, localeTag) {
    if (!iso) return '';
    try {
      return new Date(iso).toLocaleString(localeTag || 'en-US', {
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false
      });
    } catch (_) {
      return String(iso);
    }
  }

  function isHtmlItem(item) {
    return item && (item.render_type === 'html' || item.content_type === 'html');
  }

  function allowTags(item, cfg) {
    return typeof (item && item.show_tags) === 'boolean' ? item.show_tags : (!cfg || cfg.show_tags !== false);
  }

  function allowAuthor(item, cfg) {
    return typeof (item && item.show_author) === 'boolean' ? item.show_author : (!cfg || cfg.show_author !== false);
  }

  function showSummary(item, cfg) {
    var allow = typeof (item && item.show_summary) === 'boolean' ? item.show_summary : Boolean(cfg && cfg.show_summary);
    return Boolean(allow && item && item.summary && item.summary !== item.content);
  }

  function attachmentsOf(item) {
    if (!item || !Array.isArray(item.attachments)) return [];
    var content = String(item.content || '');
    return item.attachments
      .filter(function (a) { return a && (!a.type || a.type === 'image'); })
      .map(function (a) { return safeUrl(a.url); })
      .filter(function (u) { return Boolean(u) && content.indexOf(u) === -1; });
  }

  function countArticleImages(item) {
    if (!item) return 0;
    var raw = String(item.content || '');
    var htmlImgs = raw.match(/<img\b/gi);
    var mdImgs = isHtmlItem(item) ? null : raw.match(/!\[[^\]]*\]\([^)]+\)/g);
    var extraAtts = isHtmlItem(item) ? 0 : attachmentsOf(item).length;
    return (htmlImgs ? htmlImgs.length : 0) + (mdImgs ? mdImgs.length : 0) + extraAtts;
  }

  function collapseInfo(item, cfg) {
    var enabled = typeof item.collapse_long_content === 'boolean'
      ? item.collapse_long_content
      : Boolean(cfg && cfg.collapse_long_content);
    var maxLen = typeof item.max_content_length === 'number'
      ? item.max_content_length
      : (Number(cfg && cfg.max_content_length) || 200);
    var maxImgs = typeof item.max_image_count === 'number'
      ? item.max_image_count
      : (Number(cfg && cfg.max_image_count) || 3);
    var bodyRaw = isHtmlItem(item)
      ? String(item.content || '').replace(/<[^>]+>/g, ' ')
      : String(item.content || item.summary || '');
    var plain = plainText(bodyRaw);
    var chars = Array.from ? Array.from(plain) : plain.split('');
    var textLen = chars.length;
    var imgCount = countArticleImages(item);
    var exceedsLen = maxLen > 0 && textLen > maxLen;
    var exceedsImgs = maxImgs > 0 && imgCount > maxImgs;
    var shouldCollapse = Boolean(enabled && (exceedsLen || exceedsImgs));
    var preview = '';
    if (shouldCollapse && textLen > 0) {
      preview = exceedsLen ? chars.slice(0, maxLen).join('').trim() + '...' : plain;
    }
    return { shouldCollapse: shouldCollapse, textLen: textLen, imgCount: imgCount, preview: preview };
  }

  function renderCard(item, sourceFallback, idxFallback) {
    var cfg = state.config || {};
    var localeTag = (state.currentLocale || 'en_US').replace('_', '-');
    var source = item.source || sourceFallback || '';
    var authorHtml = '';
    if (allowAuthor(item, cfg) && item.author && item.author !== source) {
      authorHtml = '<span class="modern-author">&middot; ' + esc(t('newspaper.author_prefix', 'By')) + ' ' + esc(item.author) + '</span>';
    }
    var tagsHtml = '';
    if (allowTags(item, cfg) && Array.isArray(item.tags) && item.tags.length > 0) {
      var seenTag = {};
      var chips = [];
      item.tags.forEach(function (tg) {
        var main = (tg && tg.tag) ? String(tg.tag).trim() : String(tg || '').trim();
        if (main && !seenTag[main]) {
          seenTag[main] = true;
          chips.push('<span class="modern-tag">#' + esc(main) + '</span>');
        }
        if (tg && Array.isArray(tg.keywords)) {
          tg.keywords.forEach(function (kw) {
            var k = String(kw || '').trim();
            if (k && !seenTag[k]) {
              seenTag[k] = true;
              chips.push('<span class="modern-tag" style="opacity:0.85;font-weight:400;">#' + esc(k) + '</span>');
            }
          });
        }
      });
      if (chips.length > 0) {
        tagsHtml = '<div class="modern-tags">' + chips.join('') + '</div>';
      }
    }
    var summaryHtml = '';
    if (item && item.show_summary_before_content && item.summary) {
      summaryHtml = '<div class="modern-ai-summary"><span class="modern-ai-badge">' + esc(t('newspaper.ai_summary_badge', 'AI Summary')) + '</span><p class="modern-ai-text">' + esc(plainText(item.summary)) + '</p></div>';
    } else if (showSummary(item, cfg)) {
      summaryHtml = '<p class="modern-summary">' + esc(plainText(item.summary)) + '</p>';
    }
    var quoteHtml = '';
    if (item.quotation && item.quotation.content) {
      quoteHtml = '<blockquote class="modern-quote"><strong>' + esc(t('newspaper.quote', 'Quote')) + ' ' + esc(item.quotation.from || source) + ':</strong> ' + esc(item.quotation.content) + '</blockquote>';
    }
    var bodySectionHtml = '';
    var cMeta = collapseInfo(item, cfg);
    var itemKey = String(item.id || (source + ':' + (idxFallback || 0)));
    var isCollapsed = cMeta.shouldCollapse && !expandedMap[itemKey];
    if (isCollapsed) {
      var hintText = t('newspaper.collapsed_hint', '{chars} chars · {images} images')
        .replace('{chars}', String(cMeta.textLen))
        .replace('{images}', String(cMeta.imgCount));
      bodySectionHtml =
        (cMeta.preview ? '<div class="modern-collapsed-preview">' + esc(cMeta.preview) + '</div>' : '') +
        '<div class="modern-collapse-bar">' +
        '<button type="button" class="modern-collapse-btn" data-toggle-collapse="' + esc(itemKey) + '">' + esc(t('newspaper.expand_content', 'Expand')) + '</button>' +
        '<span class="modern-collapse-meta">' + esc(hintText) + '</span>' +
        '</div>';
    } else {
      var bodyHtml = isHtmlItem(item)
        ? '<div class="modern-body">' + sanitizeHtml(item.content) + '</div>'
        : '<div class="modern-body">' + renderMd(item.content || item.summary || '') + '</div>';
      var attHtml = '';
      if (!isHtmlItem(item)) {
        var atts = attachmentsOf(item);
        if (atts.length > 0) {
          attHtml = '<div class="modern-attachments">' + atts.map(function (u) {
            return '<img src="' + esc(u) + '" loading="lazy" alt="' + esc(plainText(item.title)) + '" />';
          }).join('') + '</div>';
        }
      }
      var collapseBarHtml = cMeta.shouldCollapse
        ? '<div class="modern-collapse-bar"><button type="button" class="modern-collapse-btn" data-toggle-collapse="' + esc(itemKey) + '">' + esc(t('newspaper.collapse_content', 'Collapse')) + '</button></div>'
        : '';
      bodySectionHtml = bodyHtml + attHtml + collapseBarHtml;
    }
    var link = safeUrl(item.from_url);
    var footerHtml = link
      ? '<div class="modern-card-footer"><a href="' + esc(link) + '" target="_blank" rel="noopener noreferrer" class="modern-link"><span>' + esc(t('newspaper.original_link', 'Source Link')) + '</span><svg class="icon-svg" viewBox="0 0 24 24" fill="currentColor"><path d="M19 19H5V5h7V3H5a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7h-2v7zM14 3v2h3.59l-9.83 9.83 1.41 1.41L19 6.41V10h2V3h-7z"/></svg></a></div>'
      : '';

    return '<article class="modern-card">' +
      '<div class="modern-card-meta">' +
      (source ? '<span class="modern-source-tag">' + esc(source) + '</span>' : '') +
      '<span class="modern-time">' + esc(formatTime(item.datetime_released, localeTag)) + '</span>' +
      authorHtml +
      '</div>' +
      '<h3 class="modern-card-title">' + esc(plainText(item.title)) + '</h3>' +
      tagsHtml + summaryHtml + quoteHtml + bodySectionHtml + footerHtml +
      '</article>';
  }

  function render() {
    var root = document.getElementById('app');
    if (!root || !state) return;

    var cfg = state.config || {};
    var tc = state.themeConfig || {};
    root.style.setProperty('--ud-accent', tc.accent_color || '#2563eb');
    root.style.setProperty('--ud-controls-bg', tc.controls_bg || '#f8fafc');
    root.style.setProperty('--ud-controls-text', tc.controls_text || '#0f172a');

    var themes = Array.isArray(state.availableThemes) ? state.availableThemes : [];
    var themeSwitchHtml = '';
    if (cfg.allow_theme_switch && themes.length > 1) {
      var activeThemeObj = themes.find(function (th) { return th.theme_id === state.activeTheme; });
      var themeMenuHtml = themeMenuOpen
        ? '<div class="ud-locale-menu">' + themes.map(function (th) {
            var active = th.theme_id === state.activeTheme;
            return '<button type="button" class="ud-locale-item' + (active ? ' active' : '') + '" data-theme="' + esc(th.theme_id) + '"><span>' + esc(t(th.name, th.theme_id)) + '</span>' + (active ? '<span class="ud-locale-dot"></span>' : '') + '</button>';
          }).join('') + '</div>'
        : '';
      themeSwitchHtml = '<div class="ud-locale-wrap">' +
        '<button type="button" class="ud-locale-trigger" data-action="toggle-theme">' +
        '<svg class="ud-locale-globe" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M12 3a9 9 0 0 0 0 18c1.1 0 2-.9 2-2 0-.5-.2-1-.5-1.3-.3-.3-.5-.8-.5-1.3 0-1.1.9-2 2-2h2.4c2 0 3.6-1.6 3.6-3.6C21 6.7 17 3 12 3z"/><circle cx="8.5" cy="10.5" r="1" fill="currentColor"/><circle cx="12" cy="7.5" r="1" fill="currentColor"/><circle cx="15.5" cy="10.5" r="1" fill="currentColor"/></svg>' +
        '<span>' + esc(activeThemeObj ? t(activeThemeObj.name, activeThemeObj.theme_id) : (state.activeTheme || 'Theme')) + '</span>' +
        '<svg class="ud-locale-chev" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M5.23 7.21a.75.75 0 0 1 1.06.02L10 11.168l3.71-3.938a.75.75 0 1 1 1.08 1.04l-4.25 4.5a.75.75 0 0 1-1.08 0l-4.25-4.5a.75.75 0 0 1 .02-1.06z" clip-rule="evenodd"/></svg>' +
        '</button>' + themeMenuHtml + '</div>';
    }

    var langs = Array.isArray(state.languages) ? state.languages : [];
    var activeLang = langs.find(function (l) { return l.code === state.currentLocale; });
    var localeHtml = '';
    if (langs.length > 0) {
      var menuHtml = localeMenuOpen
        ? '<div class="ud-locale-menu">' + langs.map(function (l) {
            var active = l.code === state.currentLocale;
            return '<button type="button" class="ud-locale-item' + (active ? ' active' : '') + '" data-locale="' + esc(l.code) + '"><span>' + esc(l.name) + '</span>' + (active ? '<span class="ud-locale-dot"></span>' : '') + '</button>';
          }).join('') + '</div>'
        : '';
      localeHtml = '<div class="ud-locale-wrap">' +
        '<button type="button" class="ud-locale-trigger" data-action="toggle-locale">' +
        '<svg class="ud-locale-globe" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18"/></svg>' +
        '<span>' + esc(activeLang ? activeLang.name : (state.currentLocale || 'Language')) + '</span>' +
        '<svg class="ud-locale-chev" viewBox="0 0 20 20" fill="currentColor"><path fill-rule="evenodd" d="M5.23 7.21a.75.75 0 0 1 1.06.02L10 11.168l3.71-3.938a.75.75 0 1 1 1.08 1.04l-4.25 4.5a.75.75 0 0 1-1.08 0l-4.25-4.5a.75.75 0 0 1 .02-1.06z" clip-rule="evenodd"/></svg>' +
        '</button>' + menuHtml + '</div>';
    }

    var showDash = tc.show_dashboard_link !== false && String(tc.show_dashboard_link) !== 'false';
    var dashHtml = showDash
      ? '<button type="button" class="modern-dash-btn" data-action="open-dashboard"><svg class="icon-svg" viewBox="0 0 24 24" fill="currentColor"><path d="M3 13h8V3H3v10zm0 8h8v-6H3v6zm10 0h8V11h-8v10zm0-18v6h8V3h-8z"/></svg><span>' + esc(t('newspaper.dashboard_link', 'Dashboard')) + '</span></button>'
      : '';

    var topSources = Array.isArray(state.sourceFilters) && state.sourceFilters.length > 0
      ? state.sourceFilters
      : (Array.isArray(state.sources) ? state.sources.map(function (s) { return { id: s, label: s }; }) : []);
    var authors = Array.isArray(state.authors) ? state.authors : [];
    var selAuthor = String(state.selectedAuthor || '');
    var filterHtml = '';
    if (cfg.show_source_filter !== false && (topSources.length > 1 || state.selectedSource)) {
      filterHtml = '<nav class="modern-filter-wrap">' +
        '<button type="button" class="modern-filter-chip' + (state.selectedSource === '' ? ' active' : '') + '" data-source="">' + esc(t('newspaper.filter_all', 'All Sources')) + '</button>' +
        topSources.map(function (src) {
          var sid = String(src.id || '');
          var slabel = String(src.label || sid);
          return '<button type="button" class="modern-filter-chip' + (state.selectedSource === sid ? ' active' : '') + '" data-source="' + esc(sid) + '">' + esc(slabel) + '</button>';
        }).join('') +
        '</nav>';
      if (state.selectedSource && authors.length > 1) {
        filterHtml += '<nav class="modern-filter-wrap modern-filter-subwrap">' +
          '<span class="modern-filter-label">' + esc(t('newspaper.author_filter_label', 'Author')) + ':</span>' +
          '<button type="button" class="modern-filter-chip modern-filter-chip-sub' + (selAuthor === '' ? ' active' : '') + '" data-author="">' + esc(t('newspaper.filter_all_authors', 'All Authors')) + '</button>' +
          authors.map(function (au) {
            return '<button type="button" class="modern-filter-chip modern-filter-chip-sub' + (selAuthor === au ? ' active' : '') + '" data-author="' + esc(au) + '">' + esc(au) + '</button>';
          }).join('') +
          '</nav>';
      }
    }

    var contentHtml = '';
    var news = Array.isArray(state.news) ? state.news : [];
    if (state.loading) {
      contentHtml = '<div class="modern-state">' + esc(t('newspaper.loading', 'Loading articles...')) + '</div>';
    } else if (state.error) {
      contentHtml = '<div class="modern-state error"><p>' + esc(state.error) + '</p><button type="button" class="modern-retry-btn" data-action="retry">' + esc(t('newspaper.retry', 'Retry')) + '</button></div>';
    } else if (news.length === 0) {
      contentHtml = '<div class="modern-state">' + esc(t('newspaper.empty', 'No recent articles found')) + '</div>';
    } else if (cfg.sort === 'source' && state.groupedNews) {
      contentHtml = '<main>' + Object.keys(state.groupedNews).map(function (src) {
        var items = state.groupedNews[src] || [];
        return '<section class="modern-group"><div class="modern-group-header"><h2>' + esc(src) + '</h2><span class="modern-count">' + items.length + '</span></div><div class="modern-grid">' + items.map(function (it, idx) { return renderCard(it, src, idx); }).join('') + '</div></section>';
      }).join('') + '</main>';
    } else {
      contentHtml = '<main><div class="modern-grid">' + news.map(function (it, idx) { return renderCard(it, '', idx); }).join('') + '</div></main>';
    }

    root.innerHTML =
      '<header class="modern-topbar">' +
        '<div class="modern-topbar-inner">' +
          '<div class="modern-brand">' +
            '<h1 class="modern-title">' + esc(state.mastheadTitle || 'Utopia Daily') + '</h1>' +
            '<div class="modern-subtitle-row">' +
              '<span>' + esc(state.formattedCurrentDate || '') + '</span>' +
              (state.mastheadSubtitle ? '<span>&middot; ' + esc(state.mastheadSubtitle) + '</span>' : '') +
              (state.lastUpdatedText ? '<span>&middot; ' + esc(t('newspaper.updated_at', 'Updated')) + ' ' + esc(state.lastUpdatedText) + '</span>' : '') +
            '</div>' +
          '</div>' +
          '<div class="modern-controls">' + themeSwitchHtml + localeHtml + dashHtml + '</div>' +
        '</div>' +
        filterHtml +
      '</header>' +
      '<div class="modern-content">' + contentHtml + '</div>' +
      '<footer class="modern-footer">' + esc(t('newspaper.generated_by', 'Published by')) + ' ' + esc(state.footerPublisher || 'Utopia Daily') + ' &middot; ' + esc(state.formattedCurrentDate || '') + '</footer>';
  }

  document.addEventListener('click', function (e) {
    var btn = e.target.closest('button');
    if (!btn) {
      if (localeMenuOpen || themeMenuOpen) { localeMenuOpen = false; themeMenuOpen = false; render(); }
      return;
    }
    if (btn.dataset.action === 'toggle-theme') {
      e.stopPropagation();
      themeMenuOpen = !themeMenuOpen;
      localeMenuOpen = false;
      render();
      return;
    }
    if (btn.dataset.theme) {
      themeMenuOpen = false;
      parent.postMessage({ type: 'utopia:switch-theme', payload: btn.dataset.theme }, '*');
      return;
    }
    if (btn.dataset.action === 'toggle-locale') {
      e.stopPropagation();
      localeMenuOpen = !localeMenuOpen;
      themeMenuOpen = false;
      render();
      return;
    }
    if (btn.dataset.locale) {
      localeMenuOpen = false;
      parent.postMessage({ type: 'utopia:change-locale', payload: btn.dataset.locale }, '*');
      return;
    }
    if (btn.dataset.action === 'open-dashboard') {
      parent.postMessage({ type: 'utopia:open-dashboard' }, '*');
      return;
    }
    if (btn.dataset.source !== undefined) {
      parent.postMessage({ type: 'utopia:select-source', payload: btn.dataset.source }, '*');
      return;
    }
    if (btn.dataset.author !== undefined) {
      parent.postMessage({ type: 'utopia:select-author', payload: btn.dataset.author }, '*');
      return;
    }
    if (btn.dataset.toggleCollapse !== undefined) {
      var collapseKey = btn.dataset.toggleCollapse;
      expandedMap[collapseKey] = !expandedMap[collapseKey];
      render();
      return;
    }
    if (btn.dataset.action === 'retry') {
      parent.postMessage({ type: 'utopia:retry' }, '*');
    }
  });

  window.addEventListener('message', function (ev) {
    var msg = ev.data;
    if (!msg || typeof msg !== 'object') return;
    if (msg.type === 'utopia:init' || msg.type === 'utopia:update') {
      state = msg.payload || null;
      render();
      parent.postMessage({ type: 'utopia:controls-mounted', payload: true }, '*');
    }
  });

  parent.postMessage({ type: 'utopia:ready' }, '*');
})();
