import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { Settings } from "../../data/gen/inbox";
import { type PushState, pushState, turnOffPush, turnOnPush } from "../../data/push";
import { read, useSave } from "../../data/queries";
import { phone } from "../../lib/phone";
import { t } from "../../strings.en";
import { Button, Switch } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Banner } from "../../ui/layout";

const askedKey = "howzat-push-asked";

function usePush() {
  const settings = useQuery(read<Settings>("/me/notification-settings"));
  const state = useQuery({ queryKey: ["push-state"], queryFn: pushState, meta: { keep: false } });
  const key = settings.data?.push_key ?? "";
  const change = useSave((on: boolean) => (on ? turnOnPush(key) : turnOffPush()), {
    refresh: ["/push-state"],
  });
  return { state: key ? state.data : undefined, change };
}

const reasons: Partial<Record<PushState, string>> = {
  blocked: t.push.blocked,
  install: t.push.install,
  unsupported: phone ? t.push.notInApp : t.push.unsupported,
};

export function PushSwitch() {
  const { state, change } = usePush();
  if (!state) return <Banner icon="BellOff">{t.push.notSetUp}</Banner>;
  const reason = reasons[state];
  if (reason) return <Banner icon="BellOff">{reason}</Banner>;
  return (
    <Switch
      label={t.push.title}
      help={t.push.help}
      checked={state === "on"}
      disabled={change.isPending}
      onChange={(on) => change.mutate(on)}
    />
  );
}

export function PushOffer({ reason }: { reason: string }) {
  const { state, change } = usePush();
  const [asked, setAsked] = useState(() => localStorage.getItem(askedKey) !== null);
  const dismiss = () => {
    localStorage.setItem(askedKey, "yes");
    setAsked(true);
  };
  if (asked || (state !== "off" && state !== "install")) return null;
  return (
    <div className="hz-card">
      <div className="hz-row items-start">
        <Icon name="AlarmClock" />
        <span className="hz-grow">
          <b className="block">{reason}</b>
          <span className="type-callout text-muted">
            {state === "install" ? t.push.install : t.push.help}
          </span>
        </span>
      </div>
      <div className="hz-row justify-end mt-3 gap-2">
        <Button size="sm" kind="quiet" onClick={dismiss}>
          {t.push.notNow}
        </Button>
        {state === "off" && (
          <Button
            size="sm"
            kind="primary"
            busy={change.isPending}
            onClick={() => change.mutate(true, { onSuccess: dismiss })}
          >
            {t.push.turnOn}
          </Button>
        )}
      </div>
    </div>
  );
}
