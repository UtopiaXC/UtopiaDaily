export function formatBytes(bytes, fallbackText) {
    const b = Number(bytes) || 0;
    if (b <= 0) return fallbackText || '-';
    if (b >= 1024 * 1024 * 1024) {
        return (b / (1024 * 1024 * 1024)).toFixed(2) + ' GB';
    }
    if (b >= 1024 * 1024) {
        return (b / (1024 * 1024)).toFixed(1) + ' MB';
    }
    if (b >= 1024) {
        return (b / 1024).toFixed(0) + ' KB';
    }
    return b + ' B';
}

export function formatDateTime(iso) {
    if (!iso) return '-';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return iso;
    return d.toLocaleString();
}

export function isJobIndeterminate(job) {
    if (!job || job.status !== 'running') return false;
    return Boolean(job.indeterminate) || Number(job.percent) < 0;
}

export function jobBarWidth(job) {
    if (!job) return '0%';
    if (job.status === 'completed') return '100%';
    const pct = Number(job.percent);
    if (Number.isNaN(pct) || pct < 0) return '0%';
    return Math.min(100, Math.max(0, pct)).toFixed(1) + '%';
}

export function jobBarColorClass(job) {
    switch (job?.status) {
        case 'completed':
            return 'bg-emerald-600 dark:bg-emerald-500';
        case 'failed':
            return 'bg-rose-600 dark:bg-rose-500';
        case 'cancelled':
            return 'bg-slate-400 dark:bg-slate-600';
        default:
            return 'bg-blue-600 dark:bg-blue-500';
    }
}

export function jobStageBadgeClass(job) {
    switch (job?.status) {
        case 'completed':
            return 'bg-emerald-50 text-emerald-700 border-emerald-200 dark:bg-emerald-950/40 dark:text-emerald-300 dark:border-emerald-900';
        case 'failed':
            return 'bg-rose-50 text-rose-700 border-rose-200 dark:bg-rose-950/40 dark:text-rose-300 dark:border-rose-900';
        case 'cancelled':
            return 'bg-slate-100 text-slate-600 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700';
        default:
            return 'bg-blue-50 text-blue-700 border-blue-200 dark:bg-blue-950/40 dark:text-blue-300 dark:border-blue-900';
    }
}

export function formatJobProgressSummary(job, t) {
    if (!job) return '';
    const parts = [];
    const pct = Number(job.percent);
    if (job.status === 'completed') {
        parts.push('100%');
    } else if (!isJobIndeterminate(job) && !Number.isNaN(pct) && pct >= 0) {
        parts.push(Math.min(100, Math.max(0, pct)).toFixed(1) + '%');
    }
    if (job.total_bytes > 0) {
        parts.push(`${formatBytes(job.completed_bytes)} / ${formatBytes(job.total_bytes)}`);
    } else if (job.completed_bytes > 0) {
        parts.push(formatBytes(job.completed_bytes));
    }
    if (parts.length === 0 && job.status === 'running') {
        return t('classification.job_calculating');
    }
    return parts.join(' · ');
}
