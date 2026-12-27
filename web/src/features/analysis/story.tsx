import { useQuery } from "@tanstack/react-query";
import type { CSSProperties } from "react";
import type { Story, Team } from "../../data/gen/engine";
import type { LiveMatch } from "../../data/gen/matches";
import { keyOf, read } from "../../data/queries";
import { t } from "../../strings.en";
import { ChanceChart } from "../../ui/analysis";
import { Avatar } from "../../ui/brand";
import { Empty, Loaded } from "../../ui/layout";
import { Block } from "./person-view";

const sideStyle = (home: boolean) =>
  ({ "--c": home ? "var(--chart-1)" : "var(--chart-2)" }) as CSSProperties;

function Told({
  story,
  lineups,
  face,
}: {
  story: Story;
  lineups: Team[];
  face: (player: string) => string;
}) {
  const home = lineups.find((team) => team.id === story.team_id);
  const away = lineups.find((team) => team.id !== story.team_id);
  const teamOf = (id: string) => (id === home?.id ? home : away)?.name ?? "";
  const names = new Map(lineups.flatMap((team) => team.players).map((p) => [p.id, p.name]));
  const most = Math.max(...story.movers.map((m) => m.swing), 1);
  return (
    <>
      <Block title={t.analysis.chance} lead={story.lead}>
        <span className="hz-toward" style={sideStyle(true)}>
          {t.analysis.towards(home?.name ?? "")}
        </span>
        <ChanceChart story={story} home={home?.name ?? ""} away={away?.name ?? ""} />
        <span className="hz-toward" style={sideStyle(false)}>
          {t.analysis.towards(away?.name ?? "")}
        </span>
        <p className="hz-said mt-4">{t.analysis.chanceNote}</p>
      </Block>
      {story.turns.length > 0 && (
        <Block title={t.analysis.turns}>
          <ol className="hz-turns">
            {story.turns.map((turn, i) => (
              <li key={turn.point}>
                <span className="no">{i + 1}</span>
                <span className="hz-toward" style={sideStyle(turn.team_id === home?.id)}>
                  {teamOf(turn.team_id)}
                </span>
                <span className="v">{t.analysis.gained(Math.round(turn.swing))}</span>
                <small>{`${t.analysis.over(turn.innings, turn.over)}: ${turn.text}`}</small>
              </li>
            ))}
          </ol>
        </Block>
      )}
      {story.movers.length > 0 && (
        <Block title={t.analysis.movers} lead={t.analysis.moversHelp}>
          <div className="hz-col gap-4">
            {story.movers.map((mover) => (
              <div key={mover.player_id} className="hz-row gap-3">
                <Avatar id={face(mover.player_id)} size="sm" />
                <div className="hz-grow min-w-0">
                  <div className="hz-row hz-between gap-3">
                    <b className="hz-trunc">{names.get(mover.player_id)}</b>
                    <span className="type-figure">
                      {t.analysis.gained(Math.round(mover.swing))}
                    </span>
                  </div>
                  <span className="type-callout text-muted block mb-2">{mover.text}</span>
                  <div
                    className="hz-swing"
                    style={{
                      ...sideStyle(mover.team_id === home?.id),
                      width: `${(mover.swing / most) * 100}%`,
                    }}
                  />
                </div>
              </div>
            ))}
          </div>
        </Block>
      )}
    </>
  );
}

export function StoryView({
  path,
  live,
  face = (player) => player,
  open = false,
}: {
  path: string;
  live: LiveMatch;
  face?: (player: string) => string;
  open?: boolean;
}) {
  const story = useQuery({
    ...read<Story>(`${path}/story`, open),
    queryKey: [...keyOf(`${path}/story`), String(live.seq)],
    placeholderData: (old) => old,
  });
  return (
    <Loaded from={story}>
      {(told) =>
        told.points.length < 2 || !live.snapshot ? (
          <Empty icon="TrendingUp" title={t.analysis.noStory}>
            {t.analysis.noStoryHelp}
          </Empty>
        ) : (
          <Told story={told} lineups={live.snapshot.state.lineups} face={face} />
        )
      }
    </Loaded>
  );
}
