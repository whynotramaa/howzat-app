import { timingSafeEqual } from "node:crypto";
import { auth } from "./auth";
import { config } from "./config";

function trusted(req: Request): boolean {
  const given = Buffer.from(req.headers.get("X-Internal-Key") ?? "");
  const wanted = Buffer.from(config.internalKey);
  return given.length === wanted.length && timingSafeEqual(given, wanted);
}

const missing = () => new Response(null, { status: 404 });

export async function showUser(req: Request, id: string): Promise<Response> {
  if (!trusted(req)) return missing();
  const { internalAdapter } = await auth.$context;
  const user = await internalAdapter.findUserById(id);
  return user ? Response.json({ email: user.email }) : missing();
}

export async function deleteUser(req: Request, id: string): Promise<Response> {
  if (!trusted(req)) return missing();
  const { internalAdapter } = await auth.$context;
  await internalAdapter.deleteUser(id);
  return new Response(null, { status: 204 });
}
