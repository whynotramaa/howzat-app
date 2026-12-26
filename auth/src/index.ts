import { getMigrations } from "better-auth/db/migration";
import { auth } from "./auth";
import { config } from "./config";
import { deleteUser, showUser } from "./internal";

const { runMigrations } = await getMigrations(auth.options);
await runMigrations();

const server = Bun.serve({
  hostname: "127.0.0.1",
  port: config.port,
  routes: {
    "/healthz": Response.json({ ok: true }),
    "/internal/users/:id": {
      GET: (req) => showUser(req, req.params.id),
      DELETE: (req) => deleteUser(req, req.params.id),
    },
    "/api/auth/*": (req) => auth.handler(req),
  },
  fetch: () =>
    Response.json(
      { error: { code: "not_found", message: "Nothing here.", details: {} } },
      { status: 404 },
    ),
});

console.log(JSON.stringify({ level: "INFO", msg: "auth listening", port: server.port }));

for (const signal of ["SIGINT", "SIGTERM"] as const) {
  process.on(signal, () => {
    server.stop();
    process.exit(0);
  });
}
