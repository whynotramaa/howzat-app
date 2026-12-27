import { useEffect } from "react";
import { useAsk } from "../../app/params";
import { phone } from "../../lib/phone";
import { t } from "../../strings.en";
import { Badge } from "../../ui/brand";
import { Button, LinkButton } from "../../ui/controls";
import { Outside } from "./parts";

export function Start() {
  const next = useAsk("next");
  const search = next ? { next } : undefined;
  useEffect(() => {
    document.title = t.common.app;
  }, []);
  return (
    <Outside>
      <main className="hz-start">
        <div className="badge">
          <Badge size={208} />
        </div>
        <div className="words">
          <h1 className="hz-h type-title-xl">{t.entry.welcome}</h1>
          <p className="type-body">{t.entry.welcomeHelp}</p>
        </div>
        <div className="acts">
          <LinkButton to="/sign-up" search={search} kind="primary" size="lg" full>
            {t.entry.signUp}
          </LinkButton>
          <LinkButton to="/sign-in" search={search} size="lg" full>
            {t.entry.haveAccount}
          </LinkButton>
          {phone?.canMove() && (
            <Button kind="quiet" onClick={() => phone?.move()}>
              {t.entry.changeServer}
            </Button>
          )}
        </div>
      </main>
    </Outside>
  );
}
