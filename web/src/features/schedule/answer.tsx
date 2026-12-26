import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import { buzz } from "../../ui/motion";

export function AnswerButtons({
  answer,
  onAnswer,
}: {
  answer: string;
  onAnswer: (answer: "in" | "out") => Promise<void>;
}) {
  const say = (value: "in" | "out") => {
    buzz(10);
    void onAnswer(value);
  };
  return (
    <fieldset className="hz-grid2 border-0 p-0 m-0" aria-label={t.schedule.coming}>
      <Button
        kind={answer === "in" ? "primary" : "plain"}
        icon={answer === "in" ? "Check" : undefined}
        aria-pressed={answer === "in"}
        onClick={() => say("in")}
      >
        {answer === "in" ? t.schedule.youreIn : t.schedule.imIn}
      </Button>
      <Button
        kind={answer === "out" ? "danger" : "plain"}
        icon={answer === "out" ? "X" : undefined}
        aria-pressed={answer === "out"}
        onClick={() => say("out")}
      >
        {answer === "out" ? t.schedule.youreOut : t.schedule.imOut}
      </Button>
    </fieldset>
  );
}
