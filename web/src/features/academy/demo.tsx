import { useNavigate } from "@tanstack/react-router";
import { choosePlace } from "../../app/session";
import type { Made } from "../../data/gen/demo";
import { refresh, send, useSave } from "../../data/queries";
import { zoneHere } from "../../lib/zones";
import { t } from "../../strings.en";
import { Icon } from "../../ui/icon";

export function TryDemo({ sport }: { sport: string }) {
  const navigate = useNavigate();
  const make = useSave(
    async () => {
      const made = await send<Made>("POST", "/demo", {
        sport,
        timezone: zoneHere(),
      });
      await send("PATCH", "/me", { onboarded: true });
      return made;
    },
    {
      after: async ({ id }) => {
        choosePlace(`${id}/head`);
        await refresh("/me");
        await navigate({ to: "/" });
      },
    },
  );
  return (
    <button
      type="button"
      className="hz-choice"
      disabled={make.isPending}
      onClick={() => make.mutate()}
    >
      <span className="hz-tile">
        {make.isPending ? <span className="hz-spin" /> : <Icon name="Sparkles" />}
      </span>
      <span className="hz-grow" role="status">
        <span className="type-label block">
          {make.isPending ? t.onboarding.demoMaking : t.onboarding.demo}
        </span>
        <span className="type-callout text-muted block">{t.onboarding.demoHelp}</span>
      </span>
    </button>
  );
}
