import { mkdirSync, writeFileSync } from "node:fs";

const { HOWZAT_SERVER, FRONT_SECRET } = process.env;
if (!HOWZAT_SERVER?.startsWith("https://"))
  throw new Error("HOWZAT_SERVER must be an https address");
if (!FRONT_SECRET) throw new Error("FRONT_SECRET is required");

const config = {
  version: 3,
  routes: [
    {
      src: "^/(.*)$",
      dest: `${HOWZAT_SERVER.trim().replace(/\/+$/, "")}/$1`,
      transforms: [
        {
          type: "request.headers",
          op: "set",
          target: { key: "x-howzat-front" },
          args: FRONT_SECRET.trim(),
        },
      ],
    },
  ],
};

mkdirSync(".vercel/output/static", { recursive: true });
writeFileSync(".vercel/output/config.json", JSON.stringify(config));
