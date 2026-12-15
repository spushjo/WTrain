import { nextTick, readonly, ref } from "vue";

const message = ref("");

// The one polite live region's text, rendered by the app shell (05, "Accessibility").
export function useAnnouncer() {
  // Clearing first makes a repeated message a change that screen readers read again.
  async function announce(text: string): Promise<void> {
    message.value = "";
    await nextTick();
    message.value = text;
  }
  return { message: readonly(message), announce };
}
