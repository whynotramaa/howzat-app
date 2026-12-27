import { config } from "./config";

type Email = { to: string; subject: string; body: string; code?: string };

export async function sendEmail(email: Email): Promise<void> {
  const res = await fetch(`${config.apiUrl}/internal/email`, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Internal-Key": config.internalKey },
    body: JSON.stringify(email),
  });
  if (!res.ok) throw new Error(`email queue returned ${res.status}`);
}
