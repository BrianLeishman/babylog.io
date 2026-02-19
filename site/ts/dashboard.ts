import { getEntries } from './api';
import type { Entry } from './api';

function formatTime(iso: string): string {
    const d = new Date(iso);
    return d.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });
}

function feedingDuration(e: Entry): number {
    if (!e.start_time || !e.end_time) return 0;
    return Math.round((new Date(e.end_time).getTime() - new Date(e.start_time).getTime()) / 60000);
}

function renderTimeline(feedings: Entry[], diapers: Entry[]): string {
    const all = [
        ...feedings.map(e => ({ ...e, _type: 'feeding' as const })),
        ...diapers.map(e => ({ ...e, _type: 'diaper' as const })),
    ].sort((a, b) => b.created_at.localeCompare(a.created_at));

    if (all.length === 0) {
        return '';
    }

    return all.map(e => {
        let icon: string, color: string, body: string;

        if (e._type === 'feeding') {
            icon = 'fa-baby';
            color = 'primary';
            const dur = feedingDuration(e);
            const durText = dur > 0 ? `${dur} min` : 'in progress';
            body = `
                <div class="fw-semibold">${e.side === 'left' ? 'Left' : 'Right'} side</div>
                <div class="small text-body-secondary mt-1">${durText}</div>
                ${e.notes ? `<div class="small text-body-secondary">${e.notes}</div>` : ''}`;
        } else {
            icon = 'fa-baby-carriage';
            color = e.diaper_type === 'poop' || e.diaper_type === 'both' ? 'warning' : 'info';
            const typeLabel = e.diaper_type === 'both' ? 'Poop + Pee' : e.diaper_type === 'poop' ? 'Poop' : 'Pee';
            body = `
                <div class="fw-semibold">${typeLabel}</div>
                ${e.notes ? `<div class="small text-body-secondary">${e.notes}</div>` : ''}`;
        }

        return `
            <div class="d-flex gap-3 mb-3">
                <div class="d-flex flex-column align-items-center" style="width:32px">
                    <div class="rounded-circle bg-${color}-subtle text-${color} d-flex align-items-center justify-content-center" style="width:32px;height:32px">
                        <i class="fa-solid ${icon} fa-sm"></i>
                    </div>
                    <div class="flex-grow-1 border-start mt-1 mb-0" style="width:0"></div>
                </div>
                <div class="flex-grow-1 pb-2">
                    <div class="text-body-secondary small mb-1">${formatTime(e.created_at)}</div>
                    ${body}
                </div>
            </div>`;
    }).join('');
}

function fmtDate(d: Date): string {
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

let selectedDate: Date = new Date();

export async function renderDashboard(container: HTMLElement): Promise<void> {
    container.innerHTML = '<p class="text-body-secondary">Loading...</p>';

    const now = new Date();
    const today = fmtDate(selectedDate);
    const isToday = fmtDate(now) === today;

    const [feedings, diapers] = await Promise.all([
        getEntries('feeding', today, today),
        getEntries('diaper', today, today),
    ]);

    // Feeding stats
    const leftCount = feedings.filter(e => e.side === 'left').length;
    const rightCount = feedings.filter(e => e.side === 'right').length;
    const totalMinutes = feedings.reduce((s, e) => s + feedingDuration(e), 0);
    const hours = Math.floor(totalMinutes / 60);
    const mins = totalMinutes % 60;
    const timeStr = hours > 0 ? `${hours}h ${mins}m` : `${mins}m`;

    // Diaper stats
    const poopCount = diapers.filter(e => e.diaper_type === 'poop' || e.diaper_type === 'both').length;
    const peeCount = diapers.filter(e => e.diaper_type === 'pee' || e.diaper_type === 'both').length;

    const displayDate = selectedDate.toLocaleDateString(undefined, { weekday: 'short', month: 'short', day: 'numeric', year: 'numeric' });

    container.innerHTML = `
        <div class="d-flex align-items-center justify-content-center gap-3 mb-4">
            <button class="btn btn-outline-secondary btn-sm" id="date-prev" aria-label="Previous day"><i class="fa-solid fa-chevron-left"></i></button>
            <input type="date" class="form-control form-control-sm" id="date-picker" value="${today}" max="${fmtDate(now)}" style="width:auto;">
            <button class="btn btn-outline-secondary btn-sm" id="date-next" aria-label="Next day" ${isToday ? 'disabled' : ''}><i class="fa-solid fa-chevron-right"></i></button>
            ${isToday ? '' : '<button class=\'btn btn-outline-primary btn-sm\' id=\'date-today\'>Today</button>'}
        </div>
        <div class="row g-4">
            <div class="col-md-4">
                <div class="card text-center">
                    <div class="card-body">
                        <div class="text-body-secondary small">Feedings ${isToday ? 'Today' : displayDate}</div>
                        <div class="fs-2 fw-bold">${feedings.length || '-'}</div>
                        <div class="text-body-secondary small">L: ${leftCount} · R: ${rightCount}</div>
                    </div>
                </div>
            </div>
            <div class="col-md-4">
                <div class="card text-center">
                    <div class="card-body">
                        <div class="text-body-secondary small">Total Feeding Time</div>
                        <div class="fs-2 fw-bold">${totalMinutes > 0 ? timeStr : '-'}</div>
                    </div>
                </div>
            </div>
            <div class="col-md-4">
                <div class="card text-center">
                    <div class="card-body">
                        <div class="text-body-secondary small">Diaper Changes</div>
                        <div class="fs-2 fw-bold">${diapers.length || '-'}</div>
                        <div class="text-body-secondary small">Poop: ${poopCount} · Pee: ${peeCount}</div>
                    </div>
                </div>
            </div>
            <div class="col-12">
                ${(feedings.length + diapers.length) > 0
                    ? renderTimeline(feedings, diapers)
                    : `<p class="text-body-secondary text-center">Nothing logged ${isToday ? 'today' : 'this day'}.</p>`}
            </div>
        </div>`;

    // Date navigation
    const refresh = async () => renderDashboard(container);
    document.getElementById('date-prev')?.addEventListener('click', () => {
        selectedDate.setDate(selectedDate.getDate() - 1);
        void refresh();
    });
    document.getElementById('date-next')?.addEventListener('click', () => {
        selectedDate.setDate(selectedDate.getDate() + 1);
        void refresh();
    });
    document.getElementById('date-today')?.addEventListener('click', () => {
        selectedDate = new Date();
        void refresh();
    });
    document.getElementById('date-picker')?.addEventListener('change', e => {
        const val = (e.target as HTMLInputElement).value;
        if (val) {
            const [y, m, d] = val.split('-').map(Number);
            selectedDate = new Date(y, m - 1, d);
            void refresh();
        }
    });
}
