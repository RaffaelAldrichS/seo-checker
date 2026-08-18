# Design System: Baseline (Compact)

> Website Performance Observability — single-user SaaS wrapping PSI/Lighthouse.
> Interface = precision measurement instrument, not SaaS admin template.
> Feel: **Quietly precise.**

---

## 1. Taste Config (v2)

```text
DESIGN_VARIANCE=7   asymmetrical proportions, varied section sizes, editorial layouts
MOTION_INTENSITY=5  motion = function (progress, state change, chart draw); no decor animation
VISUAL_DENSITY=6    medium-high info density, low noise, intentional whitespace
```

**Avoid:** equal-width card grids, identical section padding, centered hero, dashboard-template compositions, floating parallax/particles.

---

## 2. Brand

- **Name:** Baseline · **Descriptor:** Website Performance Observability
- **Message:** "Know when your website drifts." — establish baseline, show movement toward/away.
- **Metaphor:** BASELINE → MEASURE → SIGNAL → DRIFT → ACTION
- **Personality (0-10):** technical 9, professional 9, data-driven 10, minimal 8, premium 8, playful 2, enterprise 6, dev-oriented 9.
- Category data must stay visible; design must answer: current state → what changed → why → what to check next.

---

## 3. Color System (dark neutral + one accent)

```text
Obsidian Canvas   #0B0F0D     Primary Text   #F2F5F3
Primary Surface   #111614     Secondary Text #A4ADA7
Secondary Surface #151A17     Muted Text     #737C76
Elevated Surface  #1A201D     Structural Border #28302B
                              Subtle Border     #1E2521
Signal Green      #B8E986     Signal Green Dark #8DB95B
```

**Semantic (status ONLY, never decorative):**
```text
Good/Success   #B8E986
Warning        #E8C766
Error/Critical #F07C67
Neutral/Pending #8B9490
```

## Category visualization
4 categories distinguishable WITHOUT rainbow brand:
- Series emphasis: Signal Green = selected category; secondary series = neutral white/gray.
- Chart treatment: Performance=solid, Accessibility=dashed, Best Practices=dotted, SEO=thin solid.
- Differentiate via line style, labels, icons, position.

---

## 4. Typography

- **Geist Sans:** titles, nav, labels, buttons, descriptions, table content.
- **Geist Mono:** scores, timestamps, audit IDs, metric values, URLs, technical metadata.

```text
Display/Hero 64-80px · Page Heading 36-48px · Section 20-24px · Card 14-16px
Body 14-16px · Metadata 11-13px · Technical Label 10-12px
```

Use typographic contrast instead of containers.

---

## 5. Layout & Shell

- Desktop: sidebar **236px** + main content, outer padding 32px, section gap 24-40px.
- Tablet: sidebar collapses, padding 24px.
- Mobile: top nav, no sidebar, padding 16px, single column.
- Sidebar stays visually quiet; main content owns hierarchy.

### Navigation
```text
BASELINE
Overview · Monitors · Activity · Settings
--- bottom ---
System Status / Admin <user>
```
Active item: subtle green indicator + slightly elevated surface + green icon — NO filled pill.

### Routes
```text
/                     Overview dashboard
/urls/new             Add Monitor
/urls/:id             Monitor detail
/urls/:urlId/history  Audit history (drift)
/audits/:auditId      Audit detail
```

---

## 6. Score Semantics & Status

```text
<50  POOR (red)   50-89  NEEDS IMPROVEMENT / WATCH  90+  GOOD (green)
```
- No large colored backgrounds. Color on status label, indicator, delta, threshold, chart point.
- Format: `94 / GOOD / 0───●──100`.

**Status vocabulary (concise, analytical — never gamified):**
```text
GOOD · WATCH · NEEDS IMPROVEMENT · POOR · PENDING · RUNNING · COMPLETE · FAILED
```

---

## 7. Dashboard (`/`)

Content order:
1. **Site Health Summary** — large number + status word + delta (`+6.4% vs 7 days`) + small trajectory. NO giant circular gauge only.
2. **Four Lighthouse scores** — score + label + delta + threshold + optional mini-trajectory.
3. **Performance Over Time** — controls `Metric [Performance▼]`, `Range [30 Days▼]`; ranges 7D/30D/ALL.
4. **Core Web Vitals** — real units, never 0-100: LCP `1.82s`, CLS `0.031`, INP `142ms`, TBT `104ms`, TTFB `281ms`, FCP `1.14s`; optional sparklines.
5. **Monitored Sites table** — columns: SITE / HEALTH / PERFORMANCE / LAST CHECKED / STATUS / ACTIONS. Row click → detail; Check Now; active/inactive; last audit state. Desktop must use data table, not card grid.

Empty state: `NO MONITORS YET — Add your first website to establish a performance baseline. [ + Add Monitor ]`

### Add Monitor (`/urls/new`)
Fields: URL, NAME (Label), MONITORING INTERVAL. Label above input, helper below, errors inline. Note "first audit runs immediately". `[ ADD MONITOR ↗ ]`

### Monitor Detail (`/urls/:id`)
Actions: Check Now / Edit Monitor / Delete Monitor / View History. Show health score, last-checked timestamp, 4 category scores, most recent CWV.

---

## 8. Audit State System

```text
PENDING → RUNNING → DONE   |   RUNNING → FAILED
```
Never use only a generic spinner.

- **Pending:** `AUDIT QUEUED — Waiting for audit worker...` + skeleton of final layout.
- **Running:** `ANALYZING WEBSITE … steps list … elapsed 00:07.42` — animated progress line, placeholder metrics. Never fake a % the backend doesn't supply.
- **Done:** `AUDIT COMPLETE` + 94/G OOD + 4 category scores.
- **Failed:** `AUDIT FAILED — We couldn't complete this audit.` + real error + `[ Retry Audit ]`.

---

## 9. Audit History & Detail

### History (`/urls/:urlId/history`)
Question: *"Is this website getting better or worse?"* — Drift.
- Filters: 7 Days / 30 Days / All.
- Primary: score trajectory. Secondary: clickable run table (DATE / PERF / ACC / BP / SEO / STATUS).

### Detail (`/audits/:auditId`)
- `AUDIT #8F3A · 18 AUG 2026 · 19:21:42`
- Health score, 4 category scores, CWV grid.
- Raw JSON / Lighthouse recs = **progressive disclosure only, never default**.

## Baseline & Delta (core interaction)
Every key metric shows: `Current / Baseline / Delta (+7 / -15)` with visual emphasis on direction of change (degradation → NEEDS ATTENTION).

---

## 10. Components

Composable, not one-off. Base: `BaseButton BaseInput BaseSelect BaseCard BaseTable BaseBadge BaseModal BaseTooltip BaseSkeleton`.
Score: `ScoreDisplay ScoreBadge ScoreDelta ScoreThreshold HealthSummary`.
Audit: `AuditStatusIndicator AuditProgress AuditResult`.
Metric: `MetricRow MetricValue MetricStatus MetricSparkline`.
Chart: `ScoreHistoryChart CoreWebVitalsChart TrajectoryChart`.
Layout/State: `PageHeader SectionHeader EmptyState ErrorState LoadingState`.
Monitor: `MonitorTable MonitorRow MonitorStatus`.

### Card philosophy
Cards only for major summaries / elevated actions / isolated viz / important status. Group via borders + whitespace, not nested cards.

---

## 11. Styling Tokens

```text
Border  1px solid #28302B
Radius  controls/inputs 8px · panels 10-12px · large surfaces 12-16px
Pills   reserved for status, filters, tags only
```

### Buttons
Primary `[+ Add Monitor]` (green, sparingly), Secondary `[Check Now]`, Danger `[Delete Monitor]`.
Interactions: hover=subtle surface change; active=`translateY(-1px)`/`scale(0.98)`; focus=visible ring.

### Icons
Consistent library (order: Phosphor→HugeIcons→Radix→Tabler). Functional icons only, no decorative heading icons, no hand-drawn SVGs.

---

## 12. Data Formatting

```text
Score 94 · Percent +6.4% · ms 142ms · s 1.82s · CLS 0.031
Timestamp 18 Aug 2026 · 19:21 · Relative "4 min ago"
Missing metric → "—"
```
Technical identifiers in Geist Mono.

## Data integrity
Never invent data/scores/progress/recommendations. Unavailable metric → `—`. Pending → `PENDING`. Failed → `FAILED`.

---

## 13. States & Accessibility

- **Loading:** skeletons matching final layout. NEVER text "Loading...". Audit runs use `AuditProgress`.
- **Error:** actionable, shown inline/in-state — never only a toast.
- **A11y minimum:** keyboard nav, visible focus, semantic HTML, contrast, labels, status announcements for audit state, charts expose text summaries, color never sole indicator (show GOOD/POOR too).

## Responsive
Desktop: sidebar + multi-column. Tablet: collapsed nav, 2-col metrics, charts full-width. Mobile: top nav, single column, tables → stacked rows. Never just shrink desktop.

---

## 14. Motion

```text
Transitions 150-200ms · page transition 250-400ms · audit state 300-500ms · chart entrance 500-800ms
```
Use transform/opacity. Respect `prefers-reduced-motion` (kill decorative + chart entrance, keep state clarity).

Micro-interactions: Check Now idle→pressed→queued→running→complete; score update subtle numeric count-up; monitor status Active/Inactive.

---

## 15. Anti-Slop (Never)

Purple/AI gradients, glassmorphism, centered SaaS hero, fake dashboard mockup hero, rainbow metric cards, blobs/3D/stock photos, excessive shadows/icon decor, fake terminal/hacker UI, neon cyberpunk, decorative dots, meaningless section numbers. **No generic startup-dashboard patterns.**

---

## 16. Content

Concise technical copy only:
- OK: "Performance improved by 6.4% over the last 7 days." / "Audit completed in 12.4s."
- NO: "Your website is absolutely crushing it! 🚀", "Amazing! Audit super successful!"

---

## 17. Backend Contract (frontend respects exactly)

```text
URLs:  POST/GET /api/v1/urls · GET/PUT/DELETE /api/v1/urls/:id
Audits: POST/GET /api/v1/urls/:url_id/audits · GET /api/v1/audits/:id
Health: GET /health
```
Never invent endpoints. Never change backend while implementing frontend.

---

## 18. Definition of Done

- Every route, metric, audit state present.
- Loading/empty/error/success states exist.
- Works with zero and multiple monitors.
- Long URLs safe; scores/charts readable mobile.
- Keyboard nav, reduced motion, hierarchy clear without color.
- No generic-dashboard dominance, no invented backend, one coherent product.

## Implementation order
Shell → Nav → Dashboard → Monitor mgmt → Audit states → Scores → Responsive → History/charts → Audit detail → Motion → A11y → Visual QA. **IA before polish.**

---

## Global Frontend Rules

1. Read DESIGN.md + project structure + package.json before any change.
2. Stack: Vue 3 + TS + Pinia + Vue Router + Tailwind v4 (existing conventions).
3. Real API data only, never fake; preserve all loading/empty/error/pending/running/done/failed states.
4. Everything responsive.

---

# STEP 6 — Frontend Base (Shell + Monitor Management)

**Contract:** exact endpoints above.

**Structure (src/):**
```text
api/ client.ts urls.ts audits.ts
components/ layout/ monitor/ score/ audit/ ui/
pages/ DashboardPage.vue AddUrlPage.vue UrlDetailPage.vue
stores/ urlStore.ts auditStore.ts
types/ index.ts
router/
```

**Shell:** sidebar + main. Nav: Overview, Monitors, Activity, Settings — only implement routes the PRD needs; placeholder nav items must not fake functionality.

**Dashboard (`/`):** site health → 4 category scores → monitored sites table → last audit → Check Now. No monitors → empty state above. **Real API data, no demo data.**

**Table:** desktop data table (SITE / HEALTH / PERFORMANCE / LAST CHECKED / STATUS / ACTIONS); row → detail; Check Now → trigger → poll; active/inactive dot + label.

**Stores:**
- `urlStore`: CRUD state/actions, loading + error.
- `auditStore`: trigger + poll (3s) until done/failed → update list. Stop polling on unmount. Poll error → retry (e.g. 5s backoff).

**Polling pattern:**
```typescript
async function triggerAndPoll(urlId: string): Promise<AuditRun> {
  const run = await auditApi.trigger(urlId);
  return new Promise((resolve, reject) => {
    const interval = setInterval(async () => {
      const updated = await auditApi.getDetail(run.id);
      if (updated.status === "done") { clearInterval(interval); resolve(updated); }
      if (updated.status === "failed") { clearInterval(interval); reject(updated); }
    }, 3000);
  });
}
```

**AddUrlPage:** label/URL/interval form; valid URL check (http/https); submit → store.createUrl → navigate to detail; first audit may be triggered after creation.

**UrlDetailPage:** header (name/url/last checked), Check Now (async + status indicator), edit/delete, View History link.

**Components for step 6:** `ScoreBadge` (color by threshold, mono digits), `AuditStatusIndicator` (pending=running spinner/skeleton, running=pulse/progress, done=check, failed=error).

**Verification:** `npm run type-check` zero errors; `npm run build` produces dist without error.

## Implementation Priority (Step 6)
Shell → Nav → Dashboard structure → Monitor mgmt → Audit trigger+poll → Responsive foundation (charts/history/detail belong to Step 7).