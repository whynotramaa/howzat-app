import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { Settings, Tier } from "../../data/gen/bidding";
import type { AuctionView, View } from "../../data/gen/tournaments";
import { read, refresh, send, useSave } from "../../data/queries";
import { grouped } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, ManyChips, Stepper, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Icon } from "../../ui/icon";
import { Badge, Card, Empty, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { Confirm } from "../../ui/overlay";
import { type Rules, startersIn } from "../matches/rules";
import { useTournament } from "../tournaments/cup";

type Draft = Omit<Settings, "purse" | "base" | "increments"> & {
  purse: string;
  base: string;
  increments: string[];
};

const draftOf = (set: Settings): Draft => ({
  ...set,
  purse: String(set.purse),
  base: String(set.base),
  increments: set.increments.map(String),
});

const settingsOf = (draft: Draft): Settings => ({
  ...draft,
  purse: Number(draft.purse),
  base: Number(draft.base),
  increments: draft.increments.map(Number).toSorted((a, b) => a - b),
});

const captains = (cup: View) => new Set(cup.teams.map((team) => team.captain).filter(Boolean));

const forSale = (cup: View) => {
  const leads = captains(cup);
  return cup.players.filter((p) => p.person_id && !leads.has(p.id));
};

function usual(cup: View): Settings {
  const room = cup.squad_size - (captains(cup).size > 0 ? 1 : 0);
  const hosts = cup.teams.filter((team) => !team.guest).length;
  const share = Math.floor(forSale(cup).length / Math.max(1, hosts));
  return {
    purse: 100_000,
    base: 2_000,
    increments: [500, 1_000, 5_000],
    min_squad: Math.max(1, Math.min(room, share, startersIn((cup.settings.rules ?? {}) as Rules))),
    max_squad: room,
    tiers: [],
  };
}

function AmountField({
  value,
  onChange,
  ...rest
}: {
  label: string;
  help?: string;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <TextField
      {...rest}
      required
      inputMode="numeric"
      maxLength={14}
      value={value && grouped(Number(value))}
      onChange={(typed) => onChange(typed.replace(/\D/g, "").replace(/^0+(?=\d)/, ""))}
    />
  );
}

function TierEditor({
  tier,
  open,
  onChange,
  onRemove,
}: {
  tier: Tier;
  open: { value: string; label: string }[];
  onChange: (tier: Tier) => void;
  onRemove: () => void;
}) {
  return (
    <Card>
      <div className="hz-col gap-3">
        <TextField
          label={t.auction.tierName}
          required
          maxLength={40}
          value={tier.name}
          onChange={(name) => onChange({ ...tier, name })}
        />
        <ManyChips
          label={t.auction.tierPlayers}
          options={open}
          value={tier.players}
          onChange={(players) => onChange({ ...tier, players })}
        />
        <Button kind="quiet" icon="Trash2" onClick={onRemove}>
          {t.common.remove}
        </Button>
      </div>
    </Card>
  );
}

function PlanForm({ cup, draft, start }: { cup: View; draft?: AuctionView; start: Settings }) {
  const { path } = useAcademy();
  const navigate = useNavigate();
  const { values, set, bind } = useForm(draftOf(start));
  const [starting, setStarting] = useState(false);
  const { tiers, increments } = values;
  const players = forSale(cup);
  const store = () => {
    const body = { settings: settingsOf(values) };
    return draft
      ? send<AuctionView>("PUT", `${path}/auctions/${draft.id}`, body)
      : send<AuctionView>("POST", `${path}/tournaments/${cup.id}/auctions`, body);
  };
  const auctions = `${path}/tournaments/${cup.id}/auctions`;
  const save = useSave(store, { refresh: [auctions], done: t.common.saved });
  const begin = useSave(
    async () => {
      const saved = await store();
      void refresh(auctions);
      return send<AuctionView>("POST", `${path}/auctions/${saved.id}/start`);
    },
    { after: ({ id }) => void navigate({ to: `/auctions/${id}` }) },
  );
  const setTier = (at: number, next?: Tier) =>
    set({ tiers: tiers.flatMap((tier, i) => (i !== at ? [tier] : next ? [next] : [])) });
  const openTo = (at: number) => {
    const taken = new Set(tiers.flatMap((tier, i) => (i === at ? [] : tier.players)));
    return players.filter((p) => !taken.has(p.id)).map((p) => ({ value: p.id, label: p.name }));
  };
  const busy = save.isPending || begin.isPending;
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        setStarting(true);
      }}
    >
      <p className="text-muted m-0">{t.auction.forSale(players.length)}</p>
      <div className="hz-grid2">
        <AmountField label={t.auction.purse} help={t.auction.purseHelp} {...bind("purse")} />
        <AmountField label={t.auction.basePrice} help={t.auction.baseHelp} {...bind("base")} />
      </div>
      <fieldset className="hz-col gap-2">
        <legend className="hz-label mb-1">{t.auction.steps}</legend>
        <p className="type-callout text-muted m-0">{t.auction.stepsHelp}</p>
        <div className="grid grid-cols-3 gap-2">
          {increments.map((value, at) => (
            <AmountField
              key={t.auction.stepNames[at]}
              label={t.auction.stepNames[at] ?? ""}
              value={value}
              onChange={(next) =>
                set({ increments: increments.map((old, i) => (i === at ? next : old)) })
              }
            />
          ))}
        </div>
      </fieldset>
      <p className="type-callout text-muted m-0">{t.auction.squadHelp}</p>
      <Stepper label={t.auction.minSquad} min={1} max={values.max_squad} {...bind("min_squad")} />
      <Stepper
        label={t.auction.maxSquad}
        min={values.min_squad}
        max={cup.squad_size}
        {...bind("max_squad")}
      />
      <Section
        title={t.auction.tiers}
        action={
          <Button
            size="sm"
            icon="Plus"
            onClick={() => set({ tiers: [...tiers, { name: "", players: [] }] })}
          >
            {t.common.add}
          </Button>
        }
      >
        <p className="text-muted type-callout mt-0">{t.auction.tiersHelp}</p>
        {tiers.map((tier, at) => (
          <TierEditor
            key={openTo(at).length + at}
            tier={tier}
            open={openTo(at)}
            onChange={(next) => setTier(at, next)}
            onRemove={() => setTier(at)}
          />
        ))}
      </Section>
      <Button full busy={busy} onClick={() => save.mutate()}>
        {t.auction.saveLater}
      </Button>
      <Button type="submit" kind="primary" size="lg" full icon="Gavel" busy={busy}>
        {t.auction.start}
      </Button>
      <Confirm
        title={t.auction.start}
        open={starting}
        yes={t.auction.start}
        busy={begin.isPending}
        onClose={() => setStarting(false)}
        onYes={() => begin.mutate(undefined, { onSettled: () => setStarting(false) })}
      >
        {t.auction.startHelp}
      </Confirm>
    </form>
  );
}

export function AuctionPlan() {
  const { at, tournament } = useTournament();
  const auctions = useQuery(read<AuctionView[]>(`${at}/auctions`));
  const [copied, setCopied] = useState<Settings>();
  return (
    <Page title={t.auction.title} help={t.auction.help} back sky="gold">
      <Loaded from={tournament}>
        {(cup) => (
          <Loaded from={auctions}>
            {(rows) => {
              const draft = rows.find((a) => a.status === "draft");
              const begun = rows.filter((a) => a.status !== "draft");
              const open = begun.some((a) => a.status !== "finished");
              const planning = cup.manage && cup.status === "teams" && !open;
              return (
                <>
                  {begun.length > 0 && (
                    <List>
                      {begun.map((a) => (
                        <Row
                          key={a.id}
                          to={`/auctions/${a.id}`}
                          lead={<Icon name="Gavel" />}
                          title={t.auction.status[a.status]}
                          sub={t.auction.soldCount(
                            a.state.teams.reduce((n, team) => n + team.squad.length, 0),
                          )}
                          end={
                            a.status === "live" && <Badge tone="live">{t.match.status.live}</Badge>
                          }
                        />
                      ))}
                    </List>
                  )}
                  {planning && begun[0] && !draft && !copied && (
                    <Button icon="Copy" full onClick={() => setCopied(begun[0]?.settings)}>
                      {t.auction.copy}
                    </Button>
                  )}
                  {planning && (begun.length === 0 || draft || copied) && (
                    <PlanForm
                      cup={cup}
                      draft={draft}
                      start={draft?.settings ?? copied ?? usual(cup)}
                    />
                  )}
                  {!planning && begun.length === 0 && (
                    <Empty icon="Gavel" title={t.auction.none}>
                      {t.auction.noneHelp}
                    </Empty>
                  )}
                </>
              );
            }}
          </Loaded>
        )}
      </Loaded>
    </Page>
  );
}
