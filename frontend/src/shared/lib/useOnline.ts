import { getCurrentScope, onScopeDispose, readonly, ref } from "vue";

// What the browser believes about the network; the outbox learns the rest from failed requests.
export function useOnline() {
  const online = ref(navigator.onLine);
  const update = () => {
    online.value = navigator.onLine;
  };
  window.addEventListener("online", update);
  window.addEventListener("offline", update);
  if (getCurrentScope())
    onScopeDispose(() => {
      window.removeEventListener("online", update);
      window.removeEventListener("offline", update);
    });
  return readonly(online);
}
