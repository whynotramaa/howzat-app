import type { ReactNode } from "react";
import { savedTheme, useTheme } from "../../app/session";
import { privacyText, termsText } from "../../legal.en";
import { t } from "../../strings.en";
import { Banner, Page } from "../../ui/layout";

function Paper({ title, text }: { title: string; text: [string, ReactNode][] }) {
  useTheme(savedTheme());
  return (
    <div className="hz-shell bare">
      <Page title={title} back>
        <Banner tone="warn" icon="TriangleAlert">
          {t.legal.draft}
        </Banner>
        <article className="hz-prose">
          <p>{t.legal.fill}</p>
          {text.map(([heading, body]) => (
            <section key={heading}>
              <h2>{heading}</h2>
              <p>{body}</p>
            </section>
          ))}
        </article>
      </Page>
    </div>
  );
}

export const Privacy = () => <Paper title={privacyText.title} text={privacyText.parts} />;
export const Terms = () => <Paper title={termsText.title} text={termsText.parts} />;
