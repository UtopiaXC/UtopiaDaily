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
    author: string;
    from_url: string;
    published_at: string;
    fingerprint: string;
    media: MediaItem[];
}

const FEED_URL = 'https://sspai.com/feed';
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
        .replace(/&#(\d+);/g, (_, d: string) => String.fromCodePoint(parseInt(d, 10)))
        .replace(/&#x([0-9a-fA-F]+);/g, (_, h: string) => String.fromCodePoint(parseInt(h, 16)));
}

function stripHtml(raw: string): string {
    return decodeEntities(raw).replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim();
}

function unwrapCdata(raw: string): string {
    const m = String(raw || '').trim().match(/^<!\[CDATA\[([\s\S]*?)\]\]>$/);
    return m ? m[1].trim() : decodeEntities(raw).trim();
}

function extractTag(block: string, names: string[]): string {
    for (const name of names) {
        const escaped = name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
        const re = new RegExp(`<${escaped}(?:\\s[^>]*)?>([\\s\\S]*?)<\\/${escaped}>`, 'i');
        const m = block.match(re);
        if (m && m[1] && m[1].trim()) {
            return unwrapCdata(m[1]);
        }
    }
    return '';
}

function parseDateISO(raw: string): string {
    const s = String(raw || '').trim();
    if (!s) return new Date().toISOString();
    const d = new Date(s);
    return Number.isNaN(d.getTime()) ? new Date().toISOString() : d.toISOString();
}

function extractImages(htmlText: string): MediaItem[] {
    const media: MediaItem[] = [];
    const imgRe = /<img\b[^>]+src\s*=\s*["']([^"']+)["']/gi;
    let m: RegExpExecArray | null;
    while ((m = imgRe.exec(htmlText)) !== null) {
        const u = m[1].trim();
        if (u.startsWith('http://') || u.startsWith('https://')) {
            media.push({ type: 'image', url: u });
            if (media.length >= 3) break;
        }
    }
    return media;
}

async function scrape(maxItems: number): Promise<ScrapedItem[]> {
    const res = await fetch(FEED_URL, {
        headers: { 'User-Agent': UA },
        signal: AbortSignal.timeout(25000)
    });
    if (!res.ok) {
        throw new Error(`HTTP ${res.status} from ${FEED_URL}`);
    }
    const xml = await res.text();
    const items: ScrapedItem[] = [];
    const itemRe = /<item\b[^>]*>([\s\S]*?)<\/item>/gi;
    let m: RegExpExecArray | null;
    while ((m = itemRe.exec(xml)) !== null) {
        const block = m[1];
        const title = stripHtml(extractTag(block, ['title']));
        const link = extractTag(block, ['link']);
        const content = extractTag(block, ['content:encoded', 'encoded', 'content', 'description']);
        const rawDesc = extractTag(block, ['description']) || content;
        const summary = stripHtml(rawDesc).slice(0, 240);
        const author = stripHtml(extractTag(block, ['dc:creator', 'creator', 'author']));
        const pub = parseDateISO(extractTag(block, ['pubDate', 'dc:date', 'date']));
        const guid = extractTag(block, ['guid']) || link || title;
        const fp = crypto.createHash('sha256').update(`sspai|${guid}`, 'utf8').digest('hex');
        const isHtml = (content || '').includes('<');

        items.push({
            title: title || link || '少数派',
            summary,
            content: content || summary,
            content_type: isHtml ? 'html' : 'markdown',
            render_type: isHtml ? 'html' : 'raw',
            source: '少数派',
            author,
            from_url: link,
            published_at: pub,
            fingerprint: fp,
            media: extractImages(content || '')
        });
        if (maxItems > 0 && items.length >= maxItems) break;
    }
    return items;
}

async function run(): Promise<void> {
    const inp = await readStdinJSON();
    const taskId = String(inp.task_id || '').trim();
    const cfg = (inp.config as Record<string, unknown>) || {};
    const maxItems = Number.isFinite(Number(cfg.max_items)) ? parseInt(String(cfg.max_items), 10) : 20;

    const data = await scrape(taskId === 'test' ? 5 : maxItems);
    if (taskId === 'test') {
        process.stdout.write(JSON.stringify({ status: 'ok', message: `fetched ${data.length} feed items` }) + '\n');
    } else {
        process.stdout.write(JSON.stringify({ status: 'ok', data }) + '\n');
    }
}

run().catch((err: unknown) => {
    const msg = err instanceof Error ? err.message : String(err);
    process.stdout.write(JSON.stringify({ status: 'error', message: msg }) + '\n');
});
