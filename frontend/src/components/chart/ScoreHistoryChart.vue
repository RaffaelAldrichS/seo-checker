<script setup lang="ts">
import { computed, ref } from 'vue';
import { SCORE_CATEGORIES, type ScorePoint, type ScoreCategory } from '../../utils/chartData';
import { formatScore, formatShortDate, formatTimestamp } from '../../utils/format';

const props = defineProps<{
  series: ScorePoint[][];
  emphasis?: string;
}>();

const WIDTH = 720;
const HEIGHT = 300;
const PAD = { top: 16, right: 16, bottom: 32, left: 36 };

type LineStyle = (typeof SCORE_CATEGORIES)[number]['lineStyle'];

const STROKE_STYLES: Record<LineStyle, { width: number; dasharray: string; color: string }> = {
  // Category visualization (DESIGN.md §3): differentiation via line style, not
  // hue. Colors pull from theme variables so tokens stay single-source.
  solid: { width: 2, dasharray: '', color: 'var(--color-brand)' },
  dashed: { width: 1.5, dasharray: '6 4', color: 'var(--color-text-primary)' },
  dotted: { width: 1.5, dasharray: '2 4', color: 'var(--color-text-secondary)' },
  thin: { width: 1, dasharray: '', color: 'var(--color-text-secondary)' },
};

const FALLBACK_STYLE = { width: 1, dasharray: '', color: 'var(--color-text-secondary)' };

function strokeStyleOf(cat: ScoreCategory | undefined) {
  return (cat ? STROKE_STYLES[cat.lineStyle] : undefined) ?? FALLBACK_STYLE;
}

function lineOpacityFor(cat: ScoreCategory | undefined): number | undefined {
  if (!props.emphasis) return undefined;
  return cat?.key === props.emphasis ? 1 : 0.35;
}

function seriesOf(index: number): ScorePoint[] {
  return props.series[index] ?? [];
}

const hasData = computed(() => props.series.some((s) => s.length > 0));

const xDomain = computed<[number, number]>(() => {
  const all = props.series.flat().map((p) => p.timestamp);
  if (!all.length) return [0, 1];
  let min = Math.min(...all);
  let max = Math.max(...all);
  if (min === max) {
    const pad = 24 * 60 * 60 * 1000;
    min -= pad;
    max += pad;
  }
  return [min, max];
});

const yDomain: [number, number] = [0, 100];
const plotW = WIDTH - PAD.left - PAD.right;
const plotH = HEIGHT - PAD.top - PAD.bottom;

const x = (ts: number) => PAD.left + ((ts - xDomain.value[0]) / (xDomain.value[1] - xDomain.value[0])) * plotW;
const y = (v: number) => PAD.top + (1 - (v - yDomain[0]) / (yDomain[1] - yDomain[0])) * plotH;

function buildPath(points: ScorePoint[]): string {
  let d = '';
  let pen = false;
  for (const p of points) {
    if (p.value === null || p.value === undefined) {
      pen = false;
      continue;
    }
    const px = x(p.timestamp);
    const py = y(p.value);
    d += pen ? ` L${px},${py}` : ` M${px},${py}`;
    pen = true;
  }
  return d;
}

const paths = computed(() => props.series.map(buildPath));

const yTicks = [0, 25, 50, 75, 100];

const xTicks = computed(() => {
  const [min, max] = xDomain.value;
  const ticks: number[] = [];
  for (let i = 0; i <= 4; i++) ticks.push(min + ((max - min) * i) / 4);
  return ticks;
});

const THRESHOLDS = [
  { value: 50, color: 'var(--color-status-error)' },
  { value: 90, color: 'var(--color-status-warning)' },
];

// --- tooltip ---
const timestamps = computed(() => props.series[0]?.map((p) => p.timestamp) ?? []);
const activeIndex = ref<number | null>(null);
const hoverPct = ref({ x: 0, y: 0 });

function indexForX(px: number): number | null {
  if (!timestamps.value.length) return null;
  let best = 0;
  let bestDist = Infinity;
  timestamps.value.forEach((ts, i) => {
    const dist = Math.abs(x(ts) - px);
    if (dist < bestDist) {
      bestDist = dist;
      best = i;
    }
  });
  return best;
}

function handleMove(e: MouseEvent) {
  const svg = svgEl.value;
  if (!svg) return;
  const rect = svg.getBoundingClientRect();
  const scaleX = WIDTH / rect.width;
  const scaleY = HEIGHT / rect.height;
  const px = (e.clientX - rect.left) * scaleX;
  const py = (e.clientY - rect.top) * scaleY;
  const idx = indexForX(px);
  activeIndex.value = idx;
  if (idx !== null) {
    const ts = timestamps.value[idx];
    if (ts !== undefined) {
      hoverPct.value = {
        x: ((x(ts) - PAD.left) / plotW) * 100,
        y: ((py - PAD.top) / plotH) * 100,
      };
    }
  }
}

const svgEl = ref<SVGSVGElement | null>(null);

const activeTimestamp = computed(() =>
  activeIndex.value !== null ? (timestamps.value[activeIndex.value] ?? null) : null,
);
type Marker = ScorePoint & { value: number };

const sparseMarkers = computed(() =>
  props.series.map((s) =>
    s.length > 0 && s.length <= 12 ? s.filter((p): p is Marker => p.value != null) : [],
  ),
);

function markersOf(index: number): Marker[] {
  return sparseMarkers.value[index] ?? [];
}

const tooltipRows = computed(() =>
  SCORE_CATEGORIES.map((cat, i) => {
    const series = seriesOf(i);
    const value = activeIndex.value !== null ? (series[activeIndex.value]?.value ?? null) : null;
    return { label: cat.label, value: formatScore(value) };
  }),
);

const ariaLabel = computed(() => {
  if (!hasData.value) return 'No audit data available.';
  const parts = SCORE_CATEGORIES.map((cat, i) => {
    const values = seriesOf(i).filter((p) => p.value !== null);
    if (!values.length) return `${cat.label}: no data`;
    const first = values[0]?.value ?? null;
    const last = values[values.length - 1]?.value ?? null;
    return `${cat.label}: ${formatScore(first)} to ${formatScore(last)}`;
  });
  return `Audit score trend. ${parts.join('. ')}.`;
});
</script>

<template>
  <div>
    <!-- Legend -->
    <div class="flex flex-wrap items-center gap-x-6 gap-y-2 mb-4" aria-hidden="true">
      <div v-for="cat in SCORE_CATEGORIES" :key="cat.key" class="flex items-center gap-2 text-xs font-mono text-text-secondary">
        <svg class="w-6 h-2.5" :style="{ fill: 'none', stroke: strokeStyleOf(cat).color }">
          <line
            x1="0"
            y1="5"
            x2="24"
            y2="5"
            :stroke-width="strokeStyleOf(cat).width"
            :stroke-dasharray="strokeStyleOf(cat).dasharray || undefined"
          />
        </svg>
        <span>{{ cat.label }}</span>
      </div>
    </div>

    <div v-if="!hasData" class="flex flex-col items-center justify-center py-16 border border-border-structural border-dashed rounded-panel bg-surface-primary">
      <div class="text-text-primary font-medium text-sm mb-1">NO AUDIT DATA IN RANGE</div>
      <div class="text-text-muted text-xs font-mono">Run audits to see the score trajectory.</div>
    </div>

    <div v-else class="relative">
      <svg
        ref="svgEl"
        :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
        class="w-full h-auto select-none"
        role="img"
        :aria-label="ariaLabel"
      >
        <!-- Gridlines + y labels -->
        <g aria-hidden="true">
          <g v-for="t in yTicks" :key="t">
            <line
              :x1="PAD.left"
              :x2="WIDTH - PAD.right"
              :y1="y(t)"
              :y2="y(t)"
              :style="{ stroke: t === 50 || t === 100 ? 'var(--color-border-structural)' : 'var(--color-border-subtle)' }"
              stroke-width="1"
            />
            <text :x="PAD.left - 8" :y="y(t) + 3" text-anchor="end" class="font-mono" :style="{ fill: 'var(--color-text-muted)' }" font-size="10">
              {{ t }}
            </text>
          </g>
        </g>

        <!-- Thresholds -->
        <g aria-hidden="true">
          <line
            v-for="th in THRESHOLDS"
            :key="th.value"
            :x1="PAD.left"
            :x2="WIDTH - PAD.right"
            :y1="y(th.value)"
            :y2="y(th.value)"
            :style="{ stroke: th.color }"
            stroke-width="1"
            stroke-dasharray="4 4"
            opacity="0.5"
          />
        </g>

        <!-- X labels -->
        <g aria-hidden="true">
          <text
            v-for="(t, i) in xTicks"
            :key="i"
            :x="x(t)"
            :y="HEIGHT - 8"
            text-anchor="middle"
            class="font-mono"
            :style="{ fill: 'var(--color-text-muted)' }"
            font-size="10"
          >
            {{ formatShortDate(t) }}
          </text>
        </g>

        <!-- Series lines -->
        <g v-for="(path, i) in paths" :key="i">
          <path
            v-if="path"
            :d="path"
            fill="none"
            :stroke-width="strokeStyleOf(SCORE_CATEGORIES[i]).width"
            :stroke-dasharray="strokeStyleOf(SCORE_CATEGORIES[i]).dasharray || undefined"
            stroke-linecap="round"
            stroke-linejoin="round"
            class="chart-line"
            :style="{
              stroke: strokeStyleOf(SCORE_CATEGORIES[i]).color,
              '--chart-line-opacity': lineOpacityFor(SCORE_CATEGORIES[i]) ?? 1,
              animationDelay: `${i * 80}ms`,
            }"
          />
          <!-- Point markers for sparse series so single-point data stays visible -->
          <template v-if="markersOf(i).length">
            <circle
              v-for="(p, pi) in markersOf(i)"
              :key="pi"
              :cx="x(p.timestamp)"
              :cy="y(p.value)"
              r="2.5"
              :style="{ fill: strokeStyleOf(SCORE_CATEGORIES[i]).color }"
              opacity="0.7"
            />
          </template>
          <!-- Active point markers -->
          <circle
            v-if="activeIndex !== null && seriesOf(i)[activeIndex]?.value != null"
            :cx="x(seriesOf(i)[activeIndex]?.timestamp ?? 0)"
            :cy="y(seriesOf(i)[activeIndex]?.value ?? 0)"
            r="3.5"
            :style="{ fill: strokeStyleOf(SCORE_CATEGORIES[i]).color, stroke: 'var(--color-canvas)' }"
            stroke-width="1.5"
          />
        </g>

        <!-- Hit area -->
        <rect
          :x="PAD.left"
          :y="PAD.top"
          :width="plotW"
          :height="plotH"
          fill="transparent"
          class="cursor-crosshair"
          @pointermove="handleMove"
          @pointerleave="activeIndex = null"
        />
      </svg>

      <!-- Tooltip -->
      <div
        v-if="activeIndex !== null && activeTimestamp !== null"
        class="absolute z-(--z-dropdown) pointer-events-none border border-border-structural bg-surface-elevated rounded-control px-3 py-2 shadow-tooltip -translate-x-1/2 -translate-y-[calc(100%+12px)]"
        :style="{ left: `${hoverPct.x}%`, top: `${hoverPct.y}%` }"
        role="status"
      >
        <div class="text-tech font-mono text-text-muted mb-1.5 whitespace-nowrap">
          {{ formatTimestamp(activeTimestamp) }}
        </div>
        <div class="flex flex-col gap-1">
          <div v-for="row in tooltipRows" :key="row.label" class="flex items-center justify-between gap-6 text-xs">
            <span class="font-mono text-text-secondary">{{ row.label }}</span>
            <span class="font-mono text-text-primary">{{ row.value }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chart-line {
  --chart-line-opacity: 1;
  opacity: 0;
  animation: chart-fade-in var(--duration-chart) ease-out forwards;
}

@media (prefers-reduced-motion: reduce) {
  .chart-line {
    opacity: 1;
    animation: none;
  }
}

@keyframes chart-fade-in {
  from {
    opacity: 0;
  }
  to {
    opacity: var(--chart-line-opacity);
  }
}
</style>
