<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId } from "vue";
import { type Point, smooth } from "./smooth";

export interface ChartPoint {
  key: string;
  // Percent of the plot's width.
  x: number;
  value: number;
  // The readout: the muted line and the value under it.
  date: string;
  text: string;
  best?: boolean;
  // Nothing final was measured on the stretch that ends here.
  dashed?: boolean;
}

const props = defineProps<{
  // The sentence that sums the chart up.
  name: string;
  points: readonly ChartPoint[];
  // The hairlines, from the lowest to the highest.
  ticks: ReadonlyArray<{ value: number; text: string }>;
  labels: ReadonlyArray<{ x: number; text: string }>;
  tall?: boolean;
}>();

const fadeId = useId();
const root = ref<HTMLElement>();
const plot = ref<HTMLElement>();
const readout = ref<HTMLElement>();

const y = (value: number) => {
  const [low, high] = [props.ticks[0]!.value, props.ticks.at(-1)!.value];
  return (100 * (high - value)) / (high - low);
};

const drawing = computed(() => {
  const at = props.points.map((p): Point => [p.x, y(p.value)]);
  const [first, last] = [at[0]!, at.at(-1)!];
  const curve = smooth(at);
  let solid = `M${first}`;
  let dashed = "";
  curve.forEach((segment, i) => {
    if (props.points[i + 1]!.dashed) {
      dashed += `M${at[i]} ${segment}`;
      solid += ` M${at[i + 1]}`;
    } else solid += ` ${segment}`;
  });
  const wash = `M${first} ${curve.join(" ")} L${last[0]},100 L${first[0]},100 Z`;
  return { solid, dashed, wash };
});

// The picked point; at rest the chart reads its last one.
const picked = ref<number | null>(null);
const last = computed(() => props.points.length - 1);
const index = computed(() => Math.min(picked.value ?? last.value, last.value));
const point = computed(() => props.points[index.value]!);

function pick(event: PointerEvent): void {
  const box = plot.value!.getBoundingClientRect();
  const left = (100 * (event.clientX - box.left)) / box.width;
  const top = (100 * (event.clientY - box.top)) / box.height;
  // By x; of two sessions on one day, the one whose height is nearer.
  const away = (p: ChartPoint) => [
    Math.abs(p.x - left),
    Math.abs(y(p.value) - top),
  ] as const;
  picked.value = props.points.reduce((nearest, p, i) => {
    const [dx, dy] = away(p);
    const [x0, y0] = away(props.points[nearest]!);
    return dx < x0 || (dx === x0 && dy < y0) ? i : nearest;
  }, 0);
}
function rest(): void {
  picked.value = null;
}
// A tap keeps its point; only a mouse lets go by leaving.
function leave(event: PointerEvent): void {
  if (event.pointerType === "mouse") rest();
}
function step(event: KeyboardEvent): void {
  const to = {
    ArrowLeft: index.value - 1,
    ArrowDown: index.value - 1,
    ArrowRight: index.value + 1,
    ArrowUp: index.value + 1,
    Home: 0,
    End: last.value,
  }[event.key];
  if (to === undefined && event.key !== "Escape") return;
  event.preventDefault();
  if (to === undefined) rest();
  else picked.value = Math.max(0, Math.min(last.value, to));
}
// Safari does not focus what a finger taps, so its next tap elsewhere is no blur.
function tapElsewhere(event: PointerEvent): void {
  if (!root.value?.contains(event.target as Node)) rest();
}

// The readout is centred on its point and stops at the edges of the chart.
const sizes = ref({ chart: 0, plot: 0, readout: 0 });
const readoutLeft = computed(() => {
  const { chart, plot, readout } = sizes.value;
  const centred = (point.value.x / 100) * plot - readout / 2;
  return `${Math.max(0, Math.min(chart - readout, centred))}px`;
});
let observer: ResizeObserver | undefined;
onMounted(() => {
  observer = new ResizeObserver(() => {
    sizes.value = {
      chart: root.value!.clientWidth,
      plot: plot.value!.clientWidth,
      readout: readout.value!.offsetWidth,
    };
  });
  observer.observe(root.value!);
  observer.observe(readout.value!);
  document.addEventListener("pointerdown", tapElsewhere);
});
onBeforeUnmount(() => {
  observer?.disconnect();
  document.removeEventListener("pointerdown", tapElsewhere);
});
</script>

<template>
  <div
    ref="root"
    class="chart"
    :class="{ 'chart--tall': tall, 'chart--active': picked !== null }"
    :style="{ '--x': point.x, '--y': y(point.value), '--readout': readoutLeft }"
    role="slider"
    tabindex="0"
    :aria-label="name"
    aria-valuemin="1"
    :aria-valuemax="points.length"
    :aria-valuenow="index + 1"
    :aria-valuetext="`${point.date}: ${point.text}`"
    @pointerdown="pick"
    @pointermove="pick"
    @pointerleave="leave"
    @pointercancel="rest"
    @blur="rest"
    @keydown="step"
  >
    <p ref="readout" class="chart__readout" aria-hidden="true">
      <span class="chart__date">{{ point.date }}</span>
      <span class="chart__value">{{ point.text }}</span>
    </p>
    <div ref="plot" class="chart__plot" aria-hidden="true">
      <span
        v-for="tick in ticks"
        :key="tick.value"
        class="chart__grid"
        :style="{ '--y': y(tick.value) }"
      >
        <span class="chart__tick">{{ tick.text }}</span>
      </span>
      <span
        v-for="label in labels"
        :key="label.x"
        class="chart__label"
        :class="{ 'chart__label--wide': label.text.length > 6 }"
        :style="{ '--x': label.x }"
      >{{ label.text }}</span
      >
      <div class="chart__drawing">
        <svg class="chart__svg" viewBox="0 0 100 100" preserveAspectRatio="none">
          <defs>
            <linearGradient :id="fadeId" x2="0" y2="1">
              <stop class="chart__fade" offset="0" />
              <stop class="chart__fade chart__fade--end" offset="1" />
            </linearGradient>
          </defs>
          <path :fill="`url(#${fadeId})`" :d="drawing.wash" />
          <path class="chart__line" :d="drawing.solid" />
          <path
            v-if="drawing.dashed"
            class="chart__line chart__line--dashed"
            :d="drawing.dashed"
          />
        </svg>
        <template v-for="p in points" :key="p.key">
          <span
            v-if="p.best"
            class="chart__best"
            :style="{ '--x': p.x, '--y': y(p.value) }"
          />
        </template>
        <span class="chart__cursor" />
        <span class="chart__dot" />
      </div>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

/* Everything is placed by --x and --y, percentages of the plot, so one drawing fits any width. */
.chart {
  @apply flex cursor-crosshair touch-pan-y flex-col gap-6 select-none;
}

.chart__readout {
  @apply flex w-max flex-col text-center;

  margin-left: var(--readout);
}

.chart__date {
  @apply text-xs text-muted;
}

.chart__value {
  @apply text-sm font-bold text-accent;
}

/* Room for the tick labels on the right and the date labels below. */
.chart__plot {
  @apply relative mr-8 mb-6 h-26;
}

.chart--tall .chart__plot {
  @apply h-36 md:h-54;
}

.chart__grid {
  @apply absolute left-0 -right-8 border-t border-line;

  top: calc(var(--y) * 1%);
}

.chart__tick {
  @apply absolute right-0 bottom-0.5 text-xs text-muted tabular-nums;
}

.chart__label {
  @apply absolute top-full mt-1.5 -translate-x-1/2 text-xs whitespace-nowrap text-muted tabular-nums;

  left: max(1.25rem, var(--x) * 1%);
}

/* A label with a year is wider, and stays inside the plot too. */
.chart__label--wide {
  left: max(1.75rem, var(--x) * 1%);
}

.chart__drawing {
  @apply absolute inset-0 animate-draw;
}

.chart__svg {
  @apply absolute inset-0 block size-full overflow-visible;
}

.chart__fade {
  @apply text-accent;

  stop-color: currentcolor;
  stop-opacity: 0.1;
}

.chart__fade--end {
  stop-opacity: 0;
}

.chart__line {
  @apply fill-none stroke-accent;

  stroke-width: 2;
  stroke-linejoin: round;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}

.chart__line--dashed {
  stroke-dasharray: 2 6;
}

.chart__best {
  @apply absolute size-2.5 -translate-1/2 rounded-pill border-2 border-accent bg-surface;

  left: calc(var(--x) * 1%);
  top: calc(var(--y) * 1%);
}

.chart__cursor {
  @apply absolute -top-4 bottom-0 w-0.5 -translate-x-1/2 bg-accent opacity-0 duration-100 ease-out;

  transition-property: left, opacity;
  left: calc(var(--x) * 1%);
}

.chart--active .chart__cursor {
  @apply opacity-72;
}

.chart__dot {
  @apply absolute size-3 -translate-1/2 rounded-pill border-2 border-surface bg-accent duration-100 ease-out;

  transition-property: left, top;
  left: calc(var(--x) * 1%);
  top: calc(var(--y) * 1%);
}
</style>
