import { enqueue, type SetPut, SetEntrySchema } from "@/shared/api";

// Sets are logged through the outbox under client ids, so a replay changes nothing (ADR-0007, ADR-0008).
export function putSet(id: string, body: SetPut) {
  return enqueue("PUT", `sets/${id}`, body, SetEntrySchema);
}
