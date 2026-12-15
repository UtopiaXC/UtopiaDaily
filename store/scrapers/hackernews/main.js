'use strict';

const crypto = require('node:crypto');

const UA = 'UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)';

async function readStdinJSON() {
    const chunks = [];
    for await (const chunk of process.stdin) {
        chunks.push(chunk);
    }
    const raw = Buffer.concat(chunks).toString('utf8').trim();
    return raw ? JSON.parse(raw) : {};
}

async function fetchJSON(url) {
    const res = await fetch(url, {
        headers: { 'User-Agent': UA },
        signal: AbortSignal.timeout(15000)
    });
    if (!res.ok) {
        throw new Error(`HTTP ${res.status} from ${url}`);
    }
    return await res.json();
}

async function mapLimit(items, limit, fn) {
    const results = new Array(items.length);
    let idx = 0;
    const workers = Array.from({ length: Math.min(limit, items.length) }, async () => {
        while (true) {
            const cur = idx++;
            if (cur >= items.length) break;
            try {
                results[cur] = await fn(items[cur]);
            } catch {
                results[cur] = null;
            }
        }
    });
    await Promise.all(workers);
    return results;
}

async function run() {
    const inp = await readStdinJSON();
    const taskId = String(inp.task_id || '').trim();
    const cfg = inp.config || {};

    let feedType = String(cfg.feed_type || 'topstories').trim();
    if (!['topstories', 'beststories', 'newstories'].includes(feedType)) {
        feedType = 'topstories';
    }
    const minScore = Number.isFinite(Number(cfg.min_score)) ? parseInt(String(cfg.min_score), 10) : 30;
    const maxItems = Number.isFinite(Number(cfg.max_items)) ? parseInt(String(cfg.max_items), 10) : 20;

    const ids = (await fetchJSON(`https://hacker-news.firebaseio.com/v0/${feedType}.json`)) || [];
    if (taskId === 'test') {
        process.stdout.write(JSON.stringify({ status: 'ok', message: `fetched ${ids.length} story IDs` }) + '\n');
        return;
    }

    const candidates = ids.slice(0, Math.min(ids.length, Math.max(maxItems * 3, 40)));
    const fetched = await mapLimit(candidates, 8, (sid) =>
        fetchJSON(`https://hacker-news.firebaseio.com/v0/item/${sid}.json`)
    );

    const out = [];
    for (let i = 0; i < candidates.length; i++) {
        const sid = candidates[i];
        const it = fetched[i];
        if (!it || it.dead || it.deleted) continue;
        const score = Number(it.score || 0);
        if (score < minScore) continue;
        const title = String(it.title || '').trim();
        if (!title) continue;

        const discuss = `https://news.ycombinator.com/item?id=${sid}`;
        const extUrl = String(it.url || discuss).trim();
        const text = String(it.text || '').trim();
        const descendants = Number(it.descendants || 0);
        const author = String(it.by || '').trim();
        const metaLine = `<p>Points: ${score} | Comments: ${descendants} | <a href="${discuss}" target="_blank" rel="noopener noreferrer">HN Discussion</a></p>`;
        const body = text ? `${metaLine}\n${text}` : metaLine;
        const summary = `Points: ${score} | Comments: ${descendants} | Author: ${author}`;
        const ts = Number(it.time || 0);
        const pub = ts > 0 ? new Date(ts * 1000).toISOString() : new Date().toISOString();
        const fp = crypto.createHash('sha256').update(`hackernews|${sid}`, 'utf8').digest('hex');

        out.push({
            title,
            summary,
            content: body,
            content_type: 'html',
            render_type: 'html',
            source: 'Hacker News',
            author,
            from_url: extUrl,
            published_at: pub,
            fingerprint: fp
        });
        if (maxItems > 0 && out.length >= maxItems) break;
    }

    process.stdout.write(JSON.stringify({ status: 'ok', data: out }) + '\n');
}

run().catch((err) => {
    process.stdout.write(JSON.stringify({ status: 'error', message: String(err && err.message ? err.message : err) }) + '\n');
});
