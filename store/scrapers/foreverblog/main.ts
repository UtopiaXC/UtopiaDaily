import crypto from 'node:crypto';

interface MediaItem {
    type: string;
    url: string;
}

interface ScrapedItem {
    title: string;
    summary: string;
    content: string;
    content_type: string;
    render_type: string;
    source: string;
    author?: string;
    from_url: string;
    published_at: string;
    fingerprint: string;
    media?: MediaItem[];
}

const DEFAULT_URL = 'https://www.foreverblog.cn/feeds.html';
const UA = 'UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)';

async function readStdinJSON(): Promise<Record<string, unknown>> {
    const chunks: Buffer[] = [];
    for await (const chunk of process.stdin) {
        chunks.push(Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk));
    }
    const raw = Buffer.concat(chunks).toString('utf8').trim();
    return raw ? JSON.parse(raw) : {};
}

function decodeEntities(str: string): string {
    return String(str || '')
        .replace(/<!\[CDATA\[([\s\S]*?)\]\]>/g, '$1')
        .replace(/&amp;/g, '&')
        .replace(/&lt;/g, '<')
        .replace(/&gt;/g, '>')
        .replace(/&quot;/g, '"')
        .replace(/&#39;|&apos;/g, "'")
        .replace(/&nbsp;/g, ' ')
        .replace(/&#(\d+);/g, (_, d: string) => String.fromCodePoint(parseInt(d, 10)))
        .replace(/&#x([0-9a-fA-F]+);/g, (_, h: string) => String.fromCodePoint(parseInt(h, 16)));
}

function stripTags(raw: string): string {
    return decodeEntities(raw).replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim();
}

function parseDateISO(raw: string): string {
    const s = String(raw || '').trim();
    if (!s) return new Date().toISOString();
    const d = new Date(s.includes('T') ? s : s.replace(' ', 'T') + (s.endsWith('Z') || s.includes('+') ? '' : '+08:00'));
    if (!Number.isNaN(d.getTime())) return d.toISOString();
    const d2 = new Date(s);
    return Number.isNaN(d2.getTime()) ? new Date().toISOString() : d2.toISOString();
}

function parseAttr(attrs: string, name: string): string {
    const re = new RegExp(`${name}\\s*=\\s*(?:"([^"]*)"|'([^']*)')`, 'i');
    const m = attrs.match(re);
    return decodeEntities(m ? (m[1] ?? m[2] ?? '') : '').trim();
}

function parseForeverBlogHTML(htmlText: string, maxItems: number): ScrapedItem[] {
    const out: ScrapedItem[] = [];
    const rowRe = /<(article|div|li)\b([^>]*\bclass\s*=\s*["'][^"']*\bfeed-row\b[^"']*["'][^>]*)>([\s\S]*?)<\/\1>/gi;
    let m: RegExpExecArray | null;

    while ((m = rowRe.exec(htmlText)) !== null) {
        const attrs = m[2];
        const block = m[3];
        const feedId = parseAttr(attrs, 'data-feed-id');
        const category = parseAttr(attrs, 'data-category');

        const articleMatch = block.match(/class\s*=\s*["'][^"']*\bfeed-row__article\b[^"']*["'][^>]*>([\s\S]*?)(?=class\s*=\s*["'][^"']*\bfeed-row__|$)/i);
        const articleSeg = articleMatch ? articleMatch[1] : block;
        const linkMatch = articleSeg.match(/<a\b([^>]*)>([\s\S]*?)<\/a>/i);
        const url = linkMatch ? parseAttr(linkMatch[1], 'href') : '';
        const title = linkMatch ? stripTags(linkMatch[2]) : '';
        if (!title && !url) continue;

        const summaryMatch = articleSeg.match(/<p\b[^>]*>([\s\S]*?)<\/p>/i);
        const summary = summaryMatch ? stripTags(summaryMatch[1]) : '';

        const blogMatch = block.match(/class\s*=\s*["'][^"']*\bfeed-row__blog\b[^"']*["'][^>]*>[\s\S]*?<a\b[^>]*>([\s\S]*?)<\/a>/i);
        const author = blogMatch ? stripTags(blogMatch[1]) : '';

        const topics: string[] = [];
        if (category) topics.push(category);
        const topicRe = /class\s*=\s*["'][^"']*\btopic-label\b[^"']*["'][^>]*>([\s\S]*?)<\/span>/gi;
        let tm: RegExpExecArray | null;
        while ((tm = topicRe.exec(block)) !== null) {
            const t = stripTags(tm[1]);
            if (t && !topics.includes(t)) topics.push(t);
        }

        const timeMatch = block.match(/<time\b[^>]*>([\s\S]*?)<\/time>/i);
        const timeStr = timeMatch ? stripTags(timeMatch[1]) : '';

        const imgMatch = block.match(/<img\b[^>]*src\s*=\s*["'](https?:\/\/[^"']+)["']/i);
        const imgUrl = imgMatch ? imgMatch[1].trim() : '';

        const parts: string[] = [];
        if (summary) parts.push(summary);
        if (author) parts.push('博客: ' + author);
        if (topics.length > 0) parts.push('分类: ' + topics.join(' / '));

        const fpKey = feedId || url || title;
        const fp = crypto.createHash('sha256').update(`foreverblog|${fpKey}`, 'utf8').digest('hex');

        const item: ScrapedItem = {
            title: title || url,
            summary: summary.slice(0, 220),
            content: parts.join('\n\n') || title || url,
            content_type: 'markdown',
            render_type: 'raw',
            source: '十年之约',
            author,
            from_url: url,
            published_at: parseDateISO(timeStr),
            fingerprint: fp
        };
        if (imgUrl) {
            item.media = [{ type: 'image', url: imgUrl }];
        }
        out.push(item);
        if (maxItems > 0 && out.length >= maxItems) break;
    }
    return out;
}

function extractXmlTag(block: string, names: string[]): string {
    for (const name of names) {
        const re = new RegExp(`<${name}(?:\\s[^>]*)?>([\\s\\S]*?)<\\/${name}>`, 'i');
        const m = block.match(re);
        if (m && m[1]) return decodeEntities(m[1]).trim();
    }
    return '';
}

function parseXMLFallback(xmlText: string, maxItems: number): ScrapedItem[] {
    const out: ScrapedItem[] = [];
    const entryRe = /<(?:item|entry)\b[^>]*>([\s\S]*?)<\/(?:item|entry)>/gi;
    let m: RegExpExecArray | null;
    while ((m = entryRe.exec(xmlText)) !== null) {
        const block = m[1];
        const title = stripTags(extractXmlTag(block, ['title']));
        let link = extractXmlTag(block, ['link']);
        if (!link) {
            const hrefM = block.match(/<link\b[^>]*href\s*=\s*["']([^"']+)["']/i);
            if (hrefM) link = decodeEntities(hrefM[1]).trim();
        }
        const desc = stripTags(extractXmlTag(block, ['description', 'summary', 'content']));
        const pub = extractXmlTag(block, ['pubDate', 'published', 'updated']);
        if (!title && !link) continue;
        const fp = crypto.createHash('sha256').update(`foreverblog|${link || title}`, 'utf8').digest('hex');
        out.push({
            title: title || link,
            summary: desc.slice(0, 220),
            content: desc || title,
            content_type: 'markdown',
            render_type: 'raw',
            source: '十年之约',
            from_url: link,
            published_at: parseDateISO(pub),
            fingerprint: fp
        });
        if (maxItems > 0 && out.length >= maxItems) break;
    }
    return out;
}

async function scrape(rawUrl: string, maxItems: number): Promise<ScrapedItem[]> {
    let url = String(rawUrl || '').trim();
    if (!url || url === 'https://www.foreverblog.cn/feeds.xml') {
        url = DEFAULT_URL;
    }
    const res = await fetch(url, {
        headers: { 'User-Agent': UA },
        signal: AbortSignal.timeout(25000)
    });
    if (!res.ok) {
        throw new Error(`HTTP ${res.status} from ${url}`);
    }
    const text = (await res.text()).trimStart();
    const head = text.slice(0, 400).toLowerCase();
    if (text.startsWith('<') && (head.includes('<rss') || head.includes('<feed') || head.startsWith('<?xml'))) {
        return parseXMLFallback(text, maxItems);
    }
    return parseForeverBlogHTML(text, maxItems);
}

async function run(): Promise<void> {
    const inp = await readStdinJSON();
    const taskId = String(inp.task_id || '').trim();
    const cfg = (inp.config as Record<string, unknown>) || {};
    const maxItems = Number.isFinite(Number(cfg.max_items)) ? parseInt(String(cfg.max_items), 10) : 20;

    const data = await scrape(String(cfg.feed_url || ''), taskId === 'test' ? 5 : maxItems);
    if (taskId === 'test') {
        process.stdout.write(JSON.stringify({ status: 'ok', message: `fetched ${data.length} foreverblog posts` }) + '\n');
    } else {
        process.stdout.write(JSON.stringify({ status: 'ok', data }) + '\n');
    }
}

run().catch((err: unknown) => {
    const msg = err instanceof Error ? err.message : String(err);
    process.stdout.write(JSON.stringify({ status: 'error', message: msg }) + '\n');
});
