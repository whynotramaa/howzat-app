import { request } from "../../data/client";
import { deviceId } from "../../data/device";
import type { LockInput, LockResult } from "../../data/gen/matches";

export async function lock(match: string, input: Partial<LockInput>): Promise<LockResult> {
  const device_id = await deviceId();
  return request<LockResult>(`/matches/${match}/lock`, {
    method: "POST",
    body: { device_id, seq: 0, code: "", person_id: "", ...input },
  });
}
