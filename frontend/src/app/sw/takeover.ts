// A new release takes over only between workouts; otherwise it waits for the next launch (ADR-0007).
export function mayTakeOver(route: string, workoutOpen: boolean): boolean {
  return route !== "log" && !workoutOpen;
}

// Asks the waiting worker to take over once allowed, checking again after each navigation.
export function createTakeover(
  skipWaiting: () => void,
  allowed: () => Promise<boolean>,
) {
  let waiting = false;
  let asked = false;
  async function check(): Promise<void> {
    if (!waiting || asked || !(await allowed())) return;
    asked = true;
    skipWaiting();
  }
  return {
    waiting: () => {
      waiting = true;
      return check();
    },
    navigated: check,
  };
}
