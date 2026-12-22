const server = Bun.serve({
  hostname: "127.0.0.1",
  port: Number(process.env.AUTH_PORT ?? 3001),
  routes: { "/healthz": Response.json({ ok: true }) },
  fetch: () =>
    Response.json(
      { error: { code: "not_found", message: "Nothing here.", details: {} } },
      { status: 404 },
    ),
});

console.log(JSON.stringify({ level: "INFO", msg: "auth listening", port: server.port }));
