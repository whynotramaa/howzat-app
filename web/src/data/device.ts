import { newId } from "../lib/id";
import { keep, recall } from "./db";

let known: Promise<string> | undefined;

async function find(): Promise<string> {
  const saved = await recall<string>("device");
  if (saved) return saved;
  const id = newId();
  await keep("device", id);
  return id;
}

export function deviceId(): Promise<string> {
  known ??= find();
  return known;
}

export function forgetDevice() {
  known = undefined;
}
