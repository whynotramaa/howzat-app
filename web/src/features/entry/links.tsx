import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useParam } from "../../app/params";
import { savedTheme, useMe, useTheme } from "../../app/session";
import type { InviteInfo, JoinInfo } from "../../data/gen/academy";
import type { ClaimResult, ConsentRequest } from "../../data/gen/identity";
import { read, refresh, send, useSave } from "../../data/queries";
import { t } from "../../strings.en";
import { Button, CodeField, SelectField, TextField } from "../../ui/controls";
import { Badge, Banner, Card, Empty, Loaded, Page, Skeleton } from "../../ui/layout";

const codeLength = 6;
const inviteLength = 8;

export function Consent() {
  useTheme(savedTheme());
  const path = `/consents/${useParam("token")}`;
  const request = useQuery(read<ConsentRequest>(path, true));
  const [name, setName] = useState<string>();
  const decide = useSave(
    (approve: boolean) =>
      send("POST", path, { approve, guardian: name ?? request.data?.guardian ?? "" }),
    { refresh: [path] },
  );
  return (
    <div className="hz-shell bare">
      <Page title={t.common.app} heading={null} sky="ocean">
        <Loaded from={request}>
          {({ player, guardian, status }) => (
            <>
              <h1 className="hz-h type-title-xl pt-4">{t.entry.consentTitle(player)}</h1>
              {status === "granted" && (
                <Badge tone="good" icon="Check">
                  {t.entry.consentGranted(player)}
                </Badge>
              )}
              {status === "withdrawn" && (
                <Badge tone="bad" icon="X">
                  {t.entry.consentWithdrawn(player)}
                </Badge>
              )}
              <p>{t.entry.consentHelp}</p>
              <TextField label={t.entry.consentName} value={name ?? guardian} onChange={setName} />
              {status !== "granted" && (
                <Button
                  kind="primary"
                  size="lg"
                  full
                  busy={decide.isPending && decide.variables}
                  onClick={() => decide.mutate(true)}
                >
                  {t.entry.consentYes}
                </Button>
              )}
              {status !== "withdrawn" && (
                <Button
                  kind="danger"
                  size="lg"
                  full
                  busy={decide.isPending && !decide.variables}
                  onClick={() => decide.mutate(false)}
                >
                  {t.entry.consentNo}
                </Button>
              )}
              <p className="type-callout text-muted">{t.entry.consentChange}</p>
            </>
          )}
        </Loaded>
      </Page>
    </div>
  );
}

export function Invite() {
  const path = `/invites/${useParam("token")}`;
  const me = useMe();
  const navigate = useNavigate();
  const invite = useQuery(read<InviteInfo>(path));
  const accept = useSave(() => send("POST", path), {
    after: async () => {
      if (!me.onboarded) await send("PATCH", "/me", { onboarded: true });
      await refresh("/me");
      await navigate({ to: "/" });
    },
  });
  return (
    <div className="hz-shell bare">
      <Page title={t.common.app} heading={null} back="/">
        <Loaded from={invite}>
          {({ academy, valid }) =>
            valid ? (
              <>
                <h1 className="hz-h type-title-xl">{t.entry.inviteTitle(academy)}</h1>
                <p>{t.entry.inviteHelp}</p>
                <Button
                  kind="primary"
                  size="lg"
                  full
                  busy={accept.isPending}
                  onClick={() => accept.mutate()}
                >
                  {t.entry.inviteAccept}
                </Button>
              </>
            ) : (
              <Empty icon="Clock" title={t.entry.inviteOld}>
                {t.entry.inviteOldHelp}
              </Empty>
            )
          }
        </Loaded>
      </Page>
    </div>
  );
}

export function InviteCode({ onDone }: { onDone: () => void }) {
  const [code, setCode] = useState("");
  const full = code.length === inviteLength;
  const invite = useQuery({ ...read<InviteInfo>(`/invites/${code}`, true), enabled: full });
  const accept = useSave(() => send("POST", `/invites/${code}`), {
    refresh: ["/me"],
    after: onDone,
  });
  return (
    <div className="hz-col gap-4">
      <CodeField
        label={t.entry.inviteCode}
        length={inviteLength}
        bad={invite.isError || invite.data?.valid === false}
        value={code}
        onChange={setCode}
      />
      {!full && <p className="type-callout text-muted m-0">{t.entry.inviteCodeHelp}</p>}
      {full && invite.isPending && <Skeleton rows={1} />}
      {full && (invite.isError || invite.data?.valid === false) && (
        <Banner tone="bad" icon="CircleAlert">
          {invite.data ? t.entry.inviteOldHelp : t.entry.inviteWrong}
        </Banner>
      )}
      {full && invite.data?.valid && (
        <>
          <Card>
            <b>{invite.data.academy}</b>
            <div className="text-muted type-callout">{t.entry.inviteHelp}</div>
          </Card>
          <Button
            kind="primary"
            size="lg"
            full
            busy={accept.isPending}
            onClick={() => accept.mutate()}
          >
            {t.entry.inviteAccept}
          </Button>
        </>
      )}
    </div>
  );
}

export function JoinForm({ initial = "", onSent }: { initial?: string; onSent: () => void }) {
  const [code, setCode] = useState(initial.toUpperCase());
  const [batch, setBatch] = useState("");
  const full = code.length === codeLength;
  const info = useQuery({ ...read<JoinInfo>(`/join/${code}`, true), enabled: full });
  const join = useSave(() => send("POST", "/join", { code, batch_id: batch }), {
    refresh: ["/me"],
    after: onSent,
  });
  return (
    <div className="hz-col gap-4">
      <CodeField label={t.entry.joinCode} value={code} onChange={setCode} />
      {!full && <p className="type-callout text-muted m-0">{t.entry.joinHelp}</p>}
      {full && (
        <Loaded from={info} rows={1}>
          {({ academy, city, sport, batches }) => (
            <>
              <Card>
                <b>{academy}</b>
                <div className="text-muted type-callout">
                  {[city, t.sports[sport]].filter(Boolean).join(" · ")}
                </div>
              </Card>
              <SelectField
                label={t.entry.joinBatch}
                value={batch}
                onChange={setBatch}
                options={[
                  { value: "", label: t.entry.joinUnsure },
                  ...batches.map((b) => ({ value: b.id, label: b.name })),
                ]}
              />
              <Button
                kind="primary"
                size="lg"
                full
                busy={join.isPending}
                onClick={() => join.mutate()}
              >
                {t.entry.joinSend}
              </Button>
            </>
          )}
        </Loaded>
      )}
    </div>
  );
}

export function ClaimForm({ onDone }: { onDone: () => void }) {
  const [code, setCode] = useState("");
  const claim = useSave(() => send<ClaimResult>("POST", "/claims", { code }), {
    refresh: ["/me"],
    after: onDone,
  });
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        claim.mutate();
      }}
    >
      <TextField
        label={t.entry.claimCode}
        help={t.entry.claimHelp}
        autoCapitalize="characters"
        value={code}
        onChange={setCode}
      />
      <Button type="submit" kind="primary" full disabled={!code.trim()} busy={claim.isPending}>
        {t.entry.claimSend}
      </Button>
    </form>
  );
}

export function Join() {
  const code = useParam("code");
  const navigate = useNavigate();
  const [sent, setSent] = useState(false);
  return (
    <Page title={t.entry.joinTitle} help={t.onboarding.joinLead} back>
      {sent ? (
        <Empty
          icon="CircleCheck"
          title={t.entry.joinSent}
          action={<Button onClick={() => void navigate({ to: "/" })}>{t.common.done}</Button>}
        />
      ) : (
        <JoinForm initial={code} onSent={() => setSent(true)} />
      )}
    </Page>
  );
}
