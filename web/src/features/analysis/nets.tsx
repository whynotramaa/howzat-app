import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { NetsInput, NetsSpell } from "../../data/gen/analysis";
import { post } from "../../data/outbox";
import { send, useSave } from "../../data/queries";
import { addDays, isoDay, shortDay } from "../../lib/format";
import { newId } from "../../lib/id";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, SelectField, Stepper, Switch, TextField } from "../../ui/controls";
import { Fold, List, Row } from "../../ui/layout";
import { Sheet } from "../../ui/overlay";
import { PitchPicker, type Spot } from "../../ui/pitch-map";
import { toast } from "../../ui/toast";

export type Player = { id: string; name: string };

const usualSpell = 24;
const longestSpell = 300;

function NetsForm({ players, onDone }: { players: Player[]; onDone: () => void }) {
  const { path, timezone } = useAcademy();
  const today = isoDay(new Date(), timezone);
  const [person, setPerson] = useState(players[0]?.id ?? "");
  const [day, setDay] = useState(today);
  const [balls, setBalls] = useState(usualSpell);
  const [mapping, setMapping] = useState(false);
  const [taps, setTaps] = useState<Spot[]>([]);
  const who = players.find((p) => p.id === person);
  const save = async () => {
    const input: NetsInput = {
      id: newId(),
      person_id: person,
      day,
      balls,
      pitch: mapping ? taps.map((spot) => ({ ...spot, runs: 0, wicket: false, nets: false })) : [],
    };
    await post({
      lane: `nets/${input.id}`,
      label: t.nets.parcel(who?.name ?? ""),
      method: "POST",
      path: `${path}/nets`,
      body: input,
      refresh: [`${path}/people/${person}/analysis`, `${path}/analysis`],
    });
    toast({ title: t.nets.kept(balls) });
    onDone();
  };
  return (
    <form
      className="hz-col gap-5"
      onSubmit={(event) => {
        event.preventDefault();
        void save();
      }}
    >
      {players.length > 1 ? (
        <SelectField
          label={t.nets.who}
          value={person}
          onChange={setPerson}
          options={players.map((p) => ({ value: p.id, label: p.name }))}
        />
      ) : (
        <div className="hz-row gap-3">
          <Avatar id={person} size="sm" />
          <b>{who?.name}</b>
        </div>
      )}
      <TextField
        label={t.nets.day}
        type="date"
        required
        min={addDays(today, -59)}
        max={today}
        value={day}
        onChange={setDay}
      />
      <Stepper
        label={t.nets.balls}
        value={balls}
        min={Math.max(6, mapping ? taps.length : 0)}
        max={longestSpell}
        step={6}
        onChange={setBalls}
      />
      <Switch label={t.nets.map} help={t.nets.mapHelp} checked={mapping} onChange={setMapping} />
      {mapping && (
        <>
          <PitchPicker
            label={t.pitch.where}
            marks={taps}
            onPick={(spot) => {
              setTaps([...taps, spot]);
              setBalls(Math.max(balls, taps.length + 1));
            }}
          />
          <div className="hz-row hz-between">
            <span className="text-muted">{t.nets.marked(taps.length, balls)}</span>
            <Button
              size="sm"
              icon="RotateCcw"
              disabled={taps.length === 0}
              onClick={() => setTaps(taps.slice(0, -1))}
            >
              {t.nets.undo}
            </Button>
          </div>
        </>
      )}
      <Button type="submit" kind="primary" size="lg" full>
        {t.nets.save}
      </Button>
    </form>
  );
}

export function NetsSheet({
  players,
  open,
  onClose,
}: {
  players: Player[];
  open: boolean;
  onClose: () => void;
}) {
  return (
    <Sheet title={t.nets.add} open={open} onClose={onClose}>
      {open && <NetsForm players={players} onDone={onClose} />}
    </Sheet>
  );
}

export function RemoveNets({ spells, refresh }: { spells: NetsSpell[]; refresh: string }) {
  const { path } = useAcademy();
  const remove = useSave((id: string) => send("DELETE", `${path}/nets/${id}`), {
    refresh: [refresh, `${path}/analysis`],
    done: t.nets.removed,
  });
  return (
    <Fold title={t.nets.entries(spells.length)}>
      <List>
        {spells.map((spell) => (
          <Row
            key={spell.id}
            title={t.analysis.balls(spell.balls)}
            sub={shortDay(`${spell.day}T12:00:00`)}
            end={
              <Button size="sm" busy={remove.isPending} onClick={() => remove.mutate(spell.id)}>
                {t.common.remove}
              </Button>
            }
          />
        ))}
      </List>
    </Fold>
  );
}
