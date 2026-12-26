import { useQuery } from "@tanstack/react-query";
import { call } from "../data/client";

export function QR({ text, label }: { text: string; label: string }) {
  const code = useQuery({
    queryKey: ["qr", text],
    queryFn: async () => {
      const svg = await (await call("/qr", { method: "POST", body: { text } })).text();
      return `data:image/svg+xml,${encodeURIComponent(svg)}`;
    },
    staleTime: Number.POSITIVE_INFINITY,
    meta: { keep: false },
  });
  return (
    <div className="hz-qr">
      {code.data && <img src={code.data} alt={label} width="228" height="228" />}
    </div>
  );
}
