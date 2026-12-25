import { defineStore } from "pinia";
import { computed, ref } from "vue";

// The rest after a logged set (05, "Log session"); advisory, so nothing waits on it.
export const useRestTimer = defineStore("rest-timer", () => {
  const endsAt = ref<number | null>(null);
  const afterSet = ref(0);
  const remaining = ref(0);
  const done = ref(false);
  const visible = computed(() => endsAt.value !== null);
  let ticking: ReturnType<typeof setInterval> | undefined;

  // Counted from the end time, not by ticks: a sleeping phone suspends intervals.
  function tick(): void {
    if (endsAt.value === null) return;
    remaining.value = Math.max(
      0,
      Math.ceil((endsAt.value - Date.now()) / 1000),
    );
    if (remaining.value > 0) return;
    clearInterval(ticking);
    done.value = true;
  }

  function runUntil(time: number): void {
    clearInterval(ticking);
    endsAt.value = time;
    done.value = false;
    ticking = setInterval(tick, 1000);
    tick();
  }

  function start(seconds: number, set: number): void {
    close();
    if (seconds === 0) return;
    afterSet.value = set;
    runUntil(Date.now() + seconds * 1000);
  }

  // After Rest over, the extra time counts from now.
  function add(seconds: number): void {
    runUntil(Math.max(endsAt.value ?? 0, Date.now()) + seconds * 1000);
  }

  function close(): void {
    clearInterval(ticking);
    endsAt.value = null;
    done.value = false;
  }

  return { afterSet, remaining, done, visible, start, add, close };
});
