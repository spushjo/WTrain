import { inject, type InjectionKey } from "vue";

// AppShell provides this key and renders the rail column; a page teleports its rail islands into it.
export const shellRailKey: InjectionKey<boolean> = Symbol("shellRail");
export const shellRailTarget = "app-shell-rail";

// Where a page puts its rail widgets: the shell's rail from 1240 px, after the feed below that.
// Without a shell (a story, a test) the islands stay where the page writes them.
export function useShellRail(): { to: string; disabled: boolean } {
  const inShell = inject(shellRailKey, false);
  return { to: `#${shellRailTarget}`, disabled: !inShell };
}
