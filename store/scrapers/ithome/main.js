'use strict';

const crypto = require('node:crypto');

const FEED_URL = 'https://www.ithome.com/rss/';
const UA = 'UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)';

async function readStdinJSON() {
    const chunks = [];
    for await (const chunk of process.stdin) {
        chunks.push(chunk);
    }
    const raw = Buffer.concat(chunks).toString('utf8').trim();
    return raw ? JSON.parse(raw) : {};
}

function decodeEntities(str) {
    return String(str || '')
        .replace(/<!\[CDATA\[([\s\S]*?)\]\]>/g, '$1')
        .replace(/&amp;/g, '&')
        .replace(/&lt;/g, '<')
        .replace(/&gt;/g, '>')
        .replace(/&quot;/g, '"')
        .replace(/&#39;|&apos;/g, "'")
        .replace(/&#(\d+);/g, (_, d) => String.fromCodePoint(parseInt(d, 10)))
        .replace(/&#x([0-9a-fA-F]+);/g, (_, h) => String.fromCodePoint(parseInt(h, 16)));
}

function stripHtml(raw) {
    return decodeEntities(raw).replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim();
}

function unwrapCdata(raw) {
    const m = String(raw || '').trim().match(/^<!\[CDATA\[([\s\S]*?)\]\]>$/);
    return m ? m[1].trim() : decodeEntities(raw).trim();
}

function extractTag(block, names) {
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

function parseDateISO(raw) {
    const s = String(raw || '').trim();
    if (!s) return new Date().toISOString();
    const d = new Date(s);
    return Number.isNaN(d.getTime()) ? new Date().toISOString() : d.toISOString();
}

async function scrape(maxItems) {
    const res = await fetch(FEED_URL, {
        headers: { 'User-Agent': UA },
        signal: AbortSignal.timeout(25000)
    });
    if (!res.ok) {
        throw new Error(`HTTP ${res.status} from ${FEED_URL}`);
    }
    const xml = await res.text();
    const items = [];
    const itemRe = /<item\b[^>]*>([\s\S]*?)<\/item>/gi;
    let m;
    while ((m = itemRe.exec(xml)) !== null) {
        const block = m[1];
        const title = stripHtml(extractTag(block, ['title']));
        const link = extractTag(block, ['link']);
        const content = extractTag(block, ['content:encoded', 'encoded', 'description']);
        const rawDesc = extractTag(block, ['description']) || content;
        const summary = stripHtml(rawDesc).slice(0, 240);
        const author = stripHtml(extractTag(block, ['dc:creator', 'creator', 'author']));
        const pub = parseDateISO(extractTag(block, ['pubDate', 'dc:date', 'date']));
        const guid = extractTag(block, ['guid']) || link || title;
        const fp = crypto.createHash('sha256').update(`ithome|${guid}`, 'utf8').digest('hex');
        const isHtml = (content || '').includes('<');

        items.push({
            title: title || link || 'IT之家',
            summary,
            content: content || summary,
            content_type: isHtml ? 'html' : 'markdown',
            render_type: isHtml ? 'html' : 'raw',
            source: 'IT之家',
            author,
            from_url: link,
            published_at: pub,
            fingerprint: fp
        });
        if (maxItems > 0 && items.length >= maxItems) break;
    }
    return items;
}

async function run() {
    const inp = await readStdinJSON();
    const taskId = String(inp.task_id || '').trim();
    const cfg = inp.config || {};
    const maxItems = Number.isFinite(Number(cfg.max_items)) ? parseInt(String(cfg.max_items), 10) : 20;

    const data = await scrape(taskId === 'test' ? 5 : maxItems);
    if (taskId === 'test') {
        process.stdout.write(JSON.stringify({ status: 'ok', message: `fetched ${data.length} feed items` }) + '\n');
    } else {
        process.stdout.write(JSON.stringify({ status: 'ok', data }) + '\n');
    }
}

run().catch((err) => {
    process.stdout.write(JSON.stringify({ status: 'error', message: String(err && err.message ? err.message : err) }) + '\n');
});
